package app

import (
	"os"
	"strings"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	Addr          string
	DBPath        string
	JWTSecret     string
	AllowedOrigin string
	AdminUser     string
	AdminPass     string
	TeacherUser   string
	TeacherPass   string
}

func LoadConfig() Config {
	return Config{
		Addr:          envOr("PORT", ":8080"),
		DBPath:        envOr("DB_PATH", "data/wordrec.db"),
		JWTSecret:     envOr("JWT_SECRET", "change-me-in-production-wordrec-secret-key"),
		AllowedOrigin: envOr("ALLOWED_ORIGIN", "*"),
		AdminUser:     envOr("ADMIN_USERNAME", "admin"),
		AdminPass:     envOr("ADMIN_PASSWORD", "admin123456"),
		TeacherUser:   envOr("TEACHER_USERNAME", "teacher"),
		TeacherPass:   envOr("TEACHER_PASSWORD", "teacher123456"),
	}
}

func envOr(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	if key == "PORT" && !strings.HasPrefix(v, ":") {
		return ":" + v
	}
	return v
}
