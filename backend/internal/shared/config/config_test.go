package config

import "testing"

func setRequired(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_APP_USER", "root_cms_app")
	t.Setenv("DATABASE_APP_PASSWORD", "secret")
	t.Setenv("INTERNAL_API_SECRET", "internal")
}

func TestLoadDefaults(t *testing.T) {
	setRequired(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.BuildEnv != "dev" || cfg.APIPort != 8080 {
		t.Errorf("got BUILD_ENV=%q API_PORT=%d, want dev 8080", cfg.BuildEnv, cfg.APIPort)
	}
	if cfg.Database.Host != "db" || cfg.Database.Port != 5432 || cfg.Database.Name != "root_cms" {
		t.Errorf("unexpected database defaults: %+v", cfg.Database)
	}
	if cfg.Database.User != "root_cms_app" || cfg.Database.Password != "secret" {
		t.Errorf("unexpected database credentials: %+v", cfg.Database)
	}
	if cfg.RedisAddr != "redis:6379" {
		t.Errorf("RedisAddr = %q, want redis:6379", cfg.RedisAddr)
	}
}

func TestLoadRequiresSecrets(t *testing.T) {
	setRequired(t)
	t.Setenv("DATABASE_APP_PASSWORD", "")

	if _, err := Load(); err == nil {
		t.Fatal("Load() succeeded without DATABASE_APP_PASSWORD")
	}
}

func TestLoadRejectsUnknownBuildEnv(t *testing.T) {
	setRequired(t)
	t.Setenv("BUILD_ENV", "staging")

	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted BUILD_ENV=staging")
	}
}

func TestLoadRejectsBadPort(t *testing.T) {
	setRequired(t)
	t.Setenv("API_PORT", "eighty")

	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted a non-numeric API_PORT")
	}
}

func TestDatabaseDSN(t *testing.T) {
	db := Database{
		Host:     "db",
		Port:     5432,
		Name:     "root_cms",
		User:     "root_cms_app",
		Password: "p@ss word",
	}

	want := "postgres://root_cms_app:p%40ss%20word@db:5432/root_cms?sslmode=disable"
	if got := db.DSN(); got != want {
		t.Errorf("DSN() = %q, want %q", got, want)
	}
}
