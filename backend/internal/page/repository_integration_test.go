//go:build integration

package page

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

type fixtures struct {
	owner     uuid.UUID
	other     uuid.UUID
	siteID    uuid.UUID
	otherSite uuid.UUID
}

func createFixtures(t *testing.T, pool *pgxpool.Pool) fixtures {
	t.Helper()

	f := fixtures{
		owner:     uuid.New(),
		other:     uuid.New(),
		siteID:    uuid.New(),
		otherSite: uuid.New(),
	}
	ctx := t.Context()

	for _, id := range []uuid.UUID{f.owner, f.other} {
		if _, err := pool.Exec(ctx,
			`INSERT INTO users (id, email, password_hash) VALUES ($1, $2, 'integration-test')`,
			id, "it-"+id.String()+"@example.test",
		); err != nil {
			t.Fatalf("creating user: %v", err)
		}
	}
	for _, id := range []uuid.UUID{f.siteID, f.otherSite} {
		if _, err := pool.Exec(ctx, `INSERT INTO sites (id, name) VALUES ($1, $2)`, id, "IT "+id.String()[:8]); err != nil {
			t.Fatalf("creating site: %v", err)
		}
	}

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for _, id := range []uuid.UUID{f.siteID, f.otherSite} {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM sites WHERE id = $1`, id); err != nil {
				t.Logf("cleaning up site: %v", err)
			}
		}
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE id IN ($1, $2)`, f.owner, f.other); err != nil {
			t.Logf("cleaning up users: %v", err)
		}
	})

	return f
}

func createPage(t *testing.T, repo *Repository, f fixtures, path string) PageDetail {
	t.Helper()

	pageID := uuid.New()
	created, err := repo.Create(t.Context(), Viewer{UserID: f.owner}, Page{
		ID: pageID, SiteID: f.siteID, Path: path, Status: StatusDraft, CreatedBy: f.owner,
	}, Version{
		ID: uuid.New(), SiteID: f.siteID, PageID: pageID,
		Title: "About", AuthorID: f.owner, ActorKind: ActorHuman, Name: "Initial version",
		Blocks: []Block{{ID: "1", Type: "hero", Props: map[string]any{"heading": "One"}}},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.Page.Status != StatusDraft || created.Page.PublishedVersionID != uuid.Nil {
		t.Fatalf("created page = %+v", created.Page)
	}

	return created
}

func TestRepositoryMutableVersions(t *testing.T) {
	pool := testPool(t)
	repo := NewRepository(pool)
	ctx := t.Context()
	f := createFixtures(t, pool)
	created := createPage(t, repo, f, "/about")
	pageID := created.Page.ID

	versions, total, err := repo.ListVersions(ctx, Viewer{UserID: f.owner}, f.siteID, pageID, 10, 0)
	if err != nil {
		t.Fatalf("ListVersions() error = %v", err)
	}
	if total != 1 || len(versions) != 1 {
		t.Fatalf("versions = %d/%d, want 1", len(versions), total)
	}
	initial := versions[0]
	if initial.AuthorEmail == "" {
		t.Error("version author email is missing")
	}

	saved, err := repo.SaveVersion(ctx, Actor{UserID: f.owner, Kind: ActorHuman}, f.siteID, pageID, initial.ID, Version{
		Title:  "About v2",
		Blocks: []Block{{ID: "1", Type: "hero", Props: map[string]any{"heading": "Two"}}},
	}, initial.Revision)
	if err != nil {
		t.Fatalf("SaveVersion() error = %v", err)
	}
	if saved.Revision != initial.Revision+1 {
		t.Errorf("revision = %d, want %d", saved.Revision, initial.Revision+1)
	}

	if _, err := repo.SaveVersion(ctx, Actor{UserID: f.owner, Kind: ActorHuman}, f.siteID, pageID, initial.ID, Version{
		Title: "Stale",
	}, initial.Revision); !errors.Is(err, ErrVersionConflict) {
		t.Errorf("SaveVersion(stale) = %v, want ErrVersionConflict", err)
	}

	fork, err := repo.CreateVersion(ctx, Actor{UserID: f.owner, Kind: ActorHuman}, f.siteID, pageID, Version{
		ID: uuid.New(), SiteID: f.siteID, PageID: pageID,
		Title: "Fork", AuthorID: f.owner, ActorKind: ActorHuman,
		ForkedFromVersionID: initial.ID,
		Blocks:              []Block{{ID: "1", Type: "hero", Props: map[string]any{"heading": "Fork"}}},
	})
	if err != nil {
		t.Fatalf("CreateVersion() error = %v", err)
	}
	if fork.ForkedFromVersionID != initial.ID {
		t.Errorf("forked from = %s, want %s", fork.ForkedFromVersionID, initial.ID)
	}

	published, err := repo.Publish(ctx, Actor{UserID: f.owner, Kind: ActorHuman}, f.siteID, pageID, saved.ID)
	if err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
	if published.Status != StatusPublished || published.PublishedVersionID != saved.ID {
		t.Errorf("published = %+v", published)
	}
	public, err := repo.PublishedByPath(ctx, f.siteID, "/about")
	if err != nil {
		t.Fatalf("PublishedByPath() error = %v", err)
	}
	if public.Version.Title != "About v2" {
		t.Errorf("public title = %q", public.Version.Title)
	}

	edited, err := repo.SaveVersion(ctx, Actor{UserID: f.owner, Kind: ActorHuman}, f.siteID, pageID, saved.ID, Version{
		Title: "About v3",
	}, saved.Revision)
	if err != nil {
		t.Fatalf("SaveVersion(published) error = %v", err)
	}
	public, err = repo.PublishedByPath(ctx, f.siteID, "/about")
	if err != nil {
		t.Fatalf("PublishedByPath(after edit) error = %v", err)
	}
	if public.Version.Title != "About v3" {
		t.Errorf("public title after edit = %q", public.Version.Title)
	}

	hidden, err := repo.Hide(ctx, Actor{UserID: f.owner, Kind: ActorHuman}, f.siteID, pageID)
	if err != nil {
		t.Fatalf("Hide() error = %v", err)
	}
	if hidden.Status != StatusHidden || hidden.PublishedVersionID != saved.ID {
		t.Errorf("hidden = %+v", hidden)
	}
	if _, err := repo.PublishedByPath(ctx, f.siteID, "/about"); !errors.Is(err, ErrNotFound) {
		t.Errorf("PublishedByPath(hidden) = %v, want ErrNotFound", err)
	}

	shown, err := repo.Publish(ctx, Actor{UserID: f.owner, Kind: ActorHuman}, f.siteID, pageID, saved.ID)
	if err != nil {
		t.Fatalf("Publish(show) error = %v", err)
	}
	if shown.Status != StatusPublished {
		t.Errorf("shown status = %q", shown.Status)
	}

	if err := repo.DeleteVersion(ctx, Actor{UserID: f.owner, Kind: ActorHuman}, f.siteID, pageID, edited.ID); !errors.Is(err, ErrVersionInUse) {
		t.Errorf("DeleteVersion(current) = %v, want ErrVersionInUse", err)
	}
	if err := repo.DeleteVersion(ctx, Actor{UserID: f.owner, Kind: ActorHuman}, f.siteID, pageID, fork.ID); err != nil {
		t.Errorf("DeleteVersion(fork) = %v", err)
	}
}

func TestRepositoryTenantIsolation(t *testing.T) {
	pool := testPool(t)
	repo := NewRepository(pool)
	ctx := t.Context()
	f := createFixtures(t, pool)

	created := createPage(t, repo, f, "/one")

	pages, total, err := repo.List(ctx, Viewer{UserID: f.owner}, f.siteID, 10, 0)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if total != 1 || len(pages) != 1 || pages[0].ID != created.Page.ID {
		t.Errorf("pages = %+v total=%d", pages, total)
	}
	if _, err := repo.Get(ctx, Viewer{UserID: f.owner}, f.otherSite, created.Page.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("cross-site Get() = %v, want ErrNotFound", err)
	}

	var count int
	if err := database.WithScope(ctx, pool, database.Scope{}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM pages`).Scan(&count)
	}); err != nil {
		t.Fatalf("counting without scope: %v", err)
	}
	if count != 0 {
		t.Errorf("pages visible without a scope: %d", count)
	}
}
