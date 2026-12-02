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
	secondHost := "it-" + uuid.NewString()[:8] + ".test"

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

	t.Run("domains belong to the site", func(t *testing.T) {
		viewer := Viewer{UserID: owner, Workspace: true}

		if _, err := repo.AddDomain(ctx, viewer, created.ID, secondHost); err != nil {
			t.Fatalf("AddDomain() error = %v", err)
		}

		domains, total, err := repo.ListDomains(ctx, viewer, created.ID, 100, 0)
		if err != nil {
			t.Fatalf("ListDomains() error = %v", err)
		}
		if total != 2 {
			t.Errorf("total = %d, want 2", total)
		}
		if len(domains) != 2 || domains[0].Host != host {
			t.Errorf("domains = %+v, want %q first", domains, host)
		}

		if err := repo.RemoveDomain(ctx, viewer, created.ID, secondHost); err != nil {
			t.Fatalf("RemoveDomain() error = %v", err)
		}
		if err := repo.RemoveDomain(ctx, viewer, created.ID, host); !errors.Is(err, ErrLastDomain) {
			t.Errorf("RemoveDomain(last) = %v, want ErrLastDomain", err)
		}
	})

	t.Run("stranger cannot manage domains", func(t *testing.T) {
		viewer := Viewer{UserID: stranger}

		if _, err := repo.AddDomain(ctx, viewer, created.ID, "stranger.test"); !errors.Is(err, ErrNotFound) {
			t.Errorf("AddDomain() = %v, want ErrNotFound", err)
		}
		if _, _, err := repo.ListDomains(ctx, viewer, created.ID, 10, 0); !errors.Is(err, ErrNotFound) {
			t.Errorf("ListDomains() = %v, want ErrNotFound", err)
		}
		if err := repo.RemoveDomain(ctx, viewer, created.ID, host); !errors.Is(err, ErrNotFound) {
			t.Errorf("RemoveDomain() = %v, want ErrNotFound", err)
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

func TestRepositoryDeleteSite(t *testing.T) {
	pool := testPool(t)
	repo := NewRepository(pool)
	ctx := t.Context()

	owner := createUser(t, pool)
	host := "it-del-" + uuid.NewString()[:8] + ".test"

	created, err := repo.Create(ctx, owner, "Delete Me", host)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE id = $1`, owner); err != nil {
			t.Logf("cleaning up user: %v", err)
		}
	})

	viewer := Viewer{UserID: owner, Workspace: true}
	if err := repo.Delete(ctx, viewer, created.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if _, err := repo.Get(ctx, viewer, created.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get() = %v, want ErrNotFound", err)
	}
	if _, err := repo.FindByHost(ctx, host); !errors.Is(err, ErrNotFound) {
		t.Errorf("FindByHost() = %v, want ErrNotFound", err)
	}
	if err := repo.Delete(ctx, viewer, created.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("Delete() again = %v, want ErrNotFound", err)
	}

	var domains, memberships int

	err = database.WithScope(ctx, pool, database.Scope{Workspace: true}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(
			ctx,
			`SELECT count(*) FROM site_domains WHERE site_id = $1`,
			created.ID,
		).Scan(&domains); err != nil {
			return err
		}

		return tx.QueryRow(
			ctx,
			`SELECT count(*) FROM memberships WHERE site_id = $1`,
			created.ID,
		).Scan(&memberships)
	})
	if err != nil {
		t.Fatalf("counting cascade rows: %v", err)
	}
	if domains != 0 || memberships != 0 {
		t.Errorf("cascade left domains=%d memberships=%d, want 0 0", domains, memberships)
	}
}

func hasSite(sites []Site, id uuid.UUID) bool {
	for _, candidate := range sites {
		if candidate.ID == id {
			return true
		}
	}
	return false
}
