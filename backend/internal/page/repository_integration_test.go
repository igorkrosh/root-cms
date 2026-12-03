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

func createFixtures(t *testing.T, pool *pgxpool.Pool) (uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()

	userID := uuid.New()
	siteID := uuid.New()
	otherSiteID := uuid.New()
	ctx := t.Context()

	if _, err := pool.Exec(ctx,
		`INSERT INTO users (id, email, password_hash) VALUES ($1, $2, 'integration-test')`,
		userID, "it-"+userID.String()+"@example.test",
	); err != nil {
		t.Fatalf("creating user: %v", err)
	}

	for _, id := range []uuid.UUID{siteID, otherSiteID} {
		if _, err := pool.Exec(ctx,
			`INSERT INTO sites (id, name) VALUES ($1, $2)`,
			id, "IT "+id.String()[:8],
		); err != nil {
			t.Fatalf("creating site: %v", err)
		}
	}

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for _, id := range []uuid.UUID{siteID, otherSiteID} {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM sites WHERE id = $1`, id); err != nil {
				t.Logf("cleaning up site: %v", err)
			}
		}
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE id = $1`, userID); err != nil {
			t.Logf("cleaning up user: %v", err)
		}
	})

	return userID, siteID, otherSiteID
}

func TestRepositoryPublishAndRollback(t *testing.T) {
	pool := testPool(t)
	repo := NewRepository(pool)
	ctx := t.Context()

	owner, siteID, _ := createFixtures(t, pool)
	viewer := Viewer{UserID: owner}

	pageID := uuid.New()

	created, err := repo.Create(ctx, viewer, Page{
		ID:     pageID,
		SiteID: siteID,
		Path:   "/about",
	}, Revision{
		ID:        uuid.New(),
		SiteID:    siteID,
		PageID:    pageID,
		Title:     "About",
		SEO:       SEO{Description: "About us"},
		Blocks:    []Block{{ID: "1", Type: "hero", Props: map[string]any{"heading": "Hi"}}},
		AuthorID:  owner,
		ActorKind: ActorHuman,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.Page.DraftRevisionID != created.Draft.ID {
		t.Fatalf("draft pointer = %s, want %s", created.Page.DraftRevisionID, created.Draft.ID)
	}

	editor := uuid.New()
	if _, err := pool.Exec(ctx,
		`INSERT INTO users (id, email, password_hash) VALUES ($1, $2, 'integration-test')`,
		editor, "it-editor-"+editor.String()+"@example.test",
	); err != nil {
		t.Fatalf("creating editor: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE id = $1`, editor); err != nil {
			t.Logf("cleaning up editor: %v", err)
		}
	})

	saved, err := repo.SaveRevision(ctx, viewer, siteID, created.Page.ID, Revision{
		ID:        uuid.New(),
		SiteID:    siteID,
		PageID:    created.Page.ID,
		Title:     "About v2",
		Blocks:    []Block{},
		AuthorID:  editor,
		ActorKind: ActorHuman,
	})
	if err != nil {
		t.Fatalf("SaveRevision() error = %v", err)
	}

	detail, err := repo.Get(ctx, viewer, siteID, created.Page.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if detail.Page.DraftRevisionID != saved.ID {
		t.Errorf("draft pointer = %s, want %s", detail.Page.DraftRevisionID, saved.ID)
	}
	if detail.Page.Published() {
		t.Error("page must stay unpublished until publish")
	}

	// The page author is its creator; a later editor changes the draft author,
	// not the page author.
	wantEmail := "it-" + owner.String() + "@example.test"
	if detail.Page.AuthorID != owner || detail.Page.AuthorEmail != wantEmail {
		t.Errorf("author = %s/%q, want %s/%q",
			detail.Page.AuthorID, detail.Page.AuthorEmail, owner, wantEmail)
	}
	if detail.Draft.AuthorID != editor {
		t.Errorf("draft author = %s, want the editor %s", detail.Draft.AuthorID, editor)
	}

	revisions, total, err := repo.ListRevisions(ctx, viewer, siteID, created.Page.ID, 10, 0)
	if err != nil {
		t.Fatalf("ListRevisions() error = %v", err)
	}
	if total != 2 || len(revisions) != 2 {
		t.Fatalf("revisions = %d/%d, want 2/2", len(revisions), total)
	}

	draftRevision, err := repo.Revision(ctx, viewer, siteID, created.Page.ID, uuid.Nil)
	if err != nil {
		t.Fatalf("Revision(draft) error = %v", err)
	}
	if draftRevision.ID != saved.ID {
		t.Errorf("draft revision = %s, want %s", draftRevision.ID, saved.ID)
	}
	oldRevision, err := repo.Revision(ctx, viewer, siteID, created.Page.ID, created.Draft.ID)
	if err != nil {
		t.Fatalf("Revision(old) error = %v", err)
	}
	if oldRevision.ID != created.Draft.ID {
		t.Errorf("old revision = %s, want %s", oldRevision.ID, created.Draft.ID)
	}

	published, err := repo.Publish(ctx, viewer, siteID, created.Page.ID, created.Draft.ID)
	if err != nil {
		t.Fatalf("Publish(first) error = %v", err)
	}
	if published.PublishedRevisionID != created.Draft.ID {
		t.Errorf("published pointer = %s, want %s", published.PublishedRevisionID, created.Draft.ID)
	}

	found, err := repo.PublishedByPath(ctx, siteID, "/about")
	if err != nil {
		t.Fatalf("PublishedByPath() error = %v", err)
	}
	if found.Revision.ID != created.Draft.ID || found.Revision.Title != "About" {
		t.Errorf("published revision = %+v, want the first one", found.Revision)
	}

	if _, err := repo.Publish(ctx, viewer, siteID, created.Page.ID, saved.ID); err != nil {
		t.Fatalf("Publish(second) error = %v", err)
	}
	found, err = repo.PublishedByPath(ctx, siteID, "/about")
	if err != nil {
		t.Fatalf("PublishedByPath() error = %v", err)
	}
	if found.Revision.ID != saved.ID {
		t.Errorf("published revision = %s, want %s", found.Revision.ID, saved.ID)
	}

	if _, err := repo.Publish(ctx, viewer, siteID, created.Page.ID, uuid.New()); !errors.Is(err, ErrRevisionNotFound) {
		t.Errorf("Publish(foreign) = %v, want ErrRevisionNotFound", err)
	}

	hidden, err := repo.Unpublish(ctx, viewer, siteID, created.Page.ID)
	if err != nil {
		t.Fatalf("Unpublish() error = %v", err)
	}
	if hidden.Published() {
		t.Errorf("page is still published after Unpublish: %+v", hidden)
	}
	if _, err := repo.PublishedByPath(ctx, siteID, "/about"); !errors.Is(err, ErrNotFound) {
		t.Errorf("PublishedByPath() after Unpublish = %v, want ErrNotFound", err)
	}
}

func TestRepositoryTenantIsolation(t *testing.T) {
	pool := testPool(t)
	repo := NewRepository(pool)
	ctx := t.Context()

	owner, siteID, otherSiteID := createFixtures(t, pool)
	viewer := Viewer{UserID: owner}

	createPage := func(site uuid.UUID, path string) PageDetail {
		detail, err := repo.Create(ctx, viewer, Page{
			ID:     uuid.New(),
			SiteID: site,
			Path:   path,
		}, Revision{
			ID:        uuid.New(),
			SiteID:    site,
			Title:     "Page",
			AuthorID:  owner,
			ActorKind: ActorHuman,
		})
		if err != nil {
			t.Fatalf("Create(%s) error = %v", path, err)
		}
		return detail
	}

	first := createPage(siteID, "/one")
	createPage(otherSiteID, "/two")

	pages, total, err := repo.List(ctx, viewer, siteID, 10, 0)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if total != 1 || len(pages) != 1 || pages[0].ID != first.Page.ID {
		t.Errorf("pages = %+v total=%d, want only the first site page", pages, total)
	}

	if _, err := repo.Get(ctx, viewer, siteID, first.Page.ID); err != nil {
		t.Fatalf("Get(site) error = %v", err)
	}
	if _, err := repo.Get(ctx, viewer, otherSiteID, first.Page.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get(cross-site) = %v, want ErrNotFound", err)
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

func TestRepositoryDeleteCascadesRevisions(t *testing.T) {
	pool := testPool(t)
	repo := NewRepository(pool)
	ctx := t.Context()

	owner, siteID, _ := createFixtures(t, pool)
	viewer := Viewer{UserID: owner}

	created, err := repo.Create(ctx, viewer, Page{
		ID:     uuid.New(),
		SiteID: siteID,
		Path:   "/delete-me",
	}, Revision{
		ID:        uuid.New(),
		SiteID:    siteID,
		Title:     "Delete me",
		AuthorID:  owner,
		ActorKind: ActorHuman,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if _, err := repo.Publish(ctx, viewer, siteID, created.Page.ID, created.Draft.ID); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}

	if err := repo.Delete(ctx, viewer, siteID, created.Page.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	if _, err := repo.Get(ctx, viewer, siteID, created.Page.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get() = %v, want ErrNotFound", err)
	}
	if _, err := repo.PublishedByPath(ctx, siteID, "/delete-me"); !errors.Is(err, ErrNotFound) {
		t.Errorf("PublishedByPath() = %v, want ErrNotFound", err)
	}

	var revisions int
	if err := database.WithScope(ctx, pool, database.Scope{SiteID: siteID}, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM page_revisions`).Scan(&revisions)
	}); err != nil {
		t.Fatalf("counting revisions: %v", err)
	}
	if revisions != 0 {
		t.Errorf("revisions left after delete: %d", revisions)
	}
}

func TestRepositoryUpdatePathConflict(t *testing.T) {
	pool := testPool(t)
	repo := NewRepository(pool)
	ctx := t.Context()

	owner, siteID, _ := createFixtures(t, pool)
	viewer := Viewer{UserID: owner}

	first := createTestPage(t, repo, ctx, viewer, siteID, "/first")
	createTestPage(t, repo, ctx, viewer, siteID, "/second")

	if _, err := repo.UpdatePath(ctx, viewer, siteID, first.Page.ID, "/second"); !errors.Is(err, ErrPathTaken) {
		t.Errorf("UpdatePath(conflict) = %v, want ErrPathTaken", err)
	}
	updated, err := repo.UpdatePath(ctx, viewer, siteID, first.Page.ID, "/renamed")
	if err != nil {
		t.Fatalf("UpdatePath() error = %v", err)
	}
	if updated.Path != "/renamed" || updated.Title != "Page" {
		t.Errorf("updated page = %+v", updated)
	}
}

func createTestPage(
	t *testing.T,
	repo *Repository,
	ctx context.Context,
	viewer Viewer,
	siteID uuid.UUID,
	path string,
) PageDetail {
	t.Helper()

	detail, err := repo.Create(ctx, viewer, Page{
		ID:     uuid.New(),
		SiteID: siteID,
		Path:   path,
	}, Revision{
		ID:        uuid.New(),
		SiteID:    siteID,
		Title:     "Page",
		AuthorID:  viewer.UserID,
		ActorKind: ActorHuman,
	})
	if err != nil {
		t.Fatalf("Create(%s) error = %v", path, err)
	}

	return detail
}
