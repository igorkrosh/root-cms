package content

import (
	"testing"

	"github.com/stretchr/testify/require"

	"root-cms/internal/page"
)

func TestRestructureBlocksMovesRemovedSlotToOrphans(t *testing.T) {
	visible, orphans := restructureBlocks(
		[]page.Block{
			{ID: "a", SlotID: "a", Type: "hero", Props: map[string]any{"heading": "A"}},
			{ID: "b", SlotID: "b", Type: "rich_text", Props: map[string]any{"html": "<p>B</p>"}},
			{ID: "c", SlotID: "c", Type: "hero", Props: map[string]any{"heading": "C"}},
		},
		nil,
		[]TemplateSlot{
			{SlotID: "a", Type: "hero"},
			{SlotID: "c", Type: "hero"},
		},
		NewRegistry(),
	)

	require.Len(t, visible, 2)
	require.Equal(t, "a", visible[0].ID)
	require.Equal(t, "c", visible[1].ID)
	require.Len(t, orphans, 1)
	require.Equal(t, "b", orphans[0].ID)
	require.Equal(t, "<p>B</p>", orphans[0].Props["html"])
}

func TestRestructureBlocksRestoresOrphanContent(t *testing.T) {
	visible, orphans := restructureBlocks(
		[]page.Block{
			{ID: "a", SlotID: "a", Type: "hero", Props: map[string]any{"heading": "A"}},
			{ID: "c", SlotID: "c", Type: "hero", Props: map[string]any{"heading": "C"}},
		},
		[]page.Block{
			{ID: "b", SlotID: "b", Type: "rich_text", Props: map[string]any{"html": "<p>Old B</p>"}},
		},
		[]TemplateSlot{
			{SlotID: "a", Type: "hero"},
			{SlotID: "b", Type: "rich_text"},
			{SlotID: "c", Type: "hero"},
		},
		NewRegistry(),
	)

	require.Len(t, visible, 3)
	require.Equal(t, "b", visible[1].ID)
	require.Equal(t, "<p>Old B</p>", visible[1].Props["html"])
	require.Empty(t, orphans)
}

func TestRestructureBlocksTypeChangeKeepsOldContentAsOrphan(t *testing.T) {
	visible, orphans := restructureBlocks(
		[]page.Block{
			{ID: "b", SlotID: "b", Type: "rich_text", Props: map[string]any{"html": "<p>Old B</p>"}},
		},
		nil,
		[]TemplateSlot{{SlotID: "b", Type: "hero", Label: "Lead"}},
		NewRegistry(),
	)

	require.Len(t, visible, 1)
	require.Equal(t, "hero", visible[0].Type)
	require.Equal(t, "Lead", visible[0].Label)
	require.Equal(t, "Welcome", visible[0].Props["heading"])
	require.Len(t, orphans, 1)
	require.Equal(t, "rich_text", orphans[0].Type)
	require.Equal(t, "<p>Old B</p>", orphans[0].Props["html"])
}

func TestRestructureBlocksReordersContent(t *testing.T) {
	visible, orphans := restructureBlocks(
		[]page.Block{
			{ID: "a", SlotID: "a", Type: "hero", Props: map[string]any{"heading": "A"}},
			{ID: "c", SlotID: "c", Type: "hero", Props: map[string]any{"heading": "C"}},
		},
		nil,
		[]TemplateSlot{
			{SlotID: "c", Type: "hero"},
			{SlotID: "a", Type: "hero"},
		},
		NewRegistry(),
	)

	require.Empty(t, orphans)
	require.Len(t, visible, 2)
	require.Equal(t, "C", visible[0].Props["heading"])
	require.Equal(t, "A", visible[1].Props["heading"])
}

func TestRestructureBlocksFillsNewSlotFromExample(t *testing.T) {
	visible, orphans := restructureBlocks(
		[]page.Block{
			{ID: "a", SlotID: "a", Type: "hero", Props: map[string]any{"heading": "A"}},
		},
		nil,
		[]TemplateSlot{
			{SlotID: "a", Type: "hero"},
			{SlotID: "b", Type: "rich_text", Label: "Body"},
		},
		NewRegistry(),
	)

	require.Empty(t, orphans)
	require.Len(t, visible, 2)
	require.Equal(t, "b", visible[1].SlotID)
	require.NotEmpty(t, visible[1].ID)
	require.Equal(t, "Body", visible[1].Label)
	require.Equal(t, "<p>Hello from Root CMS.</p>", visible[1].Props["html"])
}

func TestRestructureBlocksIsStable(t *testing.T) {
	registry := NewRegistry()
	slots := []TemplateSlot{
		{SlotID: "a", Type: "hero"},
		{SlotID: "b", Type: "rich_text"},
	}
	existing := []page.Block{
		{ID: "a", SlotID: "a", Type: "hero", Props: map[string]any{"heading": "A"}},
		{ID: "b", SlotID: "b", Type: "rich_text", Props: map[string]any{"html": "<p>B</p>"}},
	}

	visible, orphans := restructureBlocks(existing, nil, slots, registry)
	require.Empty(t, orphans)
	require.Equal(t, existing, visible)
}
