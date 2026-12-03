package page

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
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
			SiteID:   siteID,
			AuthorID: viewer.UserID,
			Limit:    limit,
			Offset:   offset,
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

// Create inserts the page and the creator's first draft.
func (r *Repository) Create(
	ctx context.Context,
	viewer Viewer,
	page Page,
	draft Draft,
) (PageDetail, error) {
	var detail PageDetail

	err := database.WithScope(ctx, r.pool, viewerScope(viewer, page.SiteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.CreatePage(ctx, sqlc.CreatePageParams{
			ID:        page.ID,
			SiteID:    page.SiteID,
			Path:      page.Path,
			CreatedBy: pgUUID(page.CreatedBy),
		}); err != nil {
			return fmt.Errorf("creating page: %w", err)
		}

		saved, err := insertDraft(ctx, q, draft)
		if err != nil {
			return err
		}

		row, err := q.GetPage(ctx, sqlc.GetPageParams{ID: page.ID, SiteID: page.SiteID})
		if err != nil {
			return fmt.Errorf("getting page: %w", err)
		}

		detail = PageDetail{
			Page:  pageFromGetRow(row, saved.Title),
			Draft: &saved,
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

// Get returns a page with the viewer's draft and the published version.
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

		draft, err := getDraft(ctx, q, pageID, viewer.UserID, siteID)
		if err != nil {
			return err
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
			value := versionFromRow(version)
			published = &value
		}

		detail = PageDetail{
			Page:             pageFromGetRow(row, pageTitle(row.Path, draft, published)),
			Draft:            draft,
			PublishedVersion: published,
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

		title, err := q.GetPageTitle(ctx, sqlc.GetPageTitleParams{
			ID:       pageID,
			AuthorID: viewer.UserID,
			SiteID:   siteID,
		})
		if err != nil {
			return fmt.Errorf("getting page title: %w", err)
		}

		updated = pageFromGetRow(row, title)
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

// Delete removes a page; drafts and versions go with it by cascade.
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

// SaveDraft creates or overwrites the actor's personal draft.
func (r *Repository) SaveDraft(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
	draft Draft,
	expectedVersion int64,
) (Draft, error) {
	var saved Draft

	err := database.WithScope(ctx, r.pool, viewerScope(actor.Viewer(), siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.LockPage(ctx, sqlc.LockPageParams{ID: pageID, SiteID: siteID}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("locking page: %w", err)
		}

		row, err := writeDraft(ctx, q, draft, expectedVersion, draft.BaseVersionID)
		if err != nil {
			return err
		}

		saved = row
		return nil
	})
	if err != nil {
		return Draft{}, err
	}

	return saved, nil
}

// DeleteDraft discards the actor's personal draft.
func (r *Repository) DeleteDraft(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
) error {
	return database.WithScope(ctx, r.pool, viewerScope(actor.Viewer(), siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.LockPage(ctx, sqlc.LockPageParams{ID: pageID, SiteID: siteID}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("locking page: %w", err)
		}

		if _, err := q.DeleteDraft(ctx, sqlc.DeleteDraftParams{
			PageID:   pageID,
			AuthorID: actor.UserID,
			SiteID:   siteID,
		}); err != nil {
			return fmt.Errorf("deleting draft: %w", err)
		}

		return nil
	})
}

// GetDraft returns the viewer's personal draft.
func (r *Repository) GetDraft(
	ctx context.Context,
	viewer Viewer,
	siteID, pageID uuid.UUID,
) (Draft, error) {
	var draft Draft

	err := database.WithScope(ctx, r.pool, viewerScope(viewer, siteID), func(tx pgx.Tx) error {
		found, err := getDraft(ctx, sqlc.New(tx), pageID, viewer.UserID, siteID)
		if err != nil {
			return err
		}
		if found == nil {
			return ErrNotFound
		}

		draft = *found
		return nil
	})
	if err != nil {
		return Draft{}, err
	}

	return draft, nil
}

// DraftFromVersion replaces the actor's draft with a version.
func (r *Repository) DraftFromVersion(
	ctx context.Context,
	actor Actor,
	siteID, pageID, versionID uuid.UUID,
	expectedVersion int64,
) (Draft, error) {
	var saved Draft

	err := database.WithScope(ctx, r.pool, viewerScope(actor.Viewer(), siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.LockPage(ctx, sqlc.LockPageParams{ID: pageID, SiteID: siteID}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("locking page: %w", err)
		}

		version, err := q.GetVersion(ctx, sqlc.GetVersionParams{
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

		row, err := writeDraft(ctx, q, Draft{
			SiteID:   siteID,
			PageID:   pageID,
			AuthorID: actor.UserID,
			Title:    version.Title,
			SEO:      decodeSEO(version.Seo),
			Blocks:   decodeBlocks(version.Blocks),
		}, expectedVersion, versionID)
		if err != nil {
			return err
		}

		saved = row
		return nil
	})
	if err != nil {
		return Draft{}, err
	}

	return saved, nil
}

// ResolveConflict snapshots the server draft and the local content, then
// replaces the draft with the local content.
func (r *Repository) ResolveConflict(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
	content Draft,
	message string,
) (Draft, Version, Version, error) {
	var (
		draft         Draft
		serverVersion Version
		myVersion     Version
	)

	err := database.WithScope(ctx, r.pool, viewerScope(actor.Viewer(), siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.LockPage(ctx, sqlc.LockPageParams{ID: pageID, SiteID: siteID}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("locking page: %w", err)
		}

		current, err := getDraft(ctx, q, pageID, actor.UserID, siteID)
		if err != nil {
			return err
		}
		if current == nil {
			return ErrDraftConflict
		}

		server, err := insertVersion(ctx, q, Version{
			ID:        uuid.New(),
			SiteID:    siteID,
			PageID:    pageID,
			Title:     current.Title,
			SEO:       current.SEO,
			Blocks:    current.Blocks,
			AuthorID:  current.AuthorID,
			ActorKind: actor.Kind,
			Message:   "Draft before conflict",
		})
		if err != nil {
			return err
		}

		if message == "" {
			message = "Saved from conflict"
		}
		mine, err := insertVersion(ctx, q, Version{
			ID:        uuid.New(),
			SiteID:    siteID,
			PageID:    pageID,
			Title:     content.Title,
			SEO:       content.SEO,
			Blocks:    content.Blocks,
			AuthorID:  actor.UserID,
			ActorKind: actor.Kind,
			Message:   message,
		})
		if err != nil {
			return err
		}

		updated, err := writeDraft(ctx, q, Draft{
			SiteID:   siteID,
			PageID:   pageID,
			AuthorID: actor.UserID,
			Title:    content.Title,
			SEO:      content.SEO,
			Blocks:   content.Blocks,
		}, current.Version, mine.ID)
		if err != nil {
			return err
		}

		draft, serverVersion, myVersion = updated, server, mine
		return nil
	})
	if err != nil {
		return Draft{}, Version{}, Version{}, err
	}

	return draft, serverVersion, myVersion, nil
}

// ListVersions returns the versions of a page, newest first.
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
			versions = append(versions, versionFromRow(row))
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

// CreateVersion inserts an immutable version.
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

		version = versionFromRow(row)
		return nil
	})
	if err != nil {
		return Version{}, err
	}

	return version, nil
}

// DeleteVersion removes a version, protecting the current published one and
// requiring confirmation for a previously published one.
func (r *Repository) DeleteVersion(
	ctx context.Context,
	actor Actor,
	siteID, pageID, versionID uuid.UUID,
	confirm bool,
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

		version, err := q.GetVersion(ctx, sqlc.GetVersionParams{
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

		if uuidFromPg(page.PublishedVersionID) == versionID {
			return ErrVersionPublished
		}
		if version.PublishedAt.Valid && !confirm {
			return ErrConfirmationRequired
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

// PublishDraft snapshots the actor's draft and points the page at it. A draft
// identical to the current published version reuses that version.
func (r *Repository) PublishDraft(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
) (Page, error) {
	var published Page

	err := database.WithScope(ctx, r.pool, viewerScope(actor.Viewer(), siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		page, err := q.LockPage(ctx, sqlc.LockPageParams{ID: pageID, SiteID: siteID})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("locking page: %w", err)
		}

		draft, err := getDraft(ctx, q, pageID, actor.UserID, siteID)
		if err != nil {
			return err
		}
		if draft == nil {
			return ErrNotFound
		}

		if page.PublishedVersionID.Valid {
			current, err := q.GetVersion(ctx, sqlc.GetVersionParams{
				ID:     uuidFromPg(page.PublishedVersionID),
				PageID: pageID,
				SiteID: siteID,
			})
			if err == nil {
				currentVersion := versionFromRow(current)
				if sameContent(draft.Content(), currentVersion.Content()) {
					published, err = pageForActor(ctx, q, actor, pageID, siteID, currentVersion.Title)
					return err
				}
			}
		}

		version, err := insertVersion(ctx, q, Version{
			ID:          uuid.New(),
			SiteID:      siteID,
			PageID:      pageID,
			Title:       draft.Title,
			SEO:         draft.SEO,
			Blocks:      draft.Blocks,
			AuthorID:    draft.AuthorID,
			ActorKind:   actor.Kind,
			Message:     "Published",
			PublishedAt: timePtr(time.Now().UTC()),
		})
		if err != nil {
			return err
		}

		if _, err := q.SetPublishedVersion(ctx, sqlc.SetPublishedVersionParams{
			ID:                 pageID,
			PublishedVersionID: pgUUID(version.ID),
			SiteID:             siteID,
		}); err != nil {
			return fmt.Errorf("setting published version: %w", err)
		}

		published, err = pageForActor(ctx, q, actor, pageID, siteID, draft.Title)
		return err
	})
	if err != nil {
		return Page{}, err
	}

	return published, nil
}

// PublishVersion makes an existing version the published anchor.
func (r *Repository) PublishVersion(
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

		version, err := q.MarkVersionPublished(ctx, sqlc.MarkVersionPublishedParams{
			ID:     versionID,
			PageID: pageID,
			SiteID: siteID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("marking version published: %w", err)
		}

		if _, err := q.SetPublishedVersion(ctx, sqlc.SetPublishedVersionParams{
			ID:                 pageID,
			PublishedVersionID: pgUUID(versionID),
			SiteID:             siteID,
		}); err != nil {
			return fmt.Errorf("setting published version: %w", err)
		}

		published, err = pageForActor(ctx, q, actor, pageID, siteID, version.Title)
		return err
	})
	if err != nil {
		return Page{}, err
	}

	return published, nil
}

// Unpublish clears the published pointer.
func (r *Repository) Unpublish(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
) (Page, error) {
	var hidden Page

	err := database.WithScope(ctx, r.pool, viewerScope(actor.Viewer(), siteID), func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		if _, err := q.LockPage(ctx, sqlc.LockPageParams{ID: pageID, SiteID: siteID}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("locking page: %w", err)
		}

		if _, err := q.ClearPublishedVersion(ctx, sqlc.ClearPublishedVersionParams{
			ID:     pageID,
			SiteID: siteID,
		}); err != nil {
			return fmt.Errorf("clearing published version: %w", err)
		}

		title, err := q.GetPageTitle(ctx, sqlc.GetPageTitleParams{
			ID:       pageID,
			AuthorID: actor.UserID,
			SiteID:   siteID,
		})
		if err != nil {
			return fmt.Errorf("getting page title: %w", err)
		}

		hidden, err = pageForActor(ctx, q, actor, pageID, siteID, title)
		return err
	})
	if err != nil {
		return Page{}, err
	}

	return hidden, nil
}

// PreviewContent returns the content behind a draft or version preview token.
func (r *Repository) PreviewContent(
	ctx context.Context,
	siteID, pageID, draftID, versionID uuid.UUID,
) (Content, error) {
	var content Content

	err := database.WithScope(ctx, r.pool, database.Scope{SiteID: siteID}, func(tx pgx.Tx) error {
		q := sqlc.New(tx)

		switch {
		case versionID != uuid.Nil:
			row, err := q.GetVersion(ctx, sqlc.GetVersionParams{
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
				Blocks: decodeBlocks(row.Blocks),
			}
		case draftID != uuid.Nil:
			row, err := q.GetDraftByID(ctx, sqlc.GetDraftByIDParams{
				ID:     draftID,
				PageID: pageID,
				SiteID: siteID,
			})
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			if err != nil {
				return fmt.Errorf("getting draft: %w", err)
			}
			content = Content{
				Title:  row.Title,
				SEO:    decodeSEO(row.Seo),
				Blocks: decodeBlocks(row.Blocks),
			}
		default:
			return ErrNotFound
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
				ID:     row.VersionID,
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

func writeDraft(
	ctx context.Context,
	q *sqlc.Queries,
	draft Draft,
	expectedVersion int64,
	baseVersionID uuid.UUID,
) (Draft, error) {
	seo, err := encodeSEO(draft.SEO)
	if err != nil {
		return Draft{}, err
	}
	blocks, err := encodeBlocks(draft.Blocks)
	if err != nil {
		return Draft{}, err
	}

	if expectedVersion == 0 {
		row, err := q.InsertDraft(ctx, sqlc.InsertDraftParams{
			ID:            uuid.New(),
			SiteID:        draft.SiteID,
			PageID:        draft.PageID,
			AuthorID:      draft.AuthorID,
			BaseVersionID: pgUUID(baseVersionID),
			Title:         draft.Title,
			Seo:           seo,
			Blocks:        blocks,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return Draft{}, ErrDraftConflict
		}
		if err != nil {
			return Draft{}, fmt.Errorf("inserting draft: %w", err)
		}
		return draftFromRow(row), nil
	}

	row, err := q.UpdateDraft(ctx, sqlc.UpdateDraftParams{
		PageID:       draft.PageID,
		AuthorID:     draft.AuthorID,
		SiteID:       draft.SiteID,
		Title:        draft.Title,
		Seo:          seo,
		Blocks:       blocks,
		DraftVersion: expectedVersion,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Draft{}, ErrDraftConflict
	}
	if err != nil {
		return Draft{}, fmt.Errorf("updating draft: %w", err)
	}

	return draftFromRow(row), nil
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

	row, err := q.InsertVersion(ctx, sqlc.InsertVersionParams{
		ID:          version.ID,
		SiteID:      version.SiteID,
		PageID:      version.PageID,
		Title:       version.Title,
		Seo:         seo,
		Blocks:      blocks,
		AuthorID:    pgUUID(version.AuthorID),
		ActorKind:   version.ActorKind,
		Message:     version.Message,
		PublishedAt: timeParam(version.PublishedAt),
	})
	if err != nil {
		return Version{}, fmt.Errorf("inserting version: %w", err)
	}

	return versionFromRow(row), nil
}

func insertDraft(ctx context.Context, q *sqlc.Queries, draft Draft) (Draft, error) {
	return writeDraft(ctx, q, draft, 0, draft.BaseVersionID)
}

func getDraft(
	ctx context.Context,
	q *sqlc.Queries,
	pageID, authorID, siteID uuid.UUID,
) (*Draft, error) {
	row, err := q.GetDraft(ctx, sqlc.GetDraftParams{
		PageID:   pageID,
		AuthorID: authorID,
		SiteID:   siteID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("getting draft: %w", err)
	}

	value := draftFromRow(row)
	return &value, nil
}

func pageForActor(
	ctx context.Context,
	q *sqlc.Queries,
	actor Actor,
	pageID, siteID uuid.UUID,
	title string,
) (Page, error) {
	row, err := q.GetPage(ctx, sqlc.GetPageParams{ID: pageID, SiteID: siteID})
	if err != nil {
		return Page{}, fmt.Errorf("getting page: %w", err)
	}

	return pageFromGetRow(row, title), nil
}

func pageTitle(path string, draft *Draft, published *Version) string {
	if draft != nil {
		return draft.Title
	}
	if published != nil {
		return published.Title
	}
	return path
}

func sameContent(left, right Content) bool {
	return left.Title == right.Title &&
		reflect.DeepEqual(left.SEO, right.SEO) &&
		reflect.DeepEqual(left.Blocks, right.Blocks)
}

func (d Draft) Content() Content {
	return Content{Title: d.Title, SEO: d.SEO, Blocks: d.Blocks}
}

func pageFromGetRow(row sqlc.GetPageRow, title string) Page {
	return Page{
		ID:                 row.ID,
		SiteID:             row.SiteID,
		Path:               row.Path,
		Title:              title,
		CreatedBy:          uuidFromPg(row.CreatedBy),
		AuthorEmail:        row.AuthorEmail,
		PublishedVersionID: uuidFromPg(row.PublishedVersionID),
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	}
}

func pageFromListRow(row sqlc.ListPagesRow) Page {
	return Page{
		ID:                 row.ID,
		SiteID:             row.SiteID,
		Path:               row.Path,
		Title:              row.Title,
		CreatedBy:          uuidFromPg(row.CreatedBy),
		AuthorEmail:        row.AuthorEmail,
		PublishedVersionID: uuidFromPg(row.PublishedVersionID),
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	}
}

func draftFromRow(row sqlc.PageDraft) Draft {
	return Draft{
		ID:            row.ID,
		SiteID:        row.SiteID,
		PageID:        row.PageID,
		AuthorID:      row.AuthorID,
		BaseVersionID: uuidFromPg(row.BaseVersionID),
		Title:         row.Title,
		SEO:           decodeSEO(row.Seo),
		Blocks:        decodeBlocks(row.Blocks),
		Version:       row.DraftVersion,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
	}
}

func versionFromRow(row sqlc.PageVersion) Version {
	version := Version{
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
	if row.PublishedAt.Valid {
		value := row.PublishedAt.Time
		version.PublishedAt = &value
	}

	return version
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

func timeParam(value *time.Time) pgtype.Timestamptz {
	if value == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *value, Valid: true}
}

func timePtr(value time.Time) *time.Time {
	return &value
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
