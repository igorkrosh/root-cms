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

func TestRepositoryPersonalDraftsAndVersions(t *testing.T) {
	pool := testPool(t)
	repo := NewRepository(pool)
	ctx := t.Context()
	f := createFixtures(t, pool)

	pageID := uuid.New()
	created, err := repo.Create(ctx, Viewer{UserID: f.owner}, Page{
		ID:        pageID,
		SiteID:    f.siteID,
		Path:      "/about",
		CreatedBy: f.owner,
	}, Draft{
		ID:       uuid.New(),
		SiteID:   f.siteID,
		PageID:   pageID,
		AuthorID: f.owner,
		Title:    "About",
		Blocks:   []Block{{ID: "1", Type: "hero", Props: map[string]any{"heading": "One"}}},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.Draft == nil || created.Draft.Title != "About" {
		t.Fatalf("created draft = %+v", created.Draft)
	}

	otherView, err := repo.Get(ctx, Viewer{UserID: f.other}, f.siteID, pageID)
	if err != nil {
		t.Fatalf("Get(other) error = %v", err)
	}
	if otherView.Draft != nil {
		t.Error("another user must not see the personal draft")
	}

	saved, err := repo.SaveDraft(ctx, Actor{UserID: f.owner, Kind: ActorHuman}, f.siteID, pageID, Draft{
		SiteID: f.siteID, PageID: pageID, AuthorID: f.owner,
		Title: "About v2", Blocks: []Block{{ID: "1", Type: "hero", Props: map[string]any{"heading": "Two"}}},
	}, created.Draft.Version)
	if err != nil {
		t.Fatalf("SaveDraft() error = %v", err)
	}
	if saved.Version != created.Draft.Version+1 {
		t.Errorf("draft version = %d, want %d", saved.Version, created.Draft.Version+1)
	}

	if _, err := repo.SaveDraft(ctx, Actor{UserID: f.owner, Kind: ActorHuman}, f.siteID, pageID, Draft{
		SiteID: f.siteID, PageID: pageID, AuthorID: f.owner, Title: "Stale",
	}, created.Draft.Version); !errors.Is(err, ErrDraftConflict) {
		t.Errorf("SaveDraft(stale) = %v, want ErrDraftConflict", err)
	}

	otherDraft, err := repo.SaveDraft(ctx, Actor{UserID: f.other, Kind: ActorHuman}, f.siteID, pageID, Draft{
		SiteID: f.siteID, PageID: pageID, AuthorID: f.other, Title: "Other draft",
	}, 0)
	if err != nil {
		t.Fatalf("SaveDraft(other) error = %v", err)
	}

	ownerView, err := repo.Get(ctx, Viewer{UserID: f.owner}, f.siteID, pageID)
	if err != nil {
		t.Fatalf("Get(owner) error = %v", err)
	}
	if ownerView.Draft == nil || ownerView.Draft.Title != "About v2" {
		t.Errorf("owner draft = %+v", ownerView.Draft)
	}
	if ownerView.Draft.ID == otherDraft.ID {
		t.Error("personal drafts share a row")
	}

	version, err := repo.CreateVersion(ctx, Actor{UserID: f.owner, Kind: ActorHuman}, f.siteID, pageID, Version{
		ID:        uuid.New(),
		SiteID:    f.siteID,
		PageID:    pageID,
		Title:     "Version one",
		Blocks:    []Block{{ID: "1", Type: "hero", Props: map[string]any{"heading": "Version one"}}},
		AuthorID:  f.owner,
		ActorKind: ActorHuman,
		Message:   "first",
	})
	if err != nil {
		t.Fatalf("CreateVersion() error = %v", err)
	}

	published, err := repo.PublishVersion(ctx, Actor{UserID: f.owner, Kind: ActorHuman}, f.siteID, pageID, version.ID)
	if err != nil {
		t.Fatalf("PublishVersion() error = %v", err)
	}
	if published.PublishedVersionID != version.ID {
		t.Errorf("published = %s, want %s", published.PublishedVersionID, version.ID)
	}
	public, err := repo.PublishedByPath(ctx, f.siteID, "/about")
	if err != nil {
		t.Fatalf("PublishedByPath() error = %v", err)
	}
	if public.Version.Title != "Version one" {
		t.Errorf("public title = %q", public.Version.Title)
	}

	draftPublish, err := repo.PublishDraft(ctx, Actor{UserID: f.owner, Kind: ActorHuman}, f.siteID, pageID)
	if err != nil {
		t.Fatalf("PublishDraft() error = %v", err)
	}
	if draftPublish.PublishedVersionID == version.ID {
		t.Error("publish draft did not create a new anchor")
	}

	if err := repo.DeleteVersion(ctx, Actor{UserID: f.owner, Kind: ActorHuman}, f.siteID, pageID, draftPublish.PublishedVersionID, true); !errors.Is(err, ErrVersionPublished) {
		t.Errorf("DeleteVersion(current) = %v, want ErrVersionPublished", err)
	}
	if err := repo.DeleteVersion(ctx, Actor{UserID: f.owner, Kind: ActorHuman}, f.siteID, pageID, version.ID, false); !errors.Is(err, ErrConfirmationRequired) {
		t.Errorf("DeleteVersion(published) = %v, want ErrConfirmationRequired", err)
	}

	if _, err := repo.Unpublish(ctx, Actor{UserID: f.owner, Kind: ActorHuman}, f.siteID, pageID); err != nil {
		t.Fatalf("Unpublish() error = %v", err)
	}
	if _, err := repo.PublishedByPath(ctx, f.siteID, "/about"); !errors.Is(err, ErrNotFound) {
		t.Errorf("PublishedByPath() after unpublish = %v, want ErrNotFound", err)
	}

	if err := repo.DeleteDraft(ctx, Actor{UserID: f.owner, Kind: ActorHuman}, f.siteID, pageID); err != nil {
		t.Fatalf("DeleteDraft() error = %v", err)
	}
	ownerView, err = repo.Get(ctx, Viewer{UserID: f.owner}, f.siteID, pageID)
	if err != nil {
		t.Fatalf("Get(after discard) error = %v", err)
	}
	if ownerView.Draft != nil {
		t.Error("draft still exists after discard")
	}
}

func TestRepositoryResolveConflictKeepsBothSides(t *testing.T) {
	pool := testPool(t)
	repo := NewRepository(pool)
	ctx := t.Context()
	f := createFixtures(t, pool)

	pageID := uuid.New()
	if _, err := repo.Create(ctx, Viewer{UserID: f.owner}, Page{
		ID: pageID, SiteID: f.siteID, Path: "/conflict", CreatedBy: f.owner,
	}, Draft{
		ID: uuid.New(), SiteID: f.siteID, PageID: pageID, AuthorID: f.owner, Title: "Server draft",
	}); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	draft, serverVersion, myVersion, err := repo.ResolveConflict(
		ctx,
		Actor{UserID: f.owner, Kind: ActorHuman},
		f.siteID,
		pageID,
		Draft{
			SiteID: f.siteID, PageID: pageID, AuthorID: f.owner,
			Title: "My local draft", Blocks: []Block{{ID: "1", Type: "hero", Props: map[string]any{"heading": "Mine"}}},
		},
		"Saved from conflict",
	)
	if err != nil {
		t.Fatalf("ResolveConflict() error = %v", err)
	}
	if draft.Title != "My local draft" {
		t.Errorf("draft = %q", draft.Title)
	}
	if serverVersion.Title != "Server draft" || myVersion.Title != "My local draft" {
		t.Errorf("versions = %q / %q", serverVersion.Title, myVersion.Title)
	}

	versions, total, err := repo.ListVersions(ctx, Viewer{UserID: f.owner}, f.siteID, pageID, 10, 0)
	if err != nil {
		t.Fatalf("ListVersions() error = %v", err)
	}
	if total != 2 || len(versions) != 2 {
		t.Errorf("versions = %d/%d, want 2", len(versions), total)
	}
}

func TestRepositoryTenantIsolation(t *testing.T) {
	pool := testPool(t)
	repo := NewRepository(pool)
	ctx := t.Context()
	f := createFixtures(t, pool)

	pageID := uuid.New()
	if _, err := repo.Create(ctx, Viewer{UserID: f.owner}, Page{
		ID: pageID, SiteID: f.siteID, Path: "/one", CreatedBy: f.owner,
	}, Draft{
		ID: uuid.New(), SiteID: f.siteID, PageID: pageID, AuthorID: f.owner, Title: "One",
	}); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	pages, total, err := repo.List(ctx, Viewer{UserID: f.owner}, f.siteID, 10, 0)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if total != 1 || len(pages) != 1 || pages[0].ID != pageID {
		t.Errorf("pages = %+v total=%d", pages, total)
	}
	if _, err := repo.Get(ctx, Viewer{UserID: f.owner}, f.otherSite, pageID); !errors.Is(err, ErrNotFound) {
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
