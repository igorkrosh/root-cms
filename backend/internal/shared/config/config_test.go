package config

import (
	"testing"
	"time"
)

func setRequired(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_APP_USER", "root_cms_app")
	t.Setenv("DATABASE_APP_PASSWORD", "secret")
	t.Setenv("DATABASE_USER", "root_cms")
	t.Setenv("DATABASE_PASSWORD", "owner-secret")
	t.Setenv("INTERNAL_API_SECRET", "internal")
	t.Setenv("PREVIEW_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("ADMIN_EMAIL", "Admin@Example.com")
	t.Setenv("ADMIN_PASSWORD", "correct horse battery")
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
	if cfg.Database.OwnerUser != "root_cms" || cfg.Database.OwnerPassword != "owner-secret" {
		t.Errorf("unexpected owner credentials: %+v", cfg.Database)
	}
	if cfg.RedisAddr != "redis:6379" {
		t.Errorf("RedisAddr = %q, want redis:6379", cfg.RedisAddr)
	}
	if cfg.AdminEmail != "admin@example.com" {
		t.Errorf("AdminEmail = %q, want the normalized address", cfg.AdminEmail)
	}
	if cfg.PreviewTTL != 15*time.Minute {
		t.Errorf("PreviewTTL = %s, want 15m", cfg.PreviewTTL)
	}
}

func TestLoadRequiresSecrets(t *testing.T) {
	for _, name := range []string{
		"DATABASE_APP_PASSWORD",
		"DATABASE_PASSWORD",
		"DATABASE_USER",
		"PREVIEW_SECRET",
		"ADMIN_EMAIL",
		"ADMIN_PASSWORD",
	} {
		t.Run(name, func(t *testing.T) {
			setRequired(t)
			t.Setenv(name, "")

			if _, err := Load(); err == nil {
				t.Fatalf("Load() succeeded without %s", name)
			}
		})
	}
}

func TestLoadRejectsShortAdminPassword(t *testing.T) {
	setRequired(t)
	t.Setenv("ADMIN_PASSWORD", "short")

	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted a short ADMIN_PASSWORD")
	}
}

func TestLoadRejectsShortPreviewSecret(t *testing.T) {
	setRequired(t)
	t.Setenv("PREVIEW_SECRET", "short")

	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted a short PREVIEW_SECRET")
	}
}

func TestLoadRejectsBadPreviewTTL(t *testing.T) {
	setRequired(t)
	t.Setenv("PREVIEW_TTL", "soon")

	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted a non-duration PREVIEW_TTL")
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
		Host:          "db",
		Port:          5432,
		Name:          "root_cms",
		User:          "root_cms_app",
		Password:      "p@ss word",
		OwnerUser:     "root_cms",
		OwnerPassword: "owner",
	}

	want := "postgres://root_cms_app:p%40ss%20word@db:5432/root_cms?sslmode=disable"
	if got := db.DSN(); got != want {
		t.Errorf("DSN() = %q, want %q", got, want)
	}

	wantOwner := "postgres://root_cms:owner@db:5432/root_cms?sslmode=disable"
	if got := db.MigrationDSN(); got != wantOwner {
		t.Errorf("MigrationDSN() = %q, want %q", got, wantOwner)
	}
}
