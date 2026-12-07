package page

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
			pages = append(pages, pageFromListRow(row))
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

// Create inserts a draft page and its first version.
func (r *Repository) Create(
	ctx context.Context,
	viewer Viewer,
	page Page,
	version Version,
) (PageDetail, error) {
	var detail PageDetail

	err := database.WithScope(ctx, r.pool, viewerScope(viewer, page.SiteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.CreatePage(ctx, sqlc.CreatePageParams{
			ID:         page.ID,
			SiteID:     page.SiteID,
			Path:       page.Path,
			TemplateID: pgUUID(page.TemplateID),
			CreatedBy:  pgUUID(page.CreatedBy),
		}); err != nil {
			return fmt.Errorf("creating page: %w", err)
		}

		if _, err := insertVersion(ctx, q, version); err != nil {
			return err
		}

		row, err := q.GetPage(ctx, sqlc.GetPageParams{ID: page.ID, SiteID: page.SiteID})
		if err != nil {
			return fmt.Errorf("getting page: %w", err)
		}

		detail = PageDetail{Page: pageFromGetRow(row)}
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

// Get returns a page with the version it rolls out.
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

		var published *Version
		if row.PublishedVersionID.Valid {
			version, err := q.GetVersion(ctx, sqlc.GetVersionParams{
				ID:     uuidFromPg(row.PublishedVersionID),
				PageID: pageID,
				SiteID: siteID,
			})
			if err != nil {
				return fmt.Errorf("getting published version: %w", err)
			}
			value := versionFromGetRow(version)
			published = &value
		}

		detail = PageDetail{Page: pageFromGetRow(row), PublishedVersion: published}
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

		updated = pageFromGetRow(row)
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

// Delete removes a page; its versions go with it by cascade.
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

// ListVersions returns the versions of a page, most recently updated first.
func (r *Repository) ListVersions(
	ctx context.Context,
	viewer Viewer,
	siteID, pageID uuid.UUID,
	limit, offset int32,
) ([]Version, int64, error) {
	versions := []Version{}
	var total int64

	err := database.WithScope(ctx, r.pool, viewerScope(viewer, siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.GetPage(ctx, sqlc.GetPageParams{ID: pageID, SiteID: siteID}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("checking page: %w", err)
		}

		rows, err := q.ListVersions(ctx, sqlc.ListVersionsParams{
			PageID: pageID,
			SiteID: siteID,
			Limit:  limit,
			Offset: offset,
		})
		if err != nil {
			return fmt.Errorf("listing versions: %w", err)
		}
		for _, row := range rows {
			versions = append(versions, versionFromListRow(row))
		}

		total, err = q.CountVersions(ctx, sqlc.CountVersionsParams{
			PageID: pageID,
			SiteID: siteID,
		})
		if err != nil {
			return fmt.Errorf("counting versions: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, 0, err
	}

	return versions, total, nil
}

// CreateVersion inserts a mutable version.
func (r *Repository) CreateVersion(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
	version Version,
) (Version, error) {
	var created Version

	err := database.WithScope(ctx, r.pool, viewerScope(actor.Viewer(), siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.LockPage(ctx, sqlc.LockPageParams{ID: pageID, SiteID: siteID}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("locking page: %w", err)
		}

		if version.ID == uuid.Nil {
			version.ID = uuid.New()
		}

		row, err := insertVersion(ctx, q, version)
		if err != nil {
			return err
		}

		created = row
		return nil
	})
	if err != nil {
		return Version{}, err
	}

	return created, nil
}

// GetVersion returns one version of a page.
func (r *Repository) GetVersion(
	ctx context.Context,
	viewer Viewer,
	siteID, pageID, versionID uuid.UUID,
) (Version, error) {
	var version Version

	err := database.WithScope(ctx, r.pool, viewerScope(viewer, siteID), func(tx pgx.Tx) error {
		row, err := sqlc.New(tx).GetVersion(ctx, sqlc.GetVersionParams{
			ID:     versionID,
			PageID: pageID,
			SiteID: siteID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("getting version: %w", err)
		}

		version = versionFromGetRow(row)
		return nil
	})
	if err != nil {
		return Version{}, err
	}

	return version, nil
}

// SaveVersion writes a version in place. The revision guards against a stale
// client overwriting a newer save.
func (r *Repository) SaveVersion(
	ctx context.Context,
	actor Actor,
	siteID, pageID, versionID uuid.UUID,
	version Version,
	expectedRevision int64,
) (Version, error) {
	var saved Version

	err := database.WithScope(ctx, r.pool, viewerScope(actor.Viewer(), siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		current, err := q.GetVersion(ctx, sqlc.GetVersionParams{
			ID:     versionID,
			PageID: pageID,
			SiteID: siteID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("getting version: %w", err)
		}
		if current.Revision != expectedRevision {
			return ErrVersionConflict
		}

		seo, err := encodeSEO(version.SEO)
		if err != nil {
			return err
		}
		blocks, err := encodeBlocks(version.Blocks)
		if err != nil {
			return err
		}

		if _, err := q.UpdateVersion(ctx, sqlc.UpdateVersionParams{
			ID:       versionID,
			PageID:   pageID,
			SiteID:   siteID,
			Title:    version.Title,
			Seo:      seo,
			Blocks:   blocks,
			Name:     version.Name,
			Revision: expectedRevision,
		}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrVersionConflict
			}
			return fmt.Errorf("updating version: %w", err)
		}

		row, err := q.GetVersion(ctx, sqlc.GetVersionParams{
			ID:     versionID,
			PageID: pageID,
			SiteID: siteID,
		})
		if err != nil {
			return fmt.Errorf("getting saved version: %w", err)
		}

		saved = versionFromGetRow(row)
		return nil
	})
	if err != nil {
		return Version{}, err
	}

	return saved, nil
}

// DeleteVersion removes a version unless the page selects it.
func (r *Repository) DeleteVersion(
	ctx context.Context,
	actor Actor,
	siteID, pageID, versionID uuid.UUID,
) error {
	return database.WithScope(ctx, r.pool, viewerScope(actor.Viewer(), siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		page, err := q.LockPage(ctx, sqlc.LockPageParams{ID: pageID, SiteID: siteID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("locking page: %w", err)
		}

		if uuidFromPg(page.PublishedVersionID) == versionID {
			return ErrVersionInUse
		}

		affected, err := q.DeleteVersion(ctx, sqlc.DeleteVersionParams{
			ID:     versionID,
			PageID: pageID,
			SiteID: siteID,
		})
		if err != nil {
			return fmt.Errorf("deleting version: %w", err)
		}
		if affected == 0 {
			return ErrNotFound
		}

		return nil
	})
}

// Publish points the page at a version and marks it published.
func (r *Repository) Publish(
	ctx context.Context,
	actor Actor,
	siteID, pageID, versionID uuid.UUID,
) (Page, error) {
	var published Page

	err := database.WithScope(ctx, r.pool, viewerScope(actor.Viewer(), siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.LockPage(ctx, sqlc.LockPageParams{ID: pageID, SiteID: siteID}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("locking page: %w", err)
		}

		if _, err := q.GetVersion(ctx, sqlc.GetVersionParams{
			ID:     versionID,
			PageID: pageID,
			SiteID: siteID,
		}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("getting version: %w", err)
		}

		if _, err := q.SetPublishedVersion(ctx, sqlc.SetPublishedVersionParams{
			ID:                 pageID,
			PublishedVersionID: pgUUID(versionID),
			SiteID:             siteID,
		}); err != nil {
			return fmt.Errorf("setting published version: %w", err)
		}

		row, err := q.GetPage(ctx, sqlc.GetPageParams{ID: pageID, SiteID: siteID})
		if err != nil {
			return fmt.Errorf("getting page: %w", err)
		}

		published = pageFromGetRow(row)
		return nil
	})
	if err != nil {
		return Page{}, err
	}

	return published, nil
}

// Hide sets the page status to hidden and keeps the selected version.
func (r *Repository) Hide(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
) (Page, error) {
	var hidden Page

	err := database.WithScope(ctx, r.pool, viewerScope(actor.Viewer(), siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		page, err := q.LockPage(ctx, sqlc.LockPageParams{ID: pageID, SiteID: siteID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("locking page: %w", err)
		}

		// A page that has never been published has nothing to hide.
		if page.Status != string(StatusDraft) {
			if _, err := q.HidePage(ctx, sqlc.HidePageParams{ID: pageID, SiteID: siteID}); err != nil {
				return fmt.Errorf("hiding page: %w", err)
			}
		}

		row, err := q.GetPage(ctx, sqlc.GetPageParams{ID: pageID, SiteID: siteID})
		if err != nil {
			return fmt.Errorf("getting page: %w", err)
		}

		hidden = pageFromGetRow(row)
		return nil
	})
	if err != nil {
		return Page{}, err
	}

	return hidden, nil
}

// PreviewContent returns the content behind a signed preview token.
func (r *Repository) PreviewContent(
	ctx context.Context,
	siteID, pageID, versionID uuid.UUID,
) (Content, error) {
	var content Content

	err := database.WithScope(ctx, r.pool, database.Scope{SiteID: siteID}, func(tx pgx.Tx) error {
		row, err := sqlc.New(tx).GetVersion(ctx, sqlc.GetVersionParams{
			ID:     versionID,
			PageID: pageID,
			SiteID: siteID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("getting version: %w", err)
		}

		content = Content{
			Title:  row.Title,
			SEO:    decodeSEO(row.Seo),
			Layout: row.Layout,
			Blocks: decodeBlocks(row.Blocks),
		}
		return nil
	})
	if err != nil {
		return Content{}, err
	}

	return content, nil
}

// PublishedByPath returns the version the public pointer selects.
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
			Version: Version{
				ID:                row.VersionID,
				SiteID:            row.SiteID,
				PageID:            row.PageID,
				Title:             row.Title,
				SEO:               decodeSEO(row.Seo),
				Layout:            row.Layout,
				TemplateVersionID: uuidFromPg(row.TemplateVersionID),
				Blocks:            decodeBlocks(row.Blocks),
			},
		}

		return nil
	})
	if err != nil {
		return PublishedPage{}, err
	}

	return published, nil
}

func insertVersion(ctx context.Context, q *sqlc.Queries, version Version) (Version, error) {
	seo, err := encodeSEO(version.SEO)
	if err != nil {
		return Version{}, err
	}
	blocks, err := encodeBlocks(version.Blocks)
	if err != nil {
		return Version{}, err
	}
	orphanBlocks, err := encodeBlocks(version.OrphanBlocks)
	if err != nil {
		return Version{}, err
	}

	layout := version.Layout
	if layout == "" {
		layout = "base"
	}

	if _, err := q.InsertVersion(ctx, sqlc.InsertVersionParams{
		ID:                  version.ID,
		SiteID:              version.SiteID,
		PageID:              version.PageID,
		Title:               version.Title,
		Seo:                 seo,
		Blocks:              blocks,
		OrphanBlocks:        orphanBlocks,
		Layout:              layout,
		TemplateVersionID:   pgUUID(version.TemplateVersionID),
		AuthorID:            pgUUID(version.AuthorID),
		ActorKind:           version.ActorKind,
		Name:                version.Name,
		ForkedFromVersionID: pgUUID(version.ForkedFromVersionID),
	}); err != nil {
		return Version{}, fmt.Errorf("inserting version: %w", err)
	}

	row, err := q.GetVersion(ctx, sqlc.GetVersionParams{
		ID:     version.ID,
		PageID: version.PageID,
		SiteID: version.SiteID,
	})
	if err != nil {
		return Version{}, fmt.Errorf("getting inserted version: %w", err)
	}

	return versionFromGetRow(row), nil
}

func pageFromGetRow(row sqlc.GetPageRow) Page {
	return Page{
		ID:                       row.ID,
		SiteID:                   row.SiteID,
		Path:                     row.Path,
		Title:                    row.Title,
		Status:                   PageStatus(row.Status),
		TemplateID:               uuidFromPg(row.TemplateID),
		TemplateName:             row.TemplateName,
		TemplateCurrentVersionID: uuidFromPg(row.TemplateCurrentVersionID),
		CreatedBy:                uuidFromPg(row.CreatedBy),
		AuthorEmail:              row.AuthorEmail,
		PublishedVersionID:       uuidFromPg(row.PublishedVersionID),
		CreatedAt:                row.CreatedAt,
		UpdatedAt:                row.UpdatedAt,
	}
}

func pageFromListRow(row sqlc.ListPagesRow) Page {
	return Page{
		ID:                       row.ID,
		SiteID:                   row.SiteID,
		Path:                     row.Path,
		Title:                    row.Title,
		Status:                   PageStatus(row.Status),
		TemplateID:               uuidFromPg(row.TemplateID),
		TemplateName:             row.TemplateName,
		TemplateCurrentVersionID: uuidFromPg(row.TemplateCurrentVersionID),
		CreatedBy:                uuidFromPg(row.CreatedBy),
		AuthorEmail:              row.AuthorEmail,
		PublishedVersionID:       uuidFromPg(row.PublishedVersionID),
		CreatedAt:                row.CreatedAt,
		UpdatedAt:                row.UpdatedAt,
	}
}

func versionFromGetRow(row sqlc.GetVersionRow) Version {
	return Version{
		ID:                  row.ID,
		SiteID:              row.SiteID,
		PageID:              row.PageID,
		Title:               row.Title,
		SEO:                 decodeSEO(row.Seo),
		Blocks:              decodeBlocks(row.Blocks),
		OrphanBlocks:        decodeBlocks(row.OrphanBlocks),
		Layout:              row.Layout,
		TemplateVersionID:   uuidFromPg(row.TemplateVersionID),
		AuthorID:            uuidFromPg(row.AuthorID),
		AuthorEmail:         row.AuthorEmail,
		ActorKind:           row.ActorKind,
		Name:                row.Name,
		ForkedFromVersionID: uuidFromPg(row.ForkedFromVersionID),
		Revision:            row.Revision,
		CreatedAt:           row.CreatedAt,
		UpdatedAt:           row.UpdatedAt,
	}
}

func versionFromListRow(row sqlc.ListVersionsRow) Version {
	return Version{
		ID:                  row.ID,
		SiteID:              row.SiteID,
		PageID:              row.PageID,
		Title:               row.Title,
		SEO:                 decodeSEO(row.Seo),
		Blocks:              decodeBlocks(row.Blocks),
		OrphanBlocks:        decodeBlocks(row.OrphanBlocks),
		Layout:              row.Layout,
		TemplateVersionID:   uuidFromPg(row.TemplateVersionID),
		AuthorID:            uuidFromPg(row.AuthorID),
		AuthorEmail:         row.AuthorEmail,
		ActorKind:           row.ActorKind,
		Name:                row.Name,
		ForkedFromVersionID: uuidFromPg(row.ForkedFromVersionID),
		Revision:            row.Revision,
		CreatedAt:           row.CreatedAt,
		UpdatedAt:           row.UpdatedAt,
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
