// Package config loads and validates the API configuration from the environment.
package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config is the validated runtime configuration of the API.
type Config struct {
	BuildEnv          string
	APIPort           int
	WorkerMaxWorkers  int
	Database          Database
	RedisAddr         string
	InternalAPISecret string
	PreviewSecret     string
	PreviewTTL        time.Duration
	AdminEmail        string
	AdminPassword     string
}

// Database describes the Postgres connections. The runtime pool uses the
// application role; migrations use the schema owner.
type Database struct {
	Host          string
	Port          int
	Name          string
	User          string
	Password      string
	OwnerUser     string
	OwnerPassword string
}

// DSN returns the pgx connection string of the application role. There is no
// TLS inside the compose network; a public deployment has to revisit this.
func (d Database) DSN() string {
	return d.dsn(d.User, d.Password)
}

// MigrationDSN returns the connection string of the schema owner. Only the
// startup migration step may use it.
func (d Database) MigrationDSN() string {
	return d.dsn(d.OwnerUser, d.OwnerPassword)
}

func (d Database) dsn(user, password string) string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, password),
		Host:     net.JoinHostPort(d.Host, strconv.Itoa(d.Port)),
		Path:     "/" + d.Name,
		RawQuery: "sslmode=disable",
	}
	return u.String()
}

// Load reads the environment and fails on anything missing or malformed.
func Load() (Config, error) {
	apiPort, err := envInt("API_PORT", 8080)
	if err != nil {
		return Config{}, err
	}
	dbPort, err := envInt("DATABASE_PORT", 5432)
	if err != nil {
		return Config{}, err
	}
	previewTTL, err := envDuration("PREVIEW_TTL", 15*time.Minute)
	if err != nil {
		return Config{}, err
	}
	workerMaxWorkers, err := envInt("WORKER_MAX_WORKERS", 2)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		BuildEnv:          env("BUILD_ENV", "dev"),
		APIPort:           apiPort,
		WorkerMaxWorkers:  workerMaxWorkers,
		RedisAddr:         env("REDIS_ADDR", "redis:6379"),
		InternalAPISecret: os.Getenv("INTERNAL_API_SECRET"),
		PreviewSecret:     os.Getenv("PREVIEW_SECRET"),
		PreviewTTL:        previewTTL,
		AdminEmail:        strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL"))),
		AdminPassword:     os.Getenv("ADMIN_PASSWORD"),
		Database: Database{
			Host:          env("DATABASE_HOST", "db"),
			Port:          dbPort,
			Name:          env("DATABASE_NAME", "root_cms"),
			User:          os.Getenv("DATABASE_APP_USER"),
			Password:      os.Getenv("DATABASE_APP_PASSWORD"),
			OwnerUser:     os.Getenv("DATABASE_USER"),
			OwnerPassword: os.Getenv("DATABASE_PASSWORD"),
		},
	}

	if cfg.BuildEnv != "dev" && cfg.BuildEnv != "prod" {
		return Config{}, fmt.Errorf("BUILD_ENV: want dev or prod, got %q", cfg.BuildEnv)
	}

	required := []struct {
		name  string
		value string
	}{
		{"DATABASE_APP_PASSWORD", cfg.Database.Password},
		{"DATABASE_APP_USER", cfg.Database.User},
		{"DATABASE_PASSWORD", cfg.Database.OwnerPassword},
		{"DATABASE_USER", cfg.Database.OwnerUser},
		{"INTERNAL_API_SECRET", cfg.InternalAPISecret},
		{"PREVIEW_SECRET", cfg.PreviewSecret},
		{"ADMIN_EMAIL", cfg.AdminEmail},
		{"ADMIN_PASSWORD", cfg.AdminPassword},
	}
	for _, r := range required {
		if r.value == "" {
			return Config{}, fmt.Errorf("missing required env: %s", r.name)
		}
	}

	if !strings.Contains(cfg.AdminEmail, "@") {
		return Config{}, fmt.Errorf("ADMIN_EMAIL: want an email address, got %q", cfg.AdminEmail)
	}
	if len(cfg.AdminPassword) < 12 {
		return Config{}, fmt.Errorf("ADMIN_PASSWORD: want at least 12 characters")
	}
	if len(cfg.PreviewSecret) < 32 {
		return Config{}, fmt.Errorf("PREVIEW_SECRET: want at least 32 characters")
	}
	if cfg.PreviewTTL <= 0 || cfg.PreviewTTL > 24*time.Hour {
		return Config{}, fmt.Errorf("PREVIEW_TTL: want a positive duration up to 24h")
	}
	if cfg.WorkerMaxWorkers < 1 || cfg.WorkerMaxWorkers > 100 {
		return Config{}, fmt.Errorf("WORKER_MAX_WORKERS: want between 1 and 100")
	}

	return cfg, nil
}

func env(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

func envInt(name string, def int) (int, error) {
	raw := os.Getenv(name)
	if raw == "" {
		return def, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s: want an integer, got %q", name, raw)
	}
	return value, nil
}

func envDuration(name string, def time.Duration) (time.Duration, error) {
	raw := os.Getenv(name)
	if raw == "" {
		return def, nil
	}
	value, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s: want a duration, got %q", name, raw)
	}
	return value, nil
}
