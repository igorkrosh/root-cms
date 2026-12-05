package content

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
)

// PatternRolloutJobKind is the River job kind of a pattern roll-out.
const PatternRolloutJobKind = "pattern_rollout"

// PatternRolloutArgs is the payload of a roll-out job.
type PatternRolloutArgs struct {
	RolloutID uuid.UUID `json:"rollout_id"`
	SiteID    uuid.UUID `json:"site_id"`
	PatternID uuid.UUID `json:"pattern_id"`
}

// Kind implements river.JobArgs.
func (PatternRolloutArgs) Kind() string {
	return PatternRolloutJobKind
}

// RiverInserter queues pattern roll-outs inside the caller's transaction.
type RiverInserter struct {
	client *river.Client[pgx.Tx]
}

// NewRiverInserter binds the inserter to a River client.
func NewRiverInserter(client *river.Client[pgx.Tx]) *RiverInserter {
	return &RiverInserter{client: client}
}

// InsertPatternRollout inserts the job in the same transaction as the rollout
// row, so a crash cannot leave a row without a job.
func (i *RiverInserter) InsertPatternRollout(
	ctx context.Context,
	tx pgx.Tx,
	rolloutID, siteID, patternID uuid.UUID,
) error {
	_, err := i.client.InsertTx(ctx, tx, PatternRolloutArgs{
		RolloutID: rolloutID,
		SiteID:    siteID,
		PatternID: patternID,
	}, &river.InsertOpts{MaxAttempts: 3})
	if err != nil {
		return fmt.Errorf("inserting pattern rollout job: %w", err)
	}
	return nil
}

// PatternRolloutWorker processes queued roll-outs.
type PatternRolloutWorker struct {
	river.WorkerDefaults[PatternRolloutArgs]

	Store  *PatternStore
	Logger *slog.Logger
}

// Timeout gives a large roll-out time to finish; the default is too short.
func (w *PatternRolloutWorker) Timeout(*river.Job[PatternRolloutArgs]) time.Duration {
	return 30 * time.Minute
}

// Work repins every reference of the pattern.
func (w *PatternRolloutWorker) Work(ctx context.Context, job *river.Job[PatternRolloutArgs]) error {
	if w.Logger != nil {
		w.Logger.Info(
			"pattern rollout started",
			"rollout_id", job.Args.RolloutID,
			"pattern_id", job.Args.PatternID,
			"site_id", job.Args.SiteID,
		)
	}

	if err := w.Store.ProcessRollout(ctx, job.Args.RolloutID, job.Args.SiteID, job.Args.PatternID); err != nil {
		if w.Logger != nil {
			w.Logger.Error(
				"pattern rollout failed",
				"rollout_id", job.Args.RolloutID,
				"pattern_id", job.Args.PatternID,
				"error", err,
			)
		}
		return err
	}

	return nil
}
