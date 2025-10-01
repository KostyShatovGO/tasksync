package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds application configuration loaded from environment variables
// Keep this minimal and app-focused; avoid leaking driver-specific concerns here.
type Config struct {
	AppEnv          string
	HTTPPort        int
	JWTSecret       string
	DatabaseURL     string
	DBMigrateUp     bool
	DBMigrationsDir string
}

// Load reads environment variables, optionally from a .env file if present.
func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{}

	cfg.AppEnv = getString("APP_ENV", "development")

	portStr := getString("HTTP_PORT", "8080")
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, fmt.Errorf("invalid HTTP_PORT: %w", err)
	}
	cfg.HTTPPort = port

	cfg.JWTSecret = getString("JWT_SECRET", "dev-secret-change-me")
	cfg.DatabaseURL = getString("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/tasksync?sslmode=disable")
	cfg.DBMigrationsDir = getString("DB_MIGRATIONS_DIR", "migrations")

	migrateFlag := getString("DB_MIGRATE_UP", "true")
	migrate, err := strconv.ParseBool(migrateFlag)
	if err != nil {
		return nil, fmt.Errorf("invalid DB_MIGRATE_UP: %w", err)
	}
	cfg.DBMigrateUp = migrate

	return cfg, nil
}

func getString(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
