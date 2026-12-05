package content

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"root-cms/internal/page"
	"root-cms/internal/shared/database"
	"root-cms/internal/shared/sqlc"
)

// rolloutBatchSize bounds one scoped transaction of a roll-out.
const rolloutBatchSize = 200

// ProcessRollout repins every reference of the pattern to the roll-out's target
// version. It is idempotent: references already on the target are skipped, so a
// retry after a failure converges.
func (s *PatternStore) ProcessRollout(
	ctx context.Context,
	rolloutID, siteID, patternID uuid.UUID,
) error {
	rollout, err := s.rollout(ctx, siteID, patternID, rolloutID)
	if err != nil {
		return err
	}
	if rollout.Status == RolloutCompleted {
		return nil
	}

	var ids []uuid.UUID

	err = database.WithScope(ctx, s.pool, patternScope(Viewer{}, siteID), func(tx pgx.Tx) error {
		ids, err = sqlc.New(tx).ListPageVersionIDsUsingPattern(ctx, sqlc.ListPageVersionIDsUsingPatternParams{
			SiteID:  siteID,
			Column2: patternFilter(patternID),
		})
		if err != nil {
			return fmt.Errorf("listing pattern references: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	if err := s.startRollout(ctx, siteID, rolloutID, len(ids)); err != nil {
		return err
	}

	var processed, skipped, failed int

	for start := 0; start < len(ids); start += rolloutBatchSize {
		end := min(start+rolloutBatchSize, len(ids))
		batch := ids[start:end]

		batchErr := database.WithScope(ctx, s.pool, patternScope(Viewer{}, siteID), func(tx pgx.Tx) error {
			nextProcessed, nextSkipped, err := s.repinBatch(
				ctx, tx, siteID, patternID, rollout.VersionID, batch, processed, skipped,
			)
			if err != nil {
				return err
			}
			processed, skipped = nextProcessed, nextSkipped

			return sqlc.New(tx).UpdatePatternRolloutProgress(ctx, sqlc.UpdatePatternRolloutProgressParams{
				ID:        rolloutID,
				SiteID:    siteID,
				Processed: int32(processed),
				Skipped:   int32(skipped),
				Failed:    int32(failed),
			})
		})
		if batchErr != nil {
			_ = s.finishRollout(ctx, siteID, rolloutID, RolloutFailed, processed, skipped, failed, batchErr.Error())
			return fmt.Errorf("repinning pattern references: %w", batchErr)
		}
	}

	return s.finishRollout(ctx, siteID, rolloutID, RolloutCompleted, processed, skipped, failed, "")
}

func (s *PatternStore) repinBatch(
	ctx context.Context,
	tx pgx.Tx,
	siteID, patternID, versionID uuid.UUID,
	ids []uuid.UUID,
	processed, skipped int,
) (int, int, error) {
	q := sqlc.New(tx)

	rows, err := q.GetPageVersionBlocks(ctx, sqlc.GetPageVersionBlocksParams{
		SiteID:  siteID,
		Column2: ids,
	})
	if err != nil {
		return processed, skipped, fmt.Errorf("getting page version blocks: %w", err)
	}

	for _, row := range rows {
		updated, changed := repinBlocks(decodeBlocks(row.Blocks), patternID, versionID)
		if !changed {
			skipped++
			continue
		}

		raw, err := encodeBlocks(updated)
		if err != nil {
			return processed, skipped, err
		}

		affected, err := q.UpdatePageVersionBlocks(ctx, sqlc.UpdatePageVersionBlocksParams{
			ID:       row.ID,
			SiteID:   siteID,
			Blocks:   raw,
			Revision: row.Revision,
		})
		if err != nil {
			return processed, skipped, fmt.Errorf("updating page version blocks: %w", err)
		}
		if affected == 0 {
			// A concurrent save moved the revision; the reference stays as it was.
			skipped++
			continue
		}
		processed++
	}

	return processed, skipped, nil
}

func (s *PatternStore) rollout(
	ctx context.Context,
	siteID, patternID, rolloutID uuid.UUID,
) (PatternRollout, error) {
	var rollout PatternRollout

	err := database.WithScope(ctx, s.pool, patternScope(Viewer{}, siteID), func(tx pgx.Tx) error {
		row, err := sqlc.New(tx).GetPatternRollout(ctx, sqlc.GetPatternRolloutParams{
			ID:        rolloutID,
			PatternID: patternID,
			SiteID:    siteID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrRolloutNotFound
		}
		if err != nil {
			return fmt.Errorf("getting pattern rollout: %w", err)
		}
		rollout = rolloutFromRow(row)
		return nil
	})
	if err != nil {
		return PatternRollout{}, err
	}

	return rollout, nil
}

func (s *PatternStore) startRollout(
	ctx context.Context,
	siteID, rolloutID uuid.UUID,
	total int,
) error {
	return database.WithScope(ctx, s.pool, patternScope(Viewer{}, siteID), func(tx pgx.Tx) error {
		return sqlc.New(tx).StartPatternRollout(ctx, sqlc.StartPatternRolloutParams{
			ID:     rolloutID,
			SiteID: siteID,
			Total:  int32(total),
		})
	})
}

func (s *PatternStore) finishRollout(
	ctx context.Context,
	siteID, rolloutID uuid.UUID,
	status string,
	processed, skipped, failed int,
	message string,
) error {
	return database.WithScope(ctx, s.pool, patternScope(Viewer{}, siteID), func(tx pgx.Tx) error {
		return sqlc.New(tx).FinishPatternRollout(ctx, sqlc.FinishPatternRolloutParams{
			ID:        rolloutID,
			SiteID:    siteID,
			Status:    status,
			Processed: int32(processed),
			Skipped:   int32(skipped),
			Failed:    int32(failed),
			Error:     message,
		})
	})
}

// repinBlocks swaps the pinned version of every block that references the
// pattern. It returns the blocks and whether anything changed.
func repinBlocks(blocks []page.Block, patternID, versionID uuid.UUID) ([]page.Block, bool) {
	pattern := patternID.String()
	target := versionID.String()
	changed := false

	for index := range blocks {
		block := &blocks[index]
		if block.Type != PatternType || block.Props == nil {
			continue
		}
		if id, _ := block.Props["pattern_id"].(string); id != pattern {
			continue
		}
		if current, _ := block.Props["pattern_version_id"].(string); current == target {
			continue
		}
		block.Props["pattern_version_id"] = target
		changed = true
	}

	return blocks, changed
}
