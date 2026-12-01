// Package config loads and validates the API configuration from the environment.
package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
)

// Config is the validated runtime configuration of the API.
type Config struct {
	BuildEnv          string
	APIPort           int
	Database          Database
	RedisAddr         string
	InternalAPISecret string
}

// Database describes the application connection to Postgres. The API always
// connects with the application role, never with the schema owner.
type Database struct {
	Host     string
	Port     int
	Name     string
	User     string
	Password string
}

// DSN returns the pgx connection string. There is no TLS inside the compose
// network; a public deployment has to revisit this.
func (d Database) DSN() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(d.User, d.Password),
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

	cfg := Config{
		BuildEnv:          env("BUILD_ENV", "dev"),
		APIPort:           apiPort,
		RedisAddr:         env("REDIS_ADDR", "redis:6379"),
		InternalAPISecret: os.Getenv("INTERNAL_API_SECRET"),
		Database: Database{
			Host:     env("DATABASE_HOST", "db"),
			Port:     dbPort,
			Name:     env("DATABASE_NAME", "root_cms"),
			User:     os.Getenv("DATABASE_APP_USER"),
			Password: os.Getenv("DATABASE_APP_PASSWORD"),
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
		{"INTERNAL_API_SECRET", cfg.InternalAPISecret},
	}
	for _, r := range required {
		if r.value == "" {
			return Config{}, fmt.Errorf("missing required env: %s", r.name)
		}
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
