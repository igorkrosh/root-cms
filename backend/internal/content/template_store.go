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
	pageTemplatesNameConstraint = "page_templates_site_id_name_key"
	templateRolloutActiveIndex  = "page_template_rollouts_one_active_idx"
)

// JobInserter queues a page template roll-out in the same transaction as its
// row.
type JobInserter interface {
	InsertPageTemplateRollout(
		ctx context.Context,
		tx pgx.Tx,
		rolloutID, siteID, templateID uuid.UUID,
	) error
}

// TemplateStore reads and writes page templates over sqlc. Every call runs in a
// scoped transaction, so RLS filters what the role can see.
type TemplateStore struct {
	pool *pgxpool.Pool
	jobs JobInserter
}

// NewTemplateStore binds the store to the shared pool.
func NewTemplateStore(pool *pgxpool.Pool, jobs JobInserter) *TemplateStore {
	return &TemplateStore{pool: pool, jobs: jobs}
}

// Create inserts a page template and its first version.
func (s *TemplateStore) Create(
	ctx context.Context,
	actor Actor,
	siteID uuid.UUID,
	name, versionName, layout string,
	slots []TemplateSlot,
) (PageTemplate, error) {
	template := PageTemplate{
		ID:          uuid.New(),
		SiteID:      siteID,
		Name:        name,
		VersionName: versionName,
		Layout:      layout,
		Blocks:      slots,
	}

	err := database.WithScope(ctx, s.pool, templateScope(actor.Viewer(), siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.InsertPageTemplate(ctx, sqlc.InsertPageTemplateParams{
			ID:        template.ID,
			SiteID:    siteID,
			Name:      name,
			CreatedBy: pgUUID(actor.UserID),
		}); err != nil {
			if isUniqueViolation(err, pageTemplatesNameConstraint) {
				return ErrPageTemplateNameTaken
			}
			return fmt.Errorf("inserting page template: %w", err)
		}

		version, err := insertTemplateVersion(ctx, q, actor, template.ID, siteID, versionName, layout, slots)
		if err != nil {
			return err
		}

		row, err := q.UpdatePageTemplate(ctx, sqlc.UpdatePageTemplateParams{
			ID:               template.ID,
			SiteID:           siteID,
			Name:             name,
			CurrentVersionID: pgUUID(version.ID),
		})
		if err != nil {
			return fmt.Errorf("moving page template current version: %w", err)
		}

		template.CurrentVersionID = version.ID
		template.CreatedAt = row.CreatedAt
		template.UpdatedAt = row.UpdatedAt
		template.RemovedBlocks = []TemplateSlot{}
		return nil
	})
	if err != nil {
		return PageTemplate{}, err
	}

	return template, nil
}

// Get returns one page template with its current slots and its removed slots.
func (s *TemplateStore) Get(
	ctx context.Context,
	viewer Viewer,
	siteID, templateID uuid.UUID,
) (PageTemplate, error) {
	var template PageTemplate

	err := database.WithScope(ctx, s.pool, templateScope(viewer, siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		row, err := q.GetPageTemplate(ctx, sqlc.GetPageTemplateParams{ID: templateID, SiteID: siteID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPageTemplateNotFound
		}
		if err != nil {
			return fmt.Errorf("getting page template: %w", err)
		}
		template = pageTemplateFromRow(row)

		if template.CurrentVersionID == uuid.Nil {
			return ErrPageTemplateNotFound
		}

		version, err := q.GetPageTemplateVersion(ctx, sqlc.GetPageTemplateVersionParams{
			ID:         template.CurrentVersionID,
			TemplateID: templateID,
			SiteID:     siteID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPageTemplateNotFound
		}
		if err != nil {
			return fmt.Errorf("getting page template version: %w", err)
		}
		template.Layout = version.Layout
		template.VersionName = version.Name
		template.Blocks = decodeSlots(version.Blocks)

		removed, err := q.ListRetiredPageTemplateBlocks(ctx, sqlc.ListRetiredPageTemplateBlocksParams{
			TemplateID: templateID,
			SiteID:     siteID,
		})
		if err != nil {
			return fmt.Errorf("listing removed page template slots: %w", err)
		}

		current := make(map[string]bool, len(template.Blocks))
		for _, slot := range template.Blocks {
			current[slot.SlotID] = true
		}
		template.RemovedBlocks = make([]TemplateSlot, 0, len(removed))
		for _, row := range removed {
			if current[row.SlotID] {
				continue
			}
			template.RemovedBlocks = append(template.RemovedBlocks, TemplateSlot{
				SlotID: row.SlotID,
				Type:   row.Type,
				Label:  row.Label,
			})
		}

		return nil
	})
	if err != nil {
		return PageTemplate{}, err
	}

	return template, nil
}

// List returns a page of page template summaries.
func (s *TemplateStore) List(
	ctx context.Context,
	viewer Viewer,
	siteID uuid.UUID,
	limit, offset int32,
) ([]PageTemplateSummary, int64, error) {
	items := []PageTemplateSummary{}
	var total int64

	err := database.WithScope(ctx, s.pool, templateScope(viewer, siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		rows, err := q.ListPageTemplates(ctx, sqlc.ListPageTemplatesParams{
			SiteID: siteID,
			Limit:  limit,
			Offset: offset,
		})
		if err != nil {
			return fmt.Errorf("listing page templates: %w", err)
		}
		for _, row := range rows {
			items = append(items, PageTemplateSummary{
				ID:               row.ID,
				Name:             row.Name,
				Layout:           row.Layout,
				CurrentVersionID: uuidFromPg(row.CurrentVersionID),
				UpdatedAt:        row.UpdatedAt,
			})
		}

		total, err = q.CountPageTemplates(ctx, siteID)
		if err != nil {
			return fmt.Errorf("counting page templates: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// Update appends a new immutable version and moves the current pointer.
func (s *TemplateStore) Update(
	ctx context.Context,
	actor Actor,
	siteID, templateID uuid.UUID,
	name, versionName, layout string,
	slots []TemplateSlot,
) (PageTemplate, error) {
	err := database.WithScope(ctx, s.pool, templateScope(actor.Viewer(), siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.GetPageTemplate(ctx, sqlc.GetPageTemplateParams{
			ID:     templateID,
			SiteID: siteID,
		}); errors.Is(err, pgx.ErrNoRows) {
			return ErrPageTemplateNotFound
		} else if err != nil {
			return fmt.Errorf("getting page template: %w", err)
		}

		version, err := insertTemplateVersion(ctx, q, actor, templateID, siteID, versionName, layout, slots)
		if err != nil {
			return err
		}

		if _, err := q.UpdatePageTemplate(ctx, sqlc.UpdatePageTemplateParams{
			ID:               templateID,
			SiteID:           siteID,
			Name:             name,
			CurrentVersionID: pgUUID(version.ID),
		}); err != nil {
			if isUniqueViolation(err, pageTemplatesNameConstraint) {
				return ErrPageTemplateNameTaken
			}
			return fmt.Errorf("updating page template: %w", err)
		}

		return nil
	})
	if err != nil {
		return PageTemplate{}, err
	}

	return s.Get(ctx, actor.Viewer(), siteID, templateID)
}

// Delete removes a page template only when no page is bound to it.
func (s *TemplateStore) Delete(
	ctx context.Context,
	viewer Viewer,
	siteID, templateID uuid.UUID,
) error {
	return database.WithScope(ctx, s.pool, templateScope(viewer, siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		total, err := q.CountPageTemplateUsages(ctx, sqlc.CountPageTemplateUsagesParams{
			SiteID:     siteID,
			TemplateID: pgUUID(templateID),
		})
		if err != nil {
			return fmt.Errorf("counting page template usages: %w", err)
		}
		if total > 0 {
			return ErrPageTemplateInUse
		}

		deleted, err := q.DeletePageTemplate(ctx, sqlc.DeletePageTemplateParams{
			ID:     templateID,
			SiteID: siteID,
		})
		if err != nil {
			if isForeignKeyViolation(err) {
				return ErrPageTemplateInUse
			}
			return fmt.Errorf("deleting page template: %w", err)
		}
		if deleted == 0 {
			return ErrPageTemplateNotFound
		}
		return nil
	})
}

// Usages lists the pages bound to the template.
func (s *TemplateStore) Usages(
	ctx context.Context,
	viewer Viewer,
	siteID, templateID uuid.UUID,
	limit, offset int32,
) ([]PageTemplateUsage, int64, error) {
	items := []PageTemplateUsage{}
	var total int64

	err := database.WithScope(ctx, s.pool, templateScope(viewer, siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.GetPageTemplate(ctx, sqlc.GetPageTemplateParams{
			ID:     templateID,
			SiteID: siteID,
		}); errors.Is(err, pgx.ErrNoRows) {
			return ErrPageTemplateNotFound
		} else if err != nil {
			return fmt.Errorf("getting page template: %w", err)
		}

		rows, err := q.ListPageTemplateUsages(ctx, sqlc.ListPageTemplateUsagesParams{
			SiteID:     siteID,
			TemplateID: pgUUID(templateID),
			Limit:      limit,
			Offset:     offset,
		})
		if err != nil {
			return fmt.Errorf("listing page template usages: %w", err)
		}
		for _, row := range rows {
			items = append(items, PageTemplateUsage{
				PageID:       row.PageID,
				Path:         row.Path,
				PageStatus:   page.PageStatus(row.PageStatus),
				VersionCount: row.VersionCount,
				UpdatedAt:    row.UpdatedAt,
			})
		}

		total, err = q.CountPageTemplateUsages(ctx, sqlc.CountPageTemplateUsagesParams{
			SiteID:     siteID,
			TemplateID: pgUUID(templateID),
		})
		if err != nil {
			return fmt.Errorf("counting page template usages: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// Current returns the current version of a template. It is what the page
// feature calls when it instantiates a page from a template.
func (s *TemplateStore) Current(
	ctx context.Context,
	siteID, templateID uuid.UUID,
) (TemplateVersion, error) {
	var version TemplateVersion

	err := database.WithScope(ctx, s.pool, templateScope(Viewer{}, siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		template, err := q.GetPageTemplate(ctx, sqlc.GetPageTemplateParams{
			ID:     templateID,
			SiteID: siteID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPageTemplateNotFound
		}
		if err != nil {
			return fmt.Errorf("getting page template: %w", err)
		}

		currentVersionID := uuidFromPg(template.CurrentVersionID)
		if currentVersionID == uuid.Nil {
			return ErrPageTemplateNotFound
		}

		row, err := q.GetPageTemplateVersion(ctx, sqlc.GetPageTemplateVersionParams{
			ID:         currentVersionID,
			TemplateID: templateID,
			SiteID:     siteID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPageTemplateNotFound
		}
		if err != nil {
			return fmt.Errorf("getting page template version: %w", err)
		}

		version = TemplateVersion{
			ID:         row.ID,
			TemplateID: row.TemplateID,
			Name:       row.Name,
			Layout:     row.Layout,
			Slots:      decodeSlots(row.Blocks),
			AuthorID:   uuidFromPg(row.CreatedBy),
			ActorKind:  row.ActorKind,
			CreatedAt:  row.CreatedAt,
		}
		return nil
	})
	if err != nil {
		return TemplateVersion{}, err
	}

	return version, nil
}

// Version returns one immutable template version.
func (s *TemplateStore) Version(
	ctx context.Context,
	siteID, versionID uuid.UUID,
) (TemplateVersion, error) {
	var version TemplateVersion

	err := database.WithScope(ctx, s.pool, templateScope(Viewer{}, siteID), func(tx pgx.Tx) error {
		row, err := sqlc.New(tx).GetPageTemplateVersionByID(ctx, sqlc.GetPageTemplateVersionByIDParams{
			ID:     versionID,
			SiteID: siteID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPageTemplateVersionNotFound
		}
		if err != nil {
			return fmt.Errorf("getting page template version: %w", err)
		}

		version = TemplateVersion{
			ID:         row.ID,
			TemplateID: row.TemplateID,
			Name:       row.Name,
			Layout:     row.Layout,
			Slots:      decodeSlots(row.Blocks),
			AuthorID:   uuidFromPg(row.CreatedBy),
			ActorKind:  row.ActorKind,
			CreatedAt:  row.CreatedAt,
		}
		return nil
	})
	if err != nil {
		return TemplateVersion{}, err
	}

	return version, nil
}

// ListVersions returns a page of immutable template versions.
func (s *TemplateStore) ListVersions(
	ctx context.Context,
	viewer Viewer,
	siteID, templateID uuid.UUID,
	limit, offset int32,
) ([]TemplateVersionSummary, int64, error) {
	items := []TemplateVersionSummary{}
	var total int64

	err := database.WithScope(ctx, s.pool, templateScope(viewer, siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.GetPageTemplate(ctx, sqlc.GetPageTemplateParams{
			ID:     templateID,
			SiteID: siteID,
		}); errors.Is(err, pgx.ErrNoRows) {
			return ErrPageTemplateNotFound
		} else if err != nil {
			return fmt.Errorf("getting page template: %w", err)
		}

		rows, err := q.ListPageTemplateVersions(ctx, sqlc.ListPageTemplateVersionsParams{
			TemplateID: templateID,
			SiteID:     siteID,
			Limit:      limit,
			Offset:     offset,
		})
		if err != nil {
			return fmt.Errorf("listing page template versions: %w", err)
		}
		for _, row := range rows {
			items = append(items, TemplateVersionSummary{
				ID:                     row.ID,
				Name:                   row.Name,
				Layout:                 row.Layout,
				SlotCount:              int(row.SlotCount),
				IsCurrent:              row.IsCurrent,
				PinnedPageVersionCount: row.PinnedPageVersionCount,
				AuthorID:               uuidFromPg(row.CreatedBy),
				AuthorEmail:            row.AuthorEmail,
				ActorKind:              row.ActorKind,
				CreatedAt:              row.CreatedAt,
			})
		}

		total, err = q.CountPageTemplateVersions(ctx, sqlc.CountPageTemplateVersionsParams{
			TemplateID: templateID,
			SiteID:     siteID,
		})
		if err != nil {
			return fmt.Errorf("counting page template versions: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// VersionDetail returns one version with its author.
func (s *TemplateStore) VersionDetail(
	ctx context.Context,
	viewer Viewer,
	siteID, templateID, versionID uuid.UUID,
) (TemplateVersion, error) {
	var version TemplateVersion

	err := database.WithScope(ctx, s.pool, templateScope(viewer, siteID), func(tx pgx.Tx) error {
		row, err := sqlc.New(tx).GetPageTemplateVersionDetail(
			ctx,
			sqlc.GetPageTemplateVersionDetailParams{
				ID:         versionID,
				TemplateID: templateID,
				SiteID:     siteID,
			},
		)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrPageTemplateVersionNotFound
		}
		if err != nil {
			return fmt.Errorf("getting page template version: %w", err)
		}

		version = TemplateVersion{
			ID:          row.ID,
			TemplateID:  row.TemplateID,
			Name:        row.Name,
			Layout:      row.Layout,
			Slots:       decodeSlots(row.Blocks),
			AuthorID:    uuidFromPg(row.CreatedBy),
			AuthorEmail: row.AuthorEmail,
			ActorKind:   row.ActorKind,
			CreatedAt:   row.CreatedAt,
		}
		return nil
	})
	if err != nil {
		return TemplateVersion{}, err
	}

	return version, nil
}

// SetCurrentVersion moves the current pointer to an existing version.
func (s *TemplateStore) SetCurrentVersion(
	ctx context.Context,
	actor Actor,
	siteID, templateID, versionID uuid.UUID,
) (PageTemplate, error) {
	err := database.WithScope(ctx, s.pool, templateScope(actor.Viewer(), siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.GetPageTemplateVersion(ctx, sqlc.GetPageTemplateVersionParams{
			ID:         versionID,
			TemplateID: templateID,
			SiteID:     siteID,
		}); errors.Is(err, pgx.ErrNoRows) {
			return ErrPageTemplateVersionNotFound
		} else if err != nil {
			return fmt.Errorf("getting page template version: %w", err)
		}

		if _, err := q.SetPageTemplateCurrentVersion(
			ctx,
			sqlc.SetPageTemplateCurrentVersionParams{
				ID:               templateID,
				CurrentVersionID: pgUUID(versionID),
				SiteID:           siteID,
			},
		); errors.Is(err, pgx.ErrNoRows) {
			return ErrPageTemplateNotFound
		} else if err != nil {
			return fmt.Errorf("setting page template current version: %w", err)
		}

		return nil
	})
	if err != nil {
		return PageTemplate{}, err
	}

	return s.Get(ctx, actor.Viewer(), siteID, templateID)
}

// CreateRollout counts the bound versions, stores the roll-out and queues its
// job in one transaction.
func (s *TemplateStore) CreateRollout(
	ctx context.Context,
	actor Actor,
	siteID, templateID, versionID uuid.UUID,
) (PageTemplateRollout, error) {
	if s.jobs == nil {
		return PageTemplateRollout{}, errors.New("page template rollouts are not configured")
	}

	var rollout PageTemplateRollout

	err := database.WithScope(ctx, s.pool, templateScope(actor.Viewer(), siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.GetPageTemplateVersion(ctx, sqlc.GetPageTemplateVersionParams{
			ID:         versionID,
			TemplateID: templateID,
			SiteID:     siteID,
		}); errors.Is(err, pgx.ErrNoRows) {
			return ErrPageTemplateVersionNotFound
		} else if err != nil {
			return fmt.Errorf("getting page template version: %w", err)
		}

		total, err := q.CountPageTemplateVersionUsages(ctx, sqlc.CountPageTemplateVersionUsagesParams{
			SiteID:     siteID,
			TemplateID: pgUUID(templateID),
		})
		if err != nil {
			return fmt.Errorf("counting page template usages: %w", err)
		}

		row, err := q.InsertPageTemplateRollout(ctx, sqlc.InsertPageTemplateRolloutParams{
			ID:         uuid.New(),
			SiteID:     siteID,
			TemplateID: templateID,
			VersionID:  versionID,
			Total:      int32(total),
			CreatedBy:  pgUUID(actor.UserID),
		})
		if err != nil {
			if isUniqueViolation(err, templateRolloutActiveIndex) {
				return ErrTemplateRolloutInProgress
			}
			return fmt.Errorf("inserting page template rollout: %w", err)
		}

		if err := s.jobs.InsertPageTemplateRollout(ctx, tx, row.ID, siteID, templateID); err != nil {
			return err
		}

		rollout = rolloutFromRow(row)
		return nil
	})
	if err != nil {
		return PageTemplateRollout{}, err
	}

	return rollout, nil
}

// GetRollout returns the progress of one roll-out.
func (s *TemplateStore) GetRollout(
	ctx context.Context,
	viewer Viewer,
	siteID, templateID, rolloutID uuid.UUID,
) (PageTemplateRollout, error) {
	var rollout PageTemplateRollout

	err := database.WithScope(ctx, s.pool, templateScope(viewer, siteID), func(tx pgx.Tx) error {
		row, err := sqlc.New(tx).GetPageTemplateRollout(ctx, sqlc.GetPageTemplateRolloutParams{
			ID:         rolloutID,
			TemplateID: templateID,
			SiteID:     siteID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTemplateRolloutNotFound
		}
		if err != nil {
			return fmt.Errorf("getting page template rollout: %w", err)
		}
		rollout = rolloutFromRow(row)
		return nil
	})
	if err != nil {
		return PageTemplateRollout{}, err
	}

	return rollout, nil
}

func (s *TemplateStore) rollout(
	ctx context.Context,
	siteID, templateID, rolloutID uuid.UUID,
) (PageTemplateRollout, error) {
	var rollout PageTemplateRollout

	err := database.WithScope(ctx, s.pool, templateScope(Viewer{}, siteID), func(tx pgx.Tx) error {
		row, err := sqlc.New(tx).GetPageTemplateRollout(ctx, sqlc.GetPageTemplateRolloutParams{
			ID:         rolloutID,
			TemplateID: templateID,
			SiteID:     siteID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTemplateRolloutNotFound
		}
		if err != nil {
			return fmt.Errorf("getting page template rollout: %w", err)
		}
		rollout = rolloutFromRow(row)
		return nil
	})
	if err != nil {
		return PageTemplateRollout{}, err
	}

	return rollout, nil
}

func (s *TemplateStore) startRollout(
	ctx context.Context,
	siteID, rolloutID uuid.UUID,
	total int,
) error {
	return database.WithScope(ctx, s.pool, templateScope(Viewer{}, siteID), func(tx pgx.Tx) error {
		return sqlc.New(tx).StartPageTemplateRollout(ctx, sqlc.StartPageTemplateRolloutParams{
			ID:     rolloutID,
			SiteID: siteID,
			Total:  int32(total),
		})
	})
}

func (s *TemplateStore) finishRollout(
	ctx context.Context,
	siteID, rolloutID uuid.UUID,
	status string,
	processed, skipped, failed int,
	message string,
) error {
	return database.WithScope(ctx, s.pool, templateScope(Viewer{}, siteID), func(tx pgx.Tx) error {
		return sqlc.New(tx).FinishPageTemplateRollout(ctx, sqlc.FinishPageTemplateRolloutParams{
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

func insertTemplateVersion(
	ctx context.Context,
	q *sqlc.Queries,
	actor Actor,
	templateID, siteID uuid.UUID,
	versionName, layout string,
	slots []TemplateSlot,
) (sqlc.InsertPageTemplateVersionRow, error) {
	raw, err := encodeSlots(slots)
	if err != nil {
		return sqlc.InsertPageTemplateVersionRow{}, err
	}

	version, err := q.InsertPageTemplateVersion(ctx, sqlc.InsertPageTemplateVersionParams{
		ID:         uuid.New(),
		SiteID:     siteID,
		TemplateID: templateID,
		Name:       versionName,
		Layout:     layout,
		Blocks:     raw,
		CreatedBy:  pgUUID(actor.UserID),
		ActorKind:  actor.Kind,
	})
	if err != nil {
		return sqlc.InsertPageTemplateVersionRow{}, fmt.Errorf("inserting page template version: %w", err)
	}

	return version, nil
}

func pageTemplateFromRow(row sqlc.PageTemplate) PageTemplate {
	return PageTemplate{
		ID:               row.ID,
		SiteID:           row.SiteID,
		Name:             row.Name,
		Layout:           defaultLayout,
		CurrentVersionID: uuidFromPg(row.CurrentVersionID),
		CreatedAt:        row.CreatedAt,
		UpdatedAt:        row.UpdatedAt,
	}
}

func rolloutFromRow(row sqlc.PageTemplateRollout) PageTemplateRollout {
	return PageTemplateRollout{
		ID:         row.ID,
		TemplateID: row.TemplateID,
		VersionID:  row.VersionID,
		Status:     row.Status,
		Total:      int(row.Total),
		Processed:  int(row.Processed),
		Skipped:    int(row.Skipped),
		Failed:     int(row.Failed),
		Error:      row.Error,
		CreatedAt:  row.CreatedAt,
		UpdatedAt:  row.UpdatedAt,
	}
}

func templateScope(viewer Viewer, siteID uuid.UUID) database.Scope {
	return database.Scope{
		SiteID:    siteID,
		UserID:    viewer.UserID,
		Workspace: viewer.Workspace,
	}
}

func encodeSlots(slots []TemplateSlot) ([]byte, error) {
	if slots == nil {
		slots = []TemplateSlot{}
	}
	raw, err := json.Marshal(slots)
	if err != nil {
		return nil, fmt.Errorf("encoding template slots: %w", err)
	}
	return raw, nil
}

func decodeSlots(raw []byte) []TemplateSlot {
	slots := []TemplateSlot{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &slots)
	}
	return slots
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

func pgUUID(id uuid.UUID) pgtype.UUID {
	if id == uuid.Nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: id, Valid: true}
}

func uuidFromPg(value pgtype.UUID) uuid.UUID {
	if !value.Valid {
		return uuid.Nil
	}
	return value.Bytes
}

func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	return pgErr.Code == "23505" && pgErr.ConstraintName == constraint
}

func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	return pgErr.Code == "23503"
}
