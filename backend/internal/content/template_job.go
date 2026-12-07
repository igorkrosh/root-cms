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

// PageTemplateRolloutJobKind is the River job kind of a page template roll-out.
const PageTemplateRolloutJobKind = "page_template_rollout"

// PageTemplateRolloutArgs is the payload of a roll-out job.
type PageTemplateRolloutArgs struct {
	RolloutID  uuid.UUID `json:"rollout_id"`
	SiteID     uuid.UUID `json:"site_id"`
	TemplateID uuid.UUID `json:"template_id"`
}

// Kind implements river.JobArgs.
func (PageTemplateRolloutArgs) Kind() string {
	return PageTemplateRolloutJobKind
}

// RiverInserter queues page template roll-outs inside the caller's transaction.
type RiverInserter struct {
	client *river.Client[pgx.Tx]
}

// NewRiverInserter binds the inserter to a River client.
func NewRiverInserter(client *river.Client[pgx.Tx]) *RiverInserter {
	return &RiverInserter{client: client}
}

// InsertPageTemplateRollout inserts the job in the same transaction as the
// rollout row, so a crash cannot leave a row without a job.
func (i *RiverInserter) InsertPageTemplateRollout(
	ctx context.Context,
	tx pgx.Tx,
	rolloutID, siteID, templateID uuid.UUID,
) error {
	_, err := i.client.InsertTx(ctx, tx, PageTemplateRolloutArgs{
		RolloutID:  rolloutID,
		SiteID:     siteID,
		TemplateID: templateID,
	}, &river.InsertOpts{MaxAttempts: 3})
	if err != nil {
		return fmt.Errorf("inserting page template rollout job: %w", err)
	}
	return nil
}

// PageTemplateRolloutWorker processes queued page template roll-outs.
type PageTemplateRolloutWorker struct {
	river.WorkerDefaults[PageTemplateRolloutArgs]

	Store    *TemplateStore
	Registry *Registry
	Logger   *slog.Logger
}

// Timeout gives a large roll-out time to finish; the default is too short.
func (w *PageTemplateRolloutWorker) Timeout(*river.Job[PageTemplateRolloutArgs]) time.Duration {
	return 30 * time.Minute
}

// Work repins every bound page to the target template version.
func (w *PageTemplateRolloutWorker) Work(
	ctx context.Context,
	job *river.Job[PageTemplateRolloutArgs],
) error {
	if w.Logger != nil {
		w.Logger.Info(
			"page template rollout started",
			"rollout_id", job.Args.RolloutID,
			"template_id", job.Args.TemplateID,
			"site_id", job.Args.SiteID,
		)
	}

	if err := w.Store.ProcessRollout(
		ctx,
		job.Args.RolloutID,
		job.Args.SiteID,
		job.Args.TemplateID,
		w.Registry,
	); err != nil {
		if w.Logger != nil {
			w.Logger.Error(
				"page template rollout failed",
				"rollout_id", job.Args.RolloutID,
				"template_id", job.Args.TemplateID,
				"error", err,
			)
		}
		return err
	}

	return nil
}
