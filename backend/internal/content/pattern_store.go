package content

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"root-cms/internal/page"
	"root-cms/internal/shared/database"
	"root-cms/internal/shared/sqlc"
)

const (
	patternsNameConstraint = "patterns_site_id_name_key"
	rolloutActiveIndex     = "pattern_rollouts_one_active_idx"
)

// JobInserter queues a roll-out in the same transaction as its row.
type JobInserter interface {
	InsertPatternRollout(ctx context.Context, tx pgx.Tx, rolloutID, siteID, patternID uuid.UUID) error
}

// PatternStore reads and writes patterns over sqlc. Every call runs in a scoped
// transaction, so RLS filters what the role can see.
type PatternStore struct {
	pool *pgxpool.Pool
	jobs JobInserter
}

// NewPatternStore binds the store to the shared pool.
func NewPatternStore(pool *pgxpool.Pool, jobs JobInserter) *PatternStore {
	return &PatternStore{pool: pool, jobs: jobs}
}

// Create inserts a pattern and its first version.
func (s *PatternStore) Create(
	ctx context.Context,
	actor Actor,
	siteID uuid.UUID,
	name string,
	blocks []page.Block,
) (Pattern, error) {
	pattern := Pattern{
		ID:     uuid.New(),
		SiteID: siteID,
		Name:   name,
		Blocks: blocks,
	}

	err := database.WithScope(ctx, s.pool, patternScope(actor.Viewer(), siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.InsertPattern(ctx, sqlc.InsertPatternParams{
			ID:        pattern.ID,
			SiteID:    siteID,
			Name:      name,
			CreatedBy: pgUUID(actor.UserID),
		}); err != nil {
			if patternUniqueViolation(err, patternsNameConstraint) {
				return ErrPatternNameTaken
			}
			return fmt.Errorf("inserting pattern: %w", err)
		}

		version, err := insertPatternVersion(ctx, q, actor, pattern.ID, siteID, blocks)
		if err != nil {
			return err
		}

		row, err := q.UpdatePattern(ctx, sqlc.UpdatePatternParams{
			ID:               pattern.ID,
			SiteID:           siteID,
			Name:             name,
			CurrentVersionID: pgUUID(version.ID),
		})
		if err != nil {
			return fmt.Errorf("moving pattern current version: %w", err)
		}

		pattern.CurrentVersionID = version.ID
		pattern.CreatedAt = row.CreatedAt
		pattern.UpdatedAt = row.UpdatedAt
		return nil
	})
	if err != nil {
		return Pattern{}, err
	}

	return pattern, nil
}

// Get returns one pattern with the blocks of its current version.
func (s *PatternStore) Get(
	ctx context.Context,
	viewer Viewer,
	siteID, patternID uuid.UUID,
) (Pattern, error) {
	var pattern Pattern

	err := database.WithScope(ctx, s.pool, patternScope(viewer, siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		row, err := q.GetPattern(ctx, sqlc.GetPatternParams{ID: patternID, SiteID: siteID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPatternNotFound
		}
		if err != nil {
			return fmt.Errorf("getting pattern: %w", err)
		}
		pattern = patternFromRow(row)

		if pattern.CurrentVersionID == uuid.Nil {
			return ErrPatternNotFound
		}

		version, err := q.GetPatternVersionForPattern(ctx, sqlc.GetPatternVersionForPatternParams{
			ID:        pattern.CurrentVersionID,
			PatternID: patternID,
			SiteID:    siteID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPatternNotFound
		}
		if err != nil {
			return fmt.Errorf("getting pattern version: %w", err)
		}
		pattern.Blocks = decodeBlocks(version.Blocks)
		return nil
	})
	if err != nil {
		return Pattern{}, err
	}

	return pattern, nil
}

// List returns a page of pattern summaries and the total count.
func (s *PatternStore) List(
	ctx context.Context,
	viewer Viewer,
	siteID uuid.UUID,
	limit, offset int32,
) ([]PatternSummary, int64, error) {
	items := []PatternSummary{}
	var total int64

	err := database.WithScope(ctx, s.pool, patternScope(viewer, siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		rows, err := q.ListPatterns(ctx, sqlc.ListPatternsParams{
			SiteID: siteID,
			Limit:  limit,
			Offset: offset,
		})
		if err != nil {
			return fmt.Errorf("listing patterns: %w", err)
		}
		for _, row := range rows {
			items = append(items, PatternSummary{
				ID:               row.ID,
				Name:             row.Name,
				CurrentVersionID: uuidFromPg(row.CurrentVersionID),
				UpdatedAt:        row.UpdatedAt,
			})
		}

		total, err = q.CountPatterns(ctx, siteID)
		if err != nil {
			return fmt.Errorf("counting patterns: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// Update appends a new immutable version and moves the current pointer.
func (s *PatternStore) Update(
	ctx context.Context,
	actor Actor,
	siteID, patternID uuid.UUID,
	name string,
	blocks []page.Block,
) (Pattern, error) {
	pattern := Pattern{ID: patternID, SiteID: siteID, Name: name, Blocks: blocks}

	err := database.WithScope(ctx, s.pool, patternScope(actor.Viewer(), siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.GetPattern(ctx, sqlc.GetPatternParams{ID: patternID, SiteID: siteID}); errors.Is(err, pgx.ErrNoRows) {
			return ErrPatternNotFound
		} else if err != nil {
			return fmt.Errorf("getting pattern: %w", err)
		}

		version, err := insertPatternVersion(ctx, q, actor, patternID, siteID, blocks)
		if err != nil {
			return err
		}

		row, err := q.UpdatePattern(ctx, sqlc.UpdatePatternParams{
			ID:               patternID,
			SiteID:           siteID,
			Name:             name,
			CurrentVersionID: pgUUID(version.ID),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPatternNotFound
		}
		if err != nil {
			if patternUniqueViolation(err, patternsNameConstraint) {
				return ErrPatternNameTaken
			}
			return fmt.Errorf("updating pattern: %w", err)
		}

		pattern.CurrentVersionID = version.ID
		pattern.CreatedAt = row.CreatedAt
		pattern.UpdatedAt = row.UpdatedAt
		return nil
	})
	if err != nil {
		return Pattern{}, err
	}

	return pattern, nil
}

// Delete removes a pattern only when no page version references it.
func (s *PatternStore) Delete(
	ctx context.Context,
	viewer Viewer,
	siteID, patternID uuid.UUID,
) error {
	return database.WithScope(ctx, s.pool, patternScope(viewer, siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		total, err := q.CountPageVersionsUsingPattern(ctx, sqlc.CountPageVersionsUsingPatternParams{
			SiteID:  siteID,
			Column2: patternFilter(patternID),
		})
		if err != nil {
			return fmt.Errorf("counting pattern usages: %w", err)
		}
		if total > 0 {
			return ErrPatternInUse
		}

		deleted, err := q.DeletePattern(ctx, sqlc.DeletePatternParams{ID: patternID, SiteID: siteID})
		if err != nil {
			return fmt.Errorf("deleting pattern: %w", err)
		}
		if deleted == 0 {
			return ErrPatternNotFound
		}
		return nil
	})
}

// Usages lists the page versions that reference the pattern.
func (s *PatternStore) Usages(
	ctx context.Context,
	viewer Viewer,
	siteID, patternID uuid.UUID,
	limit, offset int32,
) ([]PatternUsage, int64, error) {
	items := []PatternUsage{}
	var total int64

	err := database.WithScope(ctx, s.pool, patternScope(viewer, siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.GetPattern(ctx, sqlc.GetPatternParams{ID: patternID, SiteID: siteID}); errors.Is(err, pgx.ErrNoRows) {
			return ErrPatternNotFound
		} else if err != nil {
			return fmt.Errorf("getting pattern: %w", err)
		}

		filter := patternFilter(patternID)
		rows, err := q.ListPageVersionsUsingPattern(ctx, sqlc.ListPageVersionsUsingPatternParams{
			SiteID:  siteID,
			Column2: filter,
			Limit:   limit,
			Offset:  offset,
		})
		if err != nil {
			return fmt.Errorf("listing pattern usages: %w", err)
		}
		for _, row := range rows {
			items = append(items, PatternUsage{
				PageID:      row.PageID,
				Path:        row.Path,
				PageStatus:  page.PageStatus(row.PageStatus),
				VersionID:   row.VersionID,
				VersionName: row.VersionName,
				Revision:    row.Revision,
			})
		}

		total, err = q.CountPageVersionsUsingPattern(ctx, sqlc.CountPageVersionsUsingPatternParams{
			SiteID:  siteID,
			Column2: filter,
		})
		if err != nil {
			return fmt.Errorf("counting pattern usages: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// PatternVersionExists reports whether a pinned version belongs to the pattern
// and the site. It is the validation hook for pattern blocks.
func (s *PatternStore) PatternVersionExists(
	ctx context.Context,
	siteID, patternID, versionID uuid.UUID,
) (bool, error) {
	exists := false

	err := database.WithScope(ctx, s.pool, patternScope(Viewer{}, siteID), func(tx pgx.Tx) error {
		_, err := sqlc.New(tx).GetPatternVersionForPattern(ctx, sqlc.GetPatternVersionForPatternParams{
			ID:        versionID,
			PatternID: patternID,
			SiteID:    siteID,
		})
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return nil
		case err != nil:
			return fmt.Errorf("checking pattern version: %w", err)
		}
		exists = true
		return nil
	})
	if err != nil {
		return false, err
	}

	return exists, nil
}

// BlocksByVersionIDs resolves pinned pattern versions for the renderer.
func (s *PatternStore) BlocksByVersionIDs(
	ctx context.Context,
	siteID uuid.UUID,
	ids []uuid.UUID,
) (map[uuid.UUID][]page.Block, error) {
	blocks := make(map[uuid.UUID][]page.Block, len(ids))
	if len(ids) == 0 {
		return blocks, nil
	}

	err := database.WithScope(ctx, s.pool, patternScope(Viewer{}, siteID), func(tx pgx.Tx) error {
		rows, err := sqlc.New(tx).ListPatternVersionBlocks(ctx, sqlc.ListPatternVersionBlocksParams{
			SiteID:  siteID,
			Column2: ids,
		})
		if err != nil {
			return fmt.Errorf("listing pattern version blocks: %w", err)
		}
		for _, row := range rows {
			blocks[row.ID] = decodeBlocks(row.Blocks)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return blocks, nil
}

// CreateRollout counts the references, stores the roll-out and queues its job
// in one transaction.
func (s *PatternStore) CreateRollout(
	ctx context.Context,
	actor Actor,
	siteID, patternID, versionID uuid.UUID,
) (PatternRollout, error) {
	if s.jobs == nil {
		return PatternRollout{}, errors.New("pattern rollouts are not configured")
	}

	var rollout PatternRollout

	err := database.WithScope(ctx, s.pool, patternScope(actor.Viewer(), siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.GetPatternVersionForPattern(ctx, sqlc.GetPatternVersionForPatternParams{
			ID:        versionID,
			PatternID: patternID,
			SiteID:    siteID,
		}); errors.Is(err, pgx.ErrNoRows) {
			return ErrPatternVersionNotFound
		} else if err != nil {
			return fmt.Errorf("getting pattern version: %w", err)
		}

		total, err := q.CountPageVersionsUsingPattern(ctx, sqlc.CountPageVersionsUsingPatternParams{
			SiteID:  siteID,
			Column2: patternFilter(patternID),
		})
		if err != nil {
			return fmt.Errorf("counting pattern usages: %w", err)
		}

		row, err := q.InsertPatternRollout(ctx, sqlc.InsertPatternRolloutParams{
			ID:        uuid.New(),
			SiteID:    siteID,
			PatternID: patternID,
			VersionID: versionID,
			Total:     int32(total),
			CreatedBy: pgUUID(actor.UserID),
		})
		if err != nil {
			if patternUniqueViolation(err, rolloutActiveIndex) {
				return ErrRolloutInProgress
			}
			return fmt.Errorf("inserting pattern rollout: %w", err)
		}

		if err := s.jobs.InsertPatternRollout(ctx, tx, row.ID, siteID, patternID); err != nil {
			return err
		}

		rollout = rolloutFromRow(row)
		return nil
	})
	if err != nil {
		return PatternRollout{}, err
	}

	return rollout, nil
}

// GetRollout returns the progress of one roll-out.
func (s *PatternStore) GetRollout(
	ctx context.Context,
	viewer Viewer,
	siteID, patternID, rolloutID uuid.UUID,
) (PatternRollout, error) {
	var rollout PatternRollout

	err := database.WithScope(ctx, s.pool, patternScope(viewer, siteID), func(tx pgx.Tx) error {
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

func insertPatternVersion(
	ctx context.Context,
	q *sqlc.Queries,
	actor Actor,
	patternID, siteID uuid.UUID,
	blocks []page.Block,
) (sqlc.PatternVersion, error) {
	raw, err := encodeBlocks(blocks)
	if err != nil {
		return sqlc.PatternVersion{}, err
	}

	version, err := q.InsertPatternVersion(ctx, sqlc.InsertPatternVersionParams{
		ID:        uuid.New(),
		SiteID:    siteID,
		PatternID: patternID,
		Blocks:    raw,
		CreatedBy: pgUUID(actor.UserID),
		ActorKind: actor.Kind,
	})
	if err != nil {
		return sqlc.PatternVersion{}, fmt.Errorf("inserting pattern version: %w", err)
	}

	return version, nil
}

func patternFromRow(row sqlc.Pattern) Pattern {
	return Pattern{
		ID:               row.ID,
		SiteID:           row.SiteID,
		Name:             row.Name,
		CurrentVersionID: uuidFromPg(row.CurrentVersionID),
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}
}

func rolloutFromRow(row sqlc.PatternRollout) PatternRollout {
	return PatternRollout{
		ID:        row.ID,
		PatternID: row.PatternID,
		VersionID: row.VersionID,
		Status:    row.Status,
		Total:     int(row.Total),
		Processed: int(row.Processed),
		Skipped:   int(row.Skipped),
		Failed:    int(row.Failed),
		Error:     row.Error,
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func patternFilter(patternID uuid.UUID) []byte {
	raw, _ := json.Marshal([]map[string]any{{
		"type":  PatternType,
		"props": map[string]any{"pattern_id": patternID.String()},
	}})
	return raw
}

func patternUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == constraint
}

func patternScope(viewer Viewer, siteID uuid.UUID) database.Scope {
	return database.Scope{
		SiteID:    siteID,
		UserID:    viewer.UserID,
		Workspace: viewer.Workspace,
	}
}

func uuidFromPg(value pgtype.UUID) uuid.UUID {
	if !value.Valid {
		return uuid.Nil
	}
	return uuid.UUID(value.Bytes)
}

func pgUUID(id uuid.UUID) pgtype.UUID {
	if id == uuid.Nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: [16]byte(id), Valid: true}
}

func encodeBlocks(blocks []page.Block) ([]byte, error) {
	if blocks == nil {
		blocks = []page.Block{}
	}
	raw, err := json.Marshal(blocks)
	if err != nil {
		return nil, fmt.Errorf("encoding blocks: %w", err)
	}
	return raw, nil
}

func decodeBlocks(raw []byte) []page.Block {
	blocks := []page.Block{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &blocks)
	}
	return blocks
}
