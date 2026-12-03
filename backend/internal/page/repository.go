package page

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"root-cms/internal/shared/database"
	"root-cms/internal/shared/sqlc"
)

// Repository reads and writes pages over sqlc. Every call runs in a scoped
// transaction, so RLS filters what the role can see.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository binds the repository to the shared pool.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// List returns a page of pages and the total count.
func (r *Repository) List(
	ctx context.Context,
	viewer Viewer,
	siteID uuid.UUID,
	limit, offset int32,
) ([]Page, int64, error) {
	pages := []Page{}
	var total int64

	err := database.WithScope(ctx, r.pool, viewerScope(viewer, siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		rows, err := q.ListPages(ctx, sqlc.ListPagesParams{
			SiteID: siteID,
			Limit:  limit,
			Offset: offset,
		})
		if err != nil {
			return fmt.Errorf("listing pages: %w", err)
		}
		for _, row := range rows {
			pages = append(pages, pageFromRow(
				row.ID,
				row.SiteID,
				row.Path,
				row.Title,
				row.DraftRevisionID,
				row.PublishedRevisionID,
				row.AuthorID,
				row.AuthorEmail,
				row.CreatedAt,
				row.UpdatedAt,
			))
		}

		total, err = q.CountPages(ctx, siteID)
		if err != nil {
			return fmt.Errorf("counting pages: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, 0, err
	}

	return pages, total, nil
}

// Create inserts the page, its first revision and the draft pointer in one
// transaction.
func (r *Repository) Create(
	ctx context.Context,
	viewer Viewer,
	created Page,
	revision Revision,
) (PageDetail, error) {
	var detail PageDetail

	revision.PageID = created.ID
	revision.SiteID = created.SiteID

	err := database.WithScope(ctx, r.pool, viewerScope(viewer, created.SiteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.CreatePage(ctx, sqlc.CreatePageParams{
			ID:     created.ID,
			SiteID: created.SiteID,
			Path:   created.Path,
		}); err != nil {
			return fmt.Errorf("creating page: %w", err)
		}

		saved, err := insertRevision(ctx, q, revision)
		if err != nil {
			return err
		}

		if _, err := q.SetDraftRevision(ctx, sqlc.SetDraftRevisionParams{
			ID:              created.ID,
			DraftRevisionID: pgUUID(saved.ID),
			SiteID:          created.SiteID,
		}); err != nil {
			return fmt.Errorf("setting draft revision: %w", err)
		}

		pageRow, err := q.GetPage(ctx, sqlc.GetPageParams{
			ID:     created.ID,
			SiteID: created.SiteID,
		})
		if err != nil {
			return fmt.Errorf("getting page: %w", err)
		}

		detail = PageDetail{
			Page: pageFromRow(
				pageRow.ID,
				pageRow.SiteID,
				pageRow.Path,
				pageRow.Title,
				pageRow.DraftRevisionID,
				pageRow.PublishedRevisionID,
				pageRow.AuthorID,
				pageRow.AuthorEmail,
				pageRow.CreatedAt,
				pageRow.UpdatedAt,
			),
			Draft: saved,
		}

		return nil
	})
	if err != nil {
		if isUniqueViolation(err) {
			return PageDetail{}, ErrPathTaken
		}
		return PageDetail{}, err
	}

	return detail, nil
}

// Get returns one page with its current draft.
func (r *Repository) Get(
	ctx context.Context,
	viewer Viewer,
	siteID, pageID uuid.UUID,
) (PageDetail, error) {
	var detail PageDetail

	err := database.WithScope(ctx, r.pool, viewerScope(viewer, siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		row, err := q.GetPage(ctx, sqlc.GetPageParams{ID: pageID, SiteID: siteID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("getting page: %w", err)
		}

		draft, err := q.GetPageRevision(ctx, sqlc.GetPageRevisionParams{
			ID:     uuidFromPg(row.DraftRevisionID),
			PageID: pageID,
			SiteID: siteID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("page %s has no draft revision", pageID)
		}
		if err != nil {
			return fmt.Errorf("getting draft revision: %w", err)
		}

		detail = PageDetail{
			Page: pageFromRow(
				row.ID,
				row.SiteID,
				row.Path,
				row.Title,
				row.DraftRevisionID,
				row.PublishedRevisionID,
				row.AuthorID,
				row.AuthorEmail,
				row.CreatedAt,
				row.UpdatedAt,
			),
			Draft: revisionFromRow(draft),
		}

		return nil
	})
	if err != nil {
		return PageDetail{}, err
	}

	return detail, nil
}

// UpdatePath changes the public path of a page.
func (r *Repository) UpdatePath(
	ctx context.Context,
	viewer Viewer,
	siteID, pageID uuid.UUID,
	path string,
) (Page, error) {
	var updated Page

	err := database.WithScope(ctx, r.pool, viewerScope(viewer, siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.UpdatePagePath(ctx, sqlc.UpdatePagePathParams{
			ID:     pageID,
			Path:   path,
			SiteID: siteID,
		}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("updating page path: %w", err)
		}

		row, err := q.GetPage(ctx, sqlc.GetPageParams{ID: pageID, SiteID: siteID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("getting page: %w", err)
		}

		updated = pageFromRow(
			row.ID,
			row.SiteID,
			row.Path,
			row.Title,
			row.DraftRevisionID,
			row.PublishedRevisionID,
			row.AuthorID,
			row.AuthorEmail,
			row.CreatedAt,
			row.UpdatedAt,
		)

		return nil
	})
	if err != nil {
		if isUniqueViolation(err) {
			return Page{}, ErrPathTaken
		}
		return Page{}, err
	}

	return updated, nil
}

// Delete removes a page; revisions go with it by cascade.
func (r *Repository) Delete(
	ctx context.Context,
	viewer Viewer,
	siteID, pageID uuid.UUID,
) error {
	return database.WithScope(ctx, r.pool, viewerScope(viewer, siteID), func(tx pgx.Tx) error {
		affected, err := sqlc.New(tx).DeletePage(ctx, sqlc.DeletePageParams{
			ID:     pageID,
			SiteID: siteID,
		})
		if err != nil {
			return fmt.Errorf("deleting page: %w", err)
		}
		if affected == 0 {
			return ErrNotFound
		}

		return nil
	})
}

// ListRevisions returns the revisions of a page, newest first.
func (r *Repository) ListRevisions(
	ctx context.Context,
	viewer Viewer,
	siteID, pageID uuid.UUID,
	limit, offset int32,
) ([]Revision, int64, error) {
	revisions := []Revision{}
	var total int64

	err := database.WithScope(ctx, r.pool, viewerScope(viewer, siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.GetPage(ctx, sqlc.GetPageParams{ID: pageID, SiteID: siteID}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("checking page: %w", err)
		}

		rows, err := q.ListPageRevisions(ctx, sqlc.ListPageRevisionsParams{
			SiteID: siteID,
			PageID: pageID,
			Limit:  limit,
			Offset: offset,
		})
		if err != nil {
			return fmt.Errorf("listing revisions: %w", err)
		}
		for _, row := range rows {
			revisions = append(revisions, revisionFromRow(row))
		}

		total, err = q.CountPageRevisions(ctx, sqlc.CountPageRevisionsParams{
			SiteID: siteID,
			PageID: pageID,
		})
		if err != nil {
			return fmt.Errorf("counting revisions: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, 0, err
	}

	return revisions, total, nil
}

// SaveRevision inserts a revision and moves the draft pointer. The page row is
// locked so two saves cannot interleave their pointer updates.
func (r *Repository) SaveRevision(
	ctx context.Context,
	viewer Viewer,
	siteID, pageID uuid.UUID,
	revision Revision,
) (Revision, error) {
	var saved Revision

	revision.PageID = pageID
	revision.SiteID = siteID

	err := database.WithScope(ctx, r.pool, viewerScope(viewer, siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.LockPage(ctx, sqlc.LockPageParams{ID: pageID, SiteID: siteID}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("locking page: %w", err)
		}

		inserted, err := insertRevision(ctx, q, revision)
		if err != nil {
			return err
		}

		if _, err := q.SetDraftRevision(ctx, sqlc.SetDraftRevisionParams{
			ID:              pageID,
			DraftRevisionID: pgUUID(inserted.ID),
			SiteID:          siteID,
		}); err != nil {
			return fmt.Errorf("setting draft revision: %w", err)
		}

		saved = inserted
		return nil
	})
	if err != nil {
		return Revision{}, err
	}

	return saved, nil
}

// Revision returns one revision of a page. uuid.Nil selects the current draft.
func (r *Repository) Revision(
	ctx context.Context,
	viewer Viewer,
	siteID, pageID, revisionID uuid.UUID,
) (Revision, error) {
	var revision Revision

	err := database.WithScope(ctx, r.pool, viewerScope(viewer, siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		target := revisionID
		if target == uuid.Nil {
			page, err := q.GetPage(ctx, sqlc.GetPageParams{ID: pageID, SiteID: siteID})
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			if err != nil {
				return fmt.Errorf("getting page: %w", err)
			}

			target = uuidFromPg(page.DraftRevisionID)
			if target == uuid.Nil {
				return ErrNotFound
			}
		}

		row, err := q.GetPageRevision(ctx, sqlc.GetPageRevisionParams{
			ID:     target,
			PageID: pageID,
			SiteID: siteID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("getting revision: %w", err)
		}

		revision = revisionFromRow(row)
		return nil
	})
	if err != nil {
		return Revision{}, err
	}

	return revision, nil
}

// Publish moves the published pointer. uuid.Nil publishes the current draft;
// any other id must belong to the page.
func (r *Repository) Publish(
	ctx context.Context,
	viewer Viewer,
	siteID, pageID, revisionID uuid.UUID,
) (Page, error) {
	var published Page

	err := database.WithScope(ctx, r.pool, viewerScope(viewer, siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		locked, err := q.LockPage(ctx, sqlc.LockPageParams{ID: pageID, SiteID: siteID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("locking page: %w", err)
		}

		target := revisionID
		if target == uuid.Nil {
			target = uuidFromPg(locked.DraftRevisionID)
		}
		if target == uuid.Nil {
			return ErrNothingToPublish
		}

		if _, err := q.GetPageRevision(ctx, sqlc.GetPageRevisionParams{
			ID:     target,
			PageID: pageID,
			SiteID: siteID,
		}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrRevisionNotFound
			}
			return fmt.Errorf("checking revision: %w", err)
		}

		if _, err := q.SetPublishedRevision(ctx, sqlc.SetPublishedRevisionParams{
			ID:                  pageID,
			PublishedRevisionID: pgUUID(target),
			SiteID:              siteID,
		}); err != nil {
			return fmt.Errorf("setting published revision: %w", err)
		}

		row, err := q.GetPage(ctx, sqlc.GetPageParams{ID: pageID, SiteID: siteID})
		if err != nil {
			return fmt.Errorf("getting page: %w", err)
		}

		published = pageFromRow(
			row.ID,
			row.SiteID,
			row.Path,
			row.Title,
			row.DraftRevisionID,
			row.PublishedRevisionID,
			row.AuthorID,
			row.AuthorEmail,
			row.CreatedAt,
			row.UpdatedAt,
		)

		return nil
	})
	if err != nil {
		return Page{}, err
	}

	return published, nil
}

// Unpublish clears the published pointer. The draft and the revision history
// stay; publishing again restores the page.
func (r *Repository) Unpublish(
	ctx context.Context,
	viewer Viewer,
	siteID, pageID uuid.UUID,
) (Page, error) {
	var hidden Page

	err := database.WithScope(ctx, r.pool, viewerScope(viewer, siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.LockPage(ctx, sqlc.LockPageParams{ID: pageID, SiteID: siteID}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("locking page: %w", err)
		}

		if _, err := q.SetPublishedRevision(ctx, sqlc.SetPublishedRevisionParams{
			ID:                  pageID,
			PublishedRevisionID: pgtype.UUID{},
			SiteID:              siteID,
		}); err != nil {
			return fmt.Errorf("clearing published revision: %w", err)
		}

		row, err := q.GetPage(ctx, sqlc.GetPageParams{ID: pageID, SiteID: siteID})
		if err != nil {
			return fmt.Errorf("getting page: %w", err)
		}

		hidden = pageFromRow(
			row.ID,
			row.SiteID,
			row.Path,
			row.Title,
			row.DraftRevisionID,
			row.PublishedRevisionID,
			row.AuthorID,
			row.AuthorEmail,
			row.CreatedAt,
			row.UpdatedAt,
		)

		return nil
	})
	if err != nil {
		return Page{}, err
	}

	return hidden, nil
}

// PublishedByPath returns the revision the public pointer selects. It runs with
// only the site scope: the caller resolved the host to the site first.
func (r *Repository) PublishedByPath(
	ctx context.Context,
	siteID uuid.UUID,
	path string,
) (PublishedPage, error) {
	var published PublishedPage

	err := database.WithScope(ctx, r.pool, database.Scope{SiteID: siteID}, func(tx pgx.Tx) error {
		row, err := sqlc.New(tx).GetPublishedPage(ctx, sqlc.GetPublishedPageParams{
			SiteID: siteID,
			Path:   path,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("getting published page: %w", err)
		}

		published = PublishedPage{
			PageID: row.PageID,
			SiteID: row.SiteID,
			Path:   row.Path,
			Revision: Revision{
				ID:     row.RevisionID,
				SiteID: row.SiteID,
				PageID: row.PageID,
				Title:  row.Title,
				SEO:    decodeSEO(row.Seo),
				Blocks: decodeBlocks(row.Blocks),
			},
		}

		return nil
	})
	if err != nil {
		return PublishedPage{}, err
	}

	return published, nil
}

func insertRevision(ctx context.Context, q *sqlc.Queries, revision Revision) (Revision, error) {
	seo, err := encodeSEO(revision.SEO)
	if err != nil {
		return Revision{}, err
	}

	blocks, err := encodeBlocks(revision.Blocks)
	if err != nil {
		return Revision{}, err
	}

	row, err := q.CreatePageRevision(ctx, sqlc.CreatePageRevisionParams{
		ID:        revision.ID,
		SiteID:    revision.SiteID,
		PageID:    revision.PageID,
		Title:     revision.Title,
		Seo:       seo,
		Blocks:    blocks,
		AuthorID:  pgUUID(revision.AuthorID),
		ActorKind: revision.ActorKind,
		Message:   revision.Message,
	})
	if err != nil {
		return Revision{}, fmt.Errorf("creating revision: %w", err)
	}

	return revisionFromRow(row), nil
}

func pageFromRow(
	id, siteID uuid.UUID,
	path, title string,
	draft, published, authorID pgtype.UUID,
	authorEmail string,
	createdAt, updatedAt time.Time,
) Page {
	return Page{
		ID:                  id,
		SiteID:              siteID,
		Path:                path,
		Title:               title,
		DraftRevisionID:     uuidFromPg(draft),
		PublishedRevisionID: uuidFromPg(published),
		AuthorID:            uuidFromPg(authorID),
		AuthorEmail:         authorEmail,
		CreatedAt:           createdAt,
		UpdatedAt:           updatedAt,
	}
}

func revisionFromRow(row sqlc.PageRevision) Revision {
	return Revision{
		ID:        row.ID,
		SiteID:    row.SiteID,
		PageID:    row.PageID,
		Title:     row.Title,
		SEO:       decodeSEO(row.Seo),
		Blocks:    decodeBlocks(row.Blocks),
		AuthorID:  uuidFromPg(row.AuthorID),
		ActorKind: row.ActorKind,
		Message:   row.Message,
		CreatedAt: row.CreatedAt,
	}
}

func encodeSEO(seo SEO) ([]byte, error) {
	raw, err := json.Marshal(seo)
	if err != nil {
		return nil, fmt.Errorf("encoding seo: %w", err)
	}

	return raw, nil
}

func decodeSEO(raw []byte) SEO {
	var seo SEO
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &seo)
	}

	return seo
}

func encodeBlocks(blocks []Block) ([]byte, error) {
	if blocks == nil {
		blocks = []Block{}
	}

	raw, err := json.Marshal(blocks)
	if err != nil {
		return nil, fmt.Errorf("encoding blocks: %w", err)
	}

	return raw, nil
}

func decodeBlocks(raw []byte) []Block {
	blocks := []Block{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &blocks)
	}

	return blocks
}

func viewerScope(viewer Viewer, siteID uuid.UUID) database.Scope {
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

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
