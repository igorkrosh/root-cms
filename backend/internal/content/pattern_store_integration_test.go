//go:build integration

package content

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"root-cms/internal/page"
	"root-cms/internal/shared/database"
)

func patternTestPool(t *testing.T) *pgxpool.Pool {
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

type patternFixtures struct {
	owner     uuid.UUID
	siteID    uuid.UUID
	otherSite uuid.UUID
}

func createPatternFixtures(t *testing.T, pool *pgxpool.Pool) patternFixtures {
	t.Helper()

	f := patternFixtures{
		owner:     uuid.New(),
		siteID:    uuid.New(),
		otherSite: uuid.New(),
	}
	ctx := t.Context()

	if _, err := pool.Exec(ctx,
		`INSERT INTO users (id, email, password_hash) VALUES ($1, $2, 'integration-test')`,
		f.owner, "patterns-"+f.owner.String()+"@example.test",
	); err != nil {
		t.Fatalf("creating user: %v", err)
	}
	for _, id := range []uuid.UUID{f.siteID, f.otherSite} {
		if _, err := pool.Exec(ctx, `INSERT INTO sites (id, name) VALUES ($1, $2)`, id, "Patterns "+id.String()[:8]); err != nil {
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

type fakeJobInserter struct {
	count int
}

func (f *fakeJobInserter) InsertPatternRollout(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, uuid.UUID) error {
	f.count++
	return nil
}

func TestPatternRolloutAndIsolation(t *testing.T) {
	pool := patternTestPool(t)
	f := createPatternFixtures(t, pool)
	jobs := &fakeJobInserter{}
	store := NewPatternStore(pool, jobs)
	ctx := t.Context()
	actor := Actor{UserID: f.owner, Kind: page.ActorHuman}

	pattern, err := store.Create(ctx, actor, f.siteID, "Intro", []page.Block{{
		Type:  "hero",
		Props: map[string]any{"heading": "v1"},
	}})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if pattern.CurrentVersionID == uuid.Nil {
		t.Fatal("Create() returned no current version")
	}

	pageID := uuid.New()
	versionID := uuid.New()
	insertPageWithPattern(t, pool, f, pageID, versionID, pattern.ID, pattern.CurrentVersionID)

	usages, total, err := store.Usages(ctx, Viewer{UserID: f.owner}, f.siteID, pattern.ID, 50, 0)
	if err != nil {
		t.Fatalf("Usages() error = %v", err)
	}
	if total != 1 || len(usages) != 1 || usages[0].VersionID != versionID {
		t.Fatalf("usages = %+v, total = %d, want the page version", usages, total)
	}

	updated, err := store.Update(ctx, actor, f.siteID, pattern.ID, "Intro", []page.Block{{
		Type:  "hero",
		Props: map[string]any{"heading": "v2"},
	}})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.CurrentVersionID == pattern.CurrentVersionID {
		t.Fatal("Update() did not append a version")
	}

	pin, revision := pageVersionBlocks(t, pool, f, versionID)
	if pin(PatternType, "pattern_version_id") != pattern.CurrentVersionID.String() {
		t.Fatal("editing the pattern changed the page pin")
	}
	if revision != 1 {
		t.Fatalf("revision = %d, want 1", revision)
	}

	rollout, err := store.CreateRollout(ctx, actor, f.siteID, pattern.ID, updated.CurrentVersionID)
	if err != nil {
		t.Fatalf("CreateRollout() error = %v", err)
	}
	if jobs.count != 1 {
		t.Fatalf("jobs inserted = %d, want 1", jobs.count)
	}
	if err := store.ProcessRollout(ctx, rollout.ID, f.siteID, pattern.ID); err != nil {
		t.Fatalf("ProcessRollout() error = %v", err)
	}

	pin, revision = pageVersionBlocks(t, pool, f, versionID)
	if pin(PatternType, "pattern_version_id") != updated.CurrentVersionID.String() {
		t.Fatalf("roll-out pin = %q, want %s", pin(PatternType, "pattern_version_id"), updated.CurrentVersionID)
	}
	if revision != 2 {
		t.Fatalf("revision = %d, want 2 after the roll-out", revision)
	}

	finished, err := store.GetRollout(ctx, Viewer{UserID: f.owner}, f.siteID, pattern.ID, rollout.ID)
	if err != nil {
		t.Fatalf("GetRollout() error = %v", err)
	}
	if finished.Status != RolloutCompleted || finished.Processed != 1 {
		t.Fatalf("rollout = %+v, want completed with one processed version", finished)
	}

	if err := store.Delete(ctx, Viewer{UserID: f.owner}, f.siteID, pattern.ID); !errors.Is(err, ErrPatternInUse) {
		t.Fatalf("Delete() error = %v, want ErrPatternInUse", err)
	}

	if _, err := store.Get(ctx, Viewer{UserID: f.owner}, f.otherSite, pattern.ID); !errors.Is(err, ErrPatternNotFound) {
		t.Fatalf("Get() from another site error = %v, want ErrPatternNotFound", err)
	}
}

func insertPageWithPattern(
	t *testing.T,
	pool *pgxpool.Pool,
	f patternFixtures,
	pageID, versionID, patternID, patternVersionID uuid.UUID,
) {
	t.Helper()

	blocks, err := encodeBlocks([]page.Block{{
		ID:   "b1",
		Type: PatternType,
		Props: map[string]any{
			"pattern_id":         patternID.String(),
			"pattern_version_id": patternVersionID.String(),
		},
	}})
	if err != nil {
		t.Fatalf("encoding blocks: %v", err)
	}

	err = database.WithScope(t.Context(), pool, database.Scope{SiteID: f.siteID, UserID: f.owner}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(t.Context(),
			`INSERT INTO pages (id, site_id, path, created_by) VALUES ($1, $2, $3, $4)`,
			pageID, f.siteID, "/pattern-"+pageID.String()[:8], f.owner,
		); err != nil {
			return err
		}
		_, err := tx.Exec(t.Context(),
			`INSERT INTO page_versions (id, site_id, page_id, title, blocks, actor_kind, name)
			 VALUES ($1, $2, $3, 'Pattern page', $4, 'human', 'Initial version')`,
			versionID, f.siteID, pageID, blocks,
		)
		return err
	})
	if err != nil {
		t.Fatalf("inserting page: %v", err)
	}
}

func pageVersionBlocks(
	t *testing.T,
	pool *pgxpool.Pool,
	f patternFixtures,
	versionID uuid.UUID,
) (func(blockType, key string) string, int64) {
	t.Helper()

	var raw []byte
	var revision int64

	err := database.WithScope(t.Context(), pool, database.Scope{SiteID: f.siteID, UserID: f.owner}, func(tx pgx.Tx) error {
		return tx.QueryRow(t.Context(),
			`SELECT blocks, revision FROM page_versions WHERE id = $1`, versionID,
		).Scan(&raw, &revision)
	})
	if err != nil {
		t.Fatalf("reading page version: %v", err)
	}

	var blocks []page.Block
	if err := json.Unmarshal(raw, &blocks); err != nil {
		t.Fatalf("decoding blocks: %v", err)
	}

	return func(blockType, key string) string {
		for _, block := range blocks {
			if block.Type != blockType {
				continue
			}
			if value, ok := block.Props[key].(string); ok {
				return value
			}
		}
		return ""
	}, revision
}
