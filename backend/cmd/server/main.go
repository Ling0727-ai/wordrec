package main

import (
	"log"

	"wordrec/internal/app"
)

func main() {
	cfg := app.LoadConfig()
	db, err := app.OpenDB(cfg)
	if err != nil {
		log.Fatalf("init db failed: %v", err)
	}
	defer db.Close()

	router := app.NewRouter(db, cfg)
	log.Printf("wordrec backend listening on %s (db=%s)", cfg.Addr, cfg.DBPath)
	if err := router.Run(cfg.Addr); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
