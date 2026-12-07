//go:build integration

package content

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"root-cms/internal/page"
	"root-cms/internal/shared/database"
)

func templateTestPool(t *testing.T) *pgxpool.Pool {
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

type templateFixtures struct {
	owner     uuid.UUID
	siteID    uuid.UUID
	otherSite uuid.UUID
}

func createTemplateFixtures(t *testing.T, pool *pgxpool.Pool) templateFixtures {
	t.Helper()

	f := templateFixtures{
		owner:     uuid.New(),
		siteID:    uuid.New(),
		otherSite: uuid.New(),
	}
	ctx := t.Context()

	if _, err := pool.Exec(ctx,
		`INSERT INTO users (id, email, password_hash) VALUES ($1, $2, 'integration-test')`,
		f.owner, "templates-"+f.owner.String()+"@example.test",
	); err != nil {
		t.Fatalf("creating user: %v", err)
	}
	for _, id := range []uuid.UUID{f.siteID, f.otherSite} {
		if _, err := pool.Exec(ctx, `INSERT INTO sites (id, name) VALUES ($1, $2)`, id, "Templates "+id.String()[:8]); err != nil {
			t.Fatalf("creating site: %v", err)
		}
	}

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM sites WHERE id IN ($1, $2)`, f.siteID, f.otherSite); err != nil {
			t.Logf("cleaning up sites: %v", err)
		}
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE id = $1`, f.owner); err != nil {
			t.Logf("cleaning up user: %v", err)
		}
	})

	return f
}

type fakeTemplateJobInserter struct {
	count int
}

func (f *fakeTemplateJobInserter) InsertPageTemplateRollout(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, uuid.UUID) error {
	f.count++
	return nil
}

func TestTemplateRolloutKeepsAndRestoresRemovedSlot(t *testing.T) {
	pool := templateTestPool(t)
	f := createTemplateFixtures(t, pool)
	jobs := &fakeTemplateJobInserter{}
	store := NewTemplateStore(pool, jobs)
	ctx := t.Context()
	actor := Actor{UserID: f.owner, Kind: page.ActorHuman}
	viewer := Viewer{UserID: f.owner}

	template, err := store.Create(ctx, actor, f.siteID, "News", "Initial version", "base", []TemplateSlot{
		{SlotID: "intro", Type: "hero", Label: "Intro"},
		{SlotID: "body", Type: "rich_text", Label: "Body"},
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if template.CurrentVersionID == uuid.Nil {
		t.Fatal("Create() returned no current version")
	}

	pageID := uuid.New()
	versionID := uuid.New()
	insertTemplatePage(t, pool, f, pageID, versionID, template.ID, template.CurrentVersionID, []page.Block{
		{ID: "a", SlotID: "intro", Type: "hero", Props: map[string]any{"heading": "Hello"}},
		{ID: "b", SlotID: "body", Type: "rich_text", Props: map[string]any{"html": "<p>Body</p>"}},
	})

	usages, total, err := store.Usages(ctx, viewer, f.siteID, template.ID, 50, 0)
	if err != nil {
		t.Fatalf("Usages() error = %v", err)
	}
	if total != 1 || len(usages) != 1 || usages[0].PageID != pageID || usages[0].VersionCount != 1 {
		t.Fatalf("usages = %+v, total = %d, want the bound page", usages, total)
	}

	updated, err := store.Update(ctx, actor, f.siteID, template.ID, "News", "Remove body", "base", []TemplateSlot{
		{SlotID: "intro", Type: "hero", Label: "Intro"},
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.CurrentVersionID == template.CurrentVersionID {
		t.Fatal("Update() did not append a version")
	}

	removed, err := store.Get(ctx, viewer, f.siteID, template.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if len(removed.RemovedBlocks) != 1 || removed.RemovedBlocks[0].SlotID != "body" {
		t.Fatalf("removed slots = %+v, want body", removed.RemovedBlocks)
	}

	rollout, err := store.CreateRollout(ctx, actor, f.siteID, template.ID, updated.CurrentVersionID)
	if err != nil {
		t.Fatalf("CreateRollout() error = %v", err)
	}
	if jobs.count != 1 {
		t.Fatalf("jobs inserted = %d, want 1", jobs.count)
	}
	if err := store.ProcessRollout(ctx, rollout.ID, f.siteID, template.ID, NewRegistry()); err != nil {
		t.Fatalf("ProcessRollout() error = %v", err)
	}

	visible, orphans, revision, pin := readTemplatePageVersion(t, pool, f, versionID)
	if revision != 2 {
		t.Fatalf("revision = %d, want 2", revision)
	}
	if pin != updated.CurrentVersionID {
		t.Fatalf("pin = %s, want %s", pin, updated.CurrentVersionID)
	}
	if len(visible) != 1 || visible[0].SlotID != "intro" || visible[0].Props["heading"] != "Hello" {
		t.Fatalf("visible = %+v, want intro with its content", visible)
	}
	if len(orphans) != 1 || orphans[0].SlotID != "body" || orphans[0].Props["html"] != "<p>Body</p>" {
		t.Fatalf("orphans = %+v, want the removed body", orphans)
	}

	finished, err := store.GetRollout(ctx, viewer, f.siteID, template.ID, rollout.ID)
	if err != nil {
		t.Fatalf("GetRollout() error = %v", err)
	}
	if finished.Status != TemplateRolloutCompleted || finished.Processed != 1 {
		t.Fatalf("rollout = %+v, want completed with one processed version", finished)
	}

	restored, err := store.Update(ctx, actor, f.siteID, template.ID, "News", "Restore body", "base", []TemplateSlot{
		{SlotID: "intro", Type: "hero", Label: "Intro"},
		{SlotID: "body", Type: "rich_text", Label: "Body"},
	})
	if err != nil {
		t.Fatalf("Update() restore error = %v", err)
	}
	restore, err := store.CreateRollout(ctx, actor, f.siteID, template.ID, restored.CurrentVersionID)
	if err != nil {
		t.Fatalf("CreateRollout() restore error = %v", err)
	}
	if err := store.ProcessRollout(ctx, restore.ID, f.siteID, template.ID, NewRegistry()); err != nil {
		t.Fatalf("ProcessRollout() restore error = %v", err)
	}

	visible, orphans, revision, pin = readTemplatePageVersion(t, pool, f, versionID)
	if revision != 3 {
		t.Fatalf("revision = %d, want 3", revision)
	}
	if pin != restored.CurrentVersionID {
		t.Fatalf("pin = %s, want %s", pin, restored.CurrentVersionID)
	}
	if len(visible) != 2 || visible[1].SlotID != "body" || visible[1].Props["html"] != "<p>Body</p>" {
		t.Fatalf("visible = %+v, want the restored body", visible)
	}
	if len(orphans) != 0 {
		t.Fatalf("orphans = %+v, want none after restore", orphans)
	}

	versions, totalVersions, err := store.ListVersions(ctx, viewer, f.siteID, template.ID, 50, 0)
	if err != nil {
		t.Fatalf("ListVersions() error = %v", err)
	}
	if totalVersions != 3 || len(versions) != 3 {
		t.Fatalf("versions = %d, total = %d, want 3", len(versions), totalVersions)
	}
	if versions[0].Name != "Restore body" || !versions[0].IsCurrent {
		t.Fatalf("newest version = %+v, want the current restore version", versions[0])
	}
	if versions[0].PinnedPageVersionCount != 1 {
		t.Fatalf("pinned count = %d, want 1", versions[0].PinnedPageVersionCount)
	}

	detail, err := store.VersionDetail(ctx, viewer, f.siteID, template.ID, restored.CurrentVersionID)
	if err != nil {
		t.Fatalf("VersionDetail() error = %v", err)
	}
	if detail.Name != "Restore body" || len(detail.Slots) != 2 {
		t.Fatalf("version detail = %+v, want the restore version", detail)
	}

	rolledBack, err := store.SetCurrentVersion(ctx, actor, f.siteID, template.ID, template.CurrentVersionID)
	if err != nil {
		t.Fatalf("SetCurrentVersion() error = %v", err)
	}
	if rolledBack.CurrentVersionID != template.CurrentVersionID || rolledBack.VersionName != "Initial version" {
		t.Fatalf("rolled back template = %+v, want the initial version", rolledBack)
	}

	if err := store.Delete(ctx, viewer, f.siteID, template.ID); !errors.Is(err, ErrPageTemplateInUse) {
		t.Fatalf("Delete() error = %v, want ErrPageTemplateInUse", err)
	}
	if _, err := store.Get(ctx, viewer, f.otherSite, template.ID); !errors.Is(err, ErrPageTemplateNotFound) {
		t.Fatalf("Get() from another site error = %v, want ErrPageTemplateNotFound", err)
	}
}

func insertTemplatePage(
	t *testing.T,
	pool *pgxpool.Pool,
	f templateFixtures,
	pageID, versionID, templateID, templateVersionID uuid.UUID,
	blocks []page.Block,
) {
	t.Helper()

	rawBlocks, err := encodeBlocks(blocks)
	if err != nil {
		t.Fatalf("encoding blocks: %v", err)
	}

	err = database.WithScope(t.Context(), pool, database.Scope{SiteID: f.siteID, UserID: f.owner}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(t.Context(),
			`INSERT INTO pages (id, site_id, path, template_id, created_by)
			 VALUES ($1, $2, $3, $4, $5)`,
			pageID, f.siteID, "/template-"+pageID.String()[:8], templateID, f.owner,
		); err != nil {
			return err
		}
		_, err := tx.Exec(t.Context(),
			`INSERT INTO page_versions (
				id, site_id, page_id, title, blocks, orphan_blocks, layout,
				template_version_id, actor_kind, name
			 ) VALUES ($1, $2, $3, 'Template page', $4, '[]'::jsonb, 'base', $5, 'human', 'Initial version')`,
			versionID, f.siteID, pageID, rawBlocks, templateVersionID,
		)
		return err
	})
	if err != nil {
		t.Fatalf("inserting page: %v", err)
	}
}

func readTemplatePageVersion(
	t *testing.T,
	pool *pgxpool.Pool,
	f templateFixtures,
	versionID uuid.UUID,
) (visible, orphans []page.Block, revision int64, templateVersionID uuid.UUID) {
	t.Helper()

	var rawBlocks, rawOrphans []byte
	var pin pgtype.UUID

	err := database.WithScope(t.Context(), pool, database.Scope{SiteID: f.siteID, UserID: f.owner}, func(tx pgx.Tx) error {
		return tx.QueryRow(t.Context(),
			`SELECT blocks, orphan_blocks, revision, template_version_id
			 FROM page_versions WHERE id = $1`,
			versionID,
		).Scan(&rawBlocks, &rawOrphans, &revision, &pin)
	})
	if err != nil {
		t.Fatalf("reading page version: %v", err)
	}

	return decodeBlocks(rawBlocks), decodeBlocks(rawOrphans), revision, uuidFromPg(pin)
}
