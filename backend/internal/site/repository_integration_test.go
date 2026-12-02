//go:build integration

package site

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"root-cms/internal/shared/database"
)

// testPool connects as the application role. The schema must already be
// migrated; TEST_DATABASE_DSN points inside the compose network.
func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connecting to postgres: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		t.Fatalf("pinging postgres: %v", err)
	}
	t.Cleanup(pool.Close)

	return pool
}

func createUser(t *testing.T, pool *pgxpool.Pool) uuid.UUID {
	t.Helper()

	id := uuid.New()
	_, err := pool.Exec(t.Context(),
		`INSERT INTO users (id, email, password_hash) VALUES ($1, $2, 'integration-test')`,
		id,
		"it-"+id.String()+"@example.test",
	)
	if err != nil {
		t.Fatalf("creating user: %v", err)
	}

	return id
}

func TestRepositoryTenantIsolation(t *testing.T) {
	pool := testPool(t)
	repo := NewRepository(pool)
	ctx := t.Context()

	owner := createUser(t, pool)
	stranger := createUser(t, pool)
	host := "it-" + uuid.NewString()[:8] + ".test"

	created, err := repo.Create(ctx, owner, "Integration Site", host)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM sites WHERE id = $1`, created.ID); err != nil {
			t.Logf("cleaning up site: %v", err)
		}
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE id IN ($1, $2)`, owner, stranger); err != nil {
			t.Logf("cleaning up users: %v", err)
		}
	})

	t.Run("workspace admin sees the site", func(t *testing.T) {
		sites, _, err := repo.List(ctx, Viewer{UserID: owner, Workspace: true}, 100, 0)
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}
		if !hasSite(sites, created.ID) {
			t.Errorf("workspace list does not contain %s", created.ID)
		}
	})

	t.Run("member sees the site", func(t *testing.T) {
		sites, total, err := repo.List(ctx, Viewer{UserID: owner}, 100, 0)
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}
		if !hasSite(sites, created.ID) {
			t.Errorf("member list does not contain %s", created.ID)
		}
		if total != 1 {
			t.Errorf("total = %d, want 1", total)
		}
	})

	t.Run("stranger does not see the site", func(t *testing.T) {
		sites, total, err := repo.List(ctx, Viewer{UserID: stranger}, 100, 0)
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}
		if hasSite(sites, created.ID) {
			t.Errorf("stranger list contains %s", created.ID)
		}
		if total != 0 {
			t.Errorf("total = %d, want 0", total)
		}

		if _, err := repo.Get(ctx, Viewer{UserID: stranger}, created.ID); !errors.Is(err, ErrNotFound) {
			t.Errorf("Get() = %v, want ErrNotFound", err)
		}
	})

	t.Run("public host lookup runs without a user", func(t *testing.T) {
		found, err := repo.FindByHost(ctx, host)
		if err != nil {
			t.Fatalf("FindByHost() error = %v", err)
		}
		if found.ID != created.ID {
			t.Errorf("FindByHost() = %s, want %s", found.ID, created.ID)
		}
	})

	t.Run("RLS fails closed without a scope", func(t *testing.T) {
		var count int

		err := database.WithScope(ctx, pool, database.Scope{}, func(tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT count(*) FROM site_domains`).Scan(&count)
		})
		if err != nil {
			t.Fatalf("counting domains: %v", err)
		}
		if count != 0 {
			t.Errorf("site_domains visible without a scope: %d", count)
		}
	})
}

func hasSite(sites []Site, id uuid.UUID) bool {
	for _, candidate := range sites {
		if candidate.ID == id {
			return true
		}
	}
	return false
}
