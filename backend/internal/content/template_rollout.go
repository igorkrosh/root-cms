package content

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"root-cms/internal/page"
	"root-cms/internal/shared/database"
	"root-cms/internal/shared/sqlc"
)

// templateRolloutBatchSize bounds one scoped transaction of a roll-out.
const templateRolloutBatchSize = 200

// ProcessRollout repins every version of every bound page to the roll-out's
// target version. Content is never deleted: blocks whose slots disappear move to
// the orphan pool, and a later version that restores the slot moves them back.
// The roll-out is idempotent: versions already on the target are skipped.
func (s *TemplateStore) ProcessRollout(
	ctx context.Context,
	rolloutID, siteID, templateID uuid.UUID,
	registry *Registry,
) error {
	if registry == nil {
		return errors.New("page template rollouts need a component registry")
	}

	rollout, err := s.rollout(ctx, siteID, templateID, rolloutID)
	if err != nil {
		return err
	}
	if rollout.Status == TemplateRolloutCompleted {
		return nil
	}

	version, err := s.Version(ctx, siteID, rollout.VersionID)
	if err != nil {
		return err
	}

	var ids []uuid.UUID

	err = database.WithScope(ctx, s.pool, templateScope(Viewer{}, siteID), func(tx pgx.Tx) error {
		var err error
		ids, err = sqlc.New(tx).ListPageTemplateVersionIDs(ctx, sqlc.ListPageTemplateVersionIDsParams{
			SiteID:     siteID,
			TemplateID: pgUUID(templateID),
		})
		if err != nil {
			return fmt.Errorf("listing page template versions: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	if err := s.startRollout(ctx, siteID, rolloutID, len(ids)); err != nil {
		return err
	}

	processed, skipped, failed := 0, 0, 0

	for start := 0; start < len(ids); start += templateRolloutBatchSize {
		end := min(start+templateRolloutBatchSize, len(ids))
		batch := ids[start:end]

		batchErr := database.WithScope(ctx, s.pool, templateScope(Viewer{}, siteID), func(tx pgx.Tx) error {
			q := sqlc.New(tx)

			rows, err := q.GetPageVersionsForTemplateRollout(ctx, sqlc.GetPageVersionsForTemplateRolloutParams{
				SiteID:  siteID,
				Column2: batch,
			})
			if err != nil {
				return fmt.Errorf("getting page version blocks: %w", err)
			}

			for _, row := range rows {
				if uuidFromPg(row.TemplateVersionID) == version.ID {
					skipped++
					continue
				}

				visible, orphans := restructureBlocks(
					decodeBlocks(row.Blocks),
					decodeBlocks(row.OrphanBlocks),
					version.Slots,
					registry,
				)

				blocks, err := encodeBlocks(visible)
				if err != nil {
					return err
				}
				orphanBlocks, err := encodeBlocks(orphans)
				if err != nil {
					return err
				}

				affected, err := q.UpdatePageVersionTemplateStructure(
					ctx,
					sqlc.UpdatePageVersionTemplateStructureParams{
						ID:                row.ID,
						SiteID:            siteID,
						Blocks:            blocks,
						OrphanBlocks:      orphanBlocks,
						TemplateVersionID: pgUUID(version.ID),
						Layout:            version.Layout,
						Revision:          row.Revision,
					},
				)
				if err != nil {
					return fmt.Errorf("updating page version structure: %w", err)
				}
				if affected == 0 {
					// A concurrent save moved the revision; leave it for the
					// next roll-out rather than overwrite newer content.
					skipped++
					continue
				}
				processed++
			}

			return q.UpdatePageTemplateRolloutProgress(
				ctx,
				sqlc.UpdatePageTemplateRolloutProgressParams{
					ID:        rolloutID,
					SiteID:    siteID,
					Processed: int32(processed),
					Skipped:   int32(skipped),
					Failed:    int32(failed),
				},
			)
		})
		if batchErr != nil {
			_ = s.finishRollout(
				ctx,
				siteID,
				rolloutID,
				TemplateRolloutFailed,
				processed,
				skipped,
				failed,
				batchErr.Error(),
			)
			return fmt.Errorf("rolling out page template: %w", batchErr)
		}
	}

	return s.finishRollout(
		ctx,
		siteID,
		rolloutID,
		TemplateRolloutCompleted,
		processed,
		skipped,
		failed,
		"",
	)
}

// restructureBlocks lays the existing content over the target slots. A block
// whose slot and type are still present stays visible, an orphan with the same
// slot and type comes back, and everything else is installed from the component
// example. Visible content that no longer matches moves to the orphan pool.
func restructureBlocks(
	existing []page.Block,
	orphans []page.Block,
	slots []TemplateSlot,
	registry *Registry,
) ([]page.Block, []page.Block) {
	visibleByKey := make(map[string]int, len(existing))
	for index, block := range existing {
		key := blockKey(block.SlotID, block.Type)
		if _, ok := visibleByKey[key]; !ok {
			visibleByKey[key] = index
		}
	}
	orphanByKey := make(map[string]int, len(orphans))
	for index, block := range orphans {
		key := blockKey(block.SlotID, block.Type)
		if _, ok := orphanByKey[key]; !ok {
			orphanByKey[key] = index
		}
	}

	matchedVisible := make([]bool, len(existing))
	matchedOrphan := make([]bool, len(orphans))
	visible := make([]page.Block, 0, len(slots))

	for _, slot := range slots {
		key := blockKey(slot.SlotID, slot.Type)

		if index, ok := visibleByKey[key]; ok {
			block := existing[index]
			matchedVisible[index] = true
			visible = append(visible, normalizeSlotBlock(block, slot))
			continue
		}
		if index, ok := orphanByKey[key]; ok {
			block := orphans[index]
			matchedOrphan[index] = true
			visible = append(visible, normalizeSlotBlock(block, slot))
			continue
		}

		visible = append(visible, exampleBlock(slot, registry))
	}

	next := make(map[string]page.Block, len(orphans)+len(existing))
	for index, block := range orphans {
		if matchedOrphan[index] {
			continue
		}
		next[blockKey(block.SlotID, block.Type)] = block
	}
	// Visible content moved out of the structure wins over an older orphan with
	// the same slot and type.
	for index, block := range existing {
		if matchedVisible[index] {
			continue
		}
		next[blockKey(block.SlotID, block.Type)] = block
	}

	nextOrphans := make([]page.Block, 0, len(next))
	for _, block := range next {
		nextOrphans = append(nextOrphans, block)
	}
	sort.Slice(nextOrphans, func(i, j int) bool {
		left := blockKey(nextOrphans[i].SlotID, nextOrphans[i].Type)
		right := blockKey(nextOrphans[j].SlotID, nextOrphans[j].Type)
		return left < right
	})

	return visible, nextOrphans
}

func normalizeSlotBlock(block page.Block, slot TemplateSlot) page.Block {
	block.SlotID = slot.SlotID
	block.Type = slot.Type
	if block.Label == "" {
		block.Label = slot.Label
	}
	return block
}

func exampleBlock(slot TemplateSlot, registry *Registry) page.Block {
	props, ok := registry.Example(slot.Type)
	if !ok {
		props = map[string]any{}
	}

	return page.Block{
		ID:     uuid.NewString(),
		SlotID: slot.SlotID,
		Type:   slot.Type,
		Label:  slot.Label,
		Props:  props,
	}
}

func blockKey(slotID, componentType string) string {
	return slotID + "\x00" + componentType
}
