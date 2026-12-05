package content

import (
	"testing"

	"github.com/google/uuid"

	"root-cms/internal/page"
)

func TestRepinBlocksTargetsOnlyItsPattern(t *testing.T) {
	patternID := uuid.New()
	otherPatternID := uuid.New()
	oldVersion := uuid.New()
	newVersion := uuid.New()

	blocks := []page.Block{
		{ID: "hero", Type: "hero", Props: map[string]any{"heading": "Hi"}},
		{
			ID:   "ours",
			Type: PatternType,
			Props: map[string]any{
				"pattern_id":         patternID.String(),
				"pattern_version_id": oldVersion.String(),
			},
		},
		{
			ID:   "other",
			Type: PatternType,
			Props: map[string]any{
				"pattern_id":         otherPatternID.String(),
				"pattern_version_id": oldVersion.String(),
			},
		},
	}

	updated, changed := repinBlocks(blocks, patternID, newVersion)
	if !changed {
		t.Fatal("changed = false, want true")
	}
	if got := updated[1].Props["pattern_version_id"]; got != newVersion.String() {
		t.Errorf("our pattern version = %v, want %s", got, newVersion)
	}
	if got := updated[2].Props["pattern_version_id"]; got != oldVersion.String() {
		t.Errorf("other pattern version = %v, want it unchanged", got)
	}
}

func TestRepinBlocksIsIdempotent(t *testing.T) {
	patternID := uuid.New()
	versionID := uuid.New()

	blocks := []page.Block{{
		ID:   "ours",
		Type: PatternType,
		Props: map[string]any{
			"pattern_id":         patternID.String(),
			"pattern_version_id": versionID.String(),
		},
	}}

	_, changed := repinBlocks(blocks, patternID, versionID)
	if changed {
		t.Fatal("changed = true, want false for an already pinned version")
	}
}

func TestRepinBlocksIgnoresMalformedBlocks(t *testing.T) {
	patternID := uuid.New()

	blocks := []page.Block{
		{ID: "nil", Type: PatternType},
		{ID: "wrong", Type: PatternType, Props: map[string]any{"pattern_id": 42}},
	}

	updated, changed := repinBlocks(blocks, patternID, uuid.New())
	if changed {
		t.Fatal("changed = true, want false")
	}
	if len(updated) != 2 {
		t.Fatalf("blocks = %d, want 2", len(updated))
	}
}
