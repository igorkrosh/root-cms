package content

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"root-cms/internal/page"
)

func testTemplateVersion() TemplateVersion {
	return TemplateVersion{
		Layout: "base",
		Slots: []TemplateSlot{
			{SlotID: "intro", Type: "hero", Label: "Intro"},
			{SlotID: "body", Type: "rich_text", Label: "Body"},
		},
	}
}

func TestValidateTemplateBlocksRestoresTemplateOrder(t *testing.T) {
	registry := NewRegistry()
	version := testTemplateVersion()

	blocks, problems, err := validateTemplateBlocks(
		context.Background(),
		registry,
		version,
		[]page.Block{
			{
				ID:     "b",
				SlotID: "body",
				Type:   "rich_text",
				Props:  map[string]any{"html": "<p>Body</p>"},
			},
			{
				ID:     "a",
				SlotID: "intro",
				Type:   "hero",
				Props:  map[string]any{"heading": "Hi"},
			},
		},
	)

	require.NoError(t, err)
	require.Empty(t, problems)
	require.Len(t, blocks, 2)
	require.Equal(t, "intro", blocks[0].SlotID)
	require.Equal(t, "hero", blocks[0].Type)
	require.Equal(t, "body", blocks[1].SlotID)
	require.Equal(t, "rich_text", blocks[1].Type)
}

func TestValidateTemplateBlocksRejectsMissingSlot(t *testing.T) {
	_, problems, err := validateTemplateBlocks(
		context.Background(),
		NewRegistry(),
		testTemplateVersion(),
		[]page.Block{{
			ID:     "a",
			SlotID: "intro",
			Type:   "hero",
			Props:  map[string]any{"heading": "Hi"},
		}},
	)

	require.NoError(t, err)
	require.Len(t, problems, 1)
	require.Equal(t, "/blocks", problems[0].Pointer)
	require.Contains(t, problems[0].Message, `"body"`)
}

func TestValidateTemplateBlocksRejectsUnknownSlotAndWrongType(t *testing.T) {
	_, problems, err := validateTemplateBlocks(
		context.Background(),
		NewRegistry(),
		testTemplateVersion(),
		[]page.Block{
			{ID: "x", SlotID: "extra", Type: "hero", Props: map[string]any{"heading": "X"}},
			{ID: "a", SlotID: "intro", Type: "rich_text", Props: map[string]any{"html": "<p>X</p>"}},
			{ID: "b", SlotID: "body", Type: "rich_text", Props: map[string]any{"html": "<p>B</p>"}},
		},
	)

	require.NoError(t, err)
	require.Len(t, problems, 2)
	require.Equal(t, "/blocks/0/slot_id", problems[0].Pointer)
	require.Equal(t, "/blocks/1/type", problems[1].Pointer)
}

func TestValidateTemplateBlocksReturnsPropProblems(t *testing.T) {
	_, problems, err := validateTemplateBlocks(
		context.Background(),
		NewRegistry(),
		testTemplateVersion(),
		[]page.Block{
			{ID: "a", SlotID: "intro", Type: "hero", Props: map[string]any{"heading": ""}},
			{ID: "b", SlotID: "body", Type: "rich_text", Props: map[string]any{"html": ""}},
		},
	)

	require.NoError(t, err)
	require.Len(t, problems, 1)
	require.Equal(t, "/blocks/0/props/heading", problems[0].Pointer)
}

func TestNormalizeSlotsFillsIdsAndTrimsLabels(t *testing.T) {
	service := &TemplateService{registry: NewRegistry()}

	slots, err := service.normalizeSlots([]TemplateSlot{
		{Type: "hero", Label: "  Intro  "},
		{SlotID: "body", Type: "rich_text"},
	})

	require.NoError(t, err)
	require.Len(t, slots, 2)
	require.NotEmpty(t, slots[0].SlotID)
	require.Equal(t, "Intro", slots[0].Label)
	require.Equal(t, "body", slots[1].SlotID)
}

func TestNormalizeSlotsRejectsInvalidTypesAndDuplicates(t *testing.T) {
	service := &TemplateService{registry: NewRegistry()}

	_, err := service.normalizeSlots([]TemplateSlot{
		{SlotID: "same", Type: "hero"},
		{SlotID: "same", Type: "missing"},
	})

	var invalid *page.ValidationError
	require.ErrorAs(t, err, &invalid)
	require.Len(t, invalid.Problems, 2)
	require.Equal(t, "/blocks/1/slot_id", invalid.Problems[0].Pointer)
	require.Equal(t, "/blocks/1/type", invalid.Problems[1].Pointer)
	require.True(t, strings.Contains(invalid.Problems[1].Message, "missing"))
}
