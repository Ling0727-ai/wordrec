package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"wordrec/internal/app"
)

func main() {
	cfg := app.LoadConfig()
	if cfg.JWTSecret == "change-me-in-production-wordrec-secret-key" {
		log.Printf("[WARN] JWT_SECRET is using the default value; set a strong random JWT_SECRET in production!")
	}
	if cfg.AdminPass == "admin123456" {
		log.Printf("[WARN] ADMIN_PASSWORD is using the default value; change ADMIN_PASSWORD in production!")
	}

	db, err := app.OpenDB(cfg)
	if err != nil {
		log.Fatalf("init db failed: %v", err)
	}
	defer func() {
		_, _ = db.Exec("PRAGMA wal_checkpoint(TRUNCATE);")
		_ = db.Close()
	}()

	router := app.NewRouter(db, cfg)

	// Start background scheduler for auto daily tasks (runs immediately once + every 15 minutes).
	stopSched := make(chan struct{})
	go app.RunDailyTaskScheduler(db, 15*time.Minute, stopSched)
	go app.RunTelegramCommandPoller(db, stopSched)

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("wordrec backend listening on %s (db=%s)", cfg.Addr, cfg.DBPath)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Printf("shutting down gracefully...")
	close(stopSched)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}
}
