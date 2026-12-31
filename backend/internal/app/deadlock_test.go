package app

import (
	"context"
	"testing"
	"time"

	"wordrec/internal/study"
	"wordrec/internal/teacher"
	"wordrec/internal/words"
)

// TestNoSingleConnDeadlock ensures multi-query service methods never hold an open *sql.Rows
// while issuing another query on a SetMaxOpenConns(1) SQLite pool.
func TestNoSingleConnDeadlock(t *testing.T) {
	cfg := Config{
		DBPath:    ":memory:",
		JWTSecret: "test-secret",
		AdminUser: "admin",
		AdminPass: "admin123456",
	}
	db, err := OpenDB(cfg)
	if err != nil {
		t.Fatalf("OpenDB failed: %v", err)
	}
	defer db.Close()

	// Insert a demo student so GetStudentDetail / Overview / BuildSession hit real rows.
	if err := ensureUser(db, "stu1", "学生1", "pass123456", "user"); err != nil {
		t.Fatalf("ensureUser failed: %v", err)
	}
	var stuID int64
	if err := db.QueryRow(`SELECT id FROM users WHERE username = 'stu1'`).Scan(&stuID); err != nil {
		t.Fatalf("query stuID failed: %v", err)
	}

	studySvc := study.NewService(db)
	teacherSvc := teacher.NewService(db)
	wordsSvc := words.NewService(db)

	done := make(chan error, 1)
	go func() {
		if _, err := studySvc.Overview(stuID); err != nil {
			done <- err
			return
		}
		if _, err := studySvc.BuildSession(stuID, "all", 10); err != nil {
			done <- err
			return
		}
		if _, err := studySvc.BuildSession(stuID, "smart", 10); err != nil {
			done <- err
			return
		}
		if _, err := teacherSvc.GetStudentDetail(stuID); err != nil {
			done <- err
			return
		}
		if _, err := wordsSvc.ListTags(); err != nil {
			done <- err
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			done <- err
			return
		}
		done <- nil
	}()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("DEADLOCK detected: multi-query methods hung on SetMaxOpenConns(1) SQLite pool")
	}
}
