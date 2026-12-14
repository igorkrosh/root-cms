package actions

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"

	"go.laravel.com/db"

	"app/support/tenant"
)

const (
	maxPathLength    = 512
	maxTitleLength   = 300
	maxNameLength    = 500
	maxCommentLength = 2000

	// ActorHuman is the attribution kind of a signed-in panel user.
	ActorHuman = "human"
)

var (
	// ErrPageNotFound answers 404 for an unknown page of the site.
	ErrPageNotFound = errors.New("page not found")
	// ErrInvalidPath rejects a path that is empty, reserved or malformed.
	ErrInvalidPath = errors.New("invalid page path")
	// ErrInvalidTitle rejects an empty or too long title.
	ErrInvalidTitle = errors.New("invalid page title")
	// ErrInvalidVersionName rejects a version name that is too long.
	ErrInvalidVersionName = errors.New("invalid version name")
	// ErrInvalidComment rejects a comment that is too long.
	ErrInvalidComment = errors.New("invalid version comment")
	// ErrPathTaken rejects a path that already exists in the site.
	ErrPathTaken = errors.New("page path already exists")
	// ErrVersionNotFound answers 404 for an unknown version.
	ErrVersionNotFound = errors.New("page version not found")
	// ErrVersionConflict rejects a save with a stale revision.
	ErrVersionConflict = errors.New("page version revision conflict")
	// ErrVersionInUse refuses to delete the version the page publishes.
	ErrVersionInUse = errors.New("the version is selected by the page")
	// ErrNothingToUpdate rejects a page update with no fields.
	ErrNothingToUpdate = errors.New("nothing to update")
)

// maxVariableLength caps one text variable value.
const maxVariableLength = 10000

// VariableError names a version variable the page type rejects.
type VariableError struct {
	Key    string
	Reason string
}

func (e *VariableError) Error() string {
	return "invalid page variable " + e.Key + ": " + e.Reason
}

// TypeChange sets or clears the type of a page and the type version it pins.
// A Set false keeps the type; a VersionSet false keeps the pin, except that
// changing the type clears it.
type TypeChange struct {
	Set        bool
	ID         *uuid.UUID
	VersionSet bool
	VersionID  *uuid.UUID
}

// SEO is the search metadata of a version.
type SEO struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Author is the user a page or version records.
type Author struct {
	ID    uuid.UUID
	Email string
}

// Page is the identity of a page, its status and the version it rolls out.
// Title is derived: the published version, then the most recently updated
// version, then the path.
type Page struct {
	ID                 uuid.UUID
	SiteID             uuid.UUID
	Path               string
	Title              string
	Status             string
	TypeID             *uuid.UUID
	TypeVersionID      *uuid.UUID
	Author             *Author
	PublishedVersionID *uuid.UUID
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// Version is one mutable content document of a page.
type Version struct {
	ID                  uuid.UUID
	SiteID              uuid.UUID
	PageID              uuid.UUID
	Title               string
	SEO                 SEO
	Variables           map[string]any
	Author              *Author
	ActorKind           string
	Name                string
	Comment             string
	ForkedFromVersionID *uuid.UUID
	Revision            int64
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// PageDetail is a page with the version it publishes, if any.
type PageDetail struct {
	Page             Page
	PublishedVersion *Version
}

// Actor is the caller of a write; Kind is recorded on versions.
type Actor struct {
	UserID    string
	Workspace bool
	Kind      string
}

// Viewer projects the actor to the read scope.
func (a Actor) Viewer() Viewer {
	return Viewer{UserID: a.UserID, Workspace: a.Workspace}
}

// ListPages returns a page of the site's pages, by path, and the total count.
func ListPages(ctx context.Context, viewer Viewer, siteID uuid.UUID, limit, offset int) ([]Page, int64, error) {
	limit, offset = pageBounds(limit, offset)

	result, err := tenant.Value(ctx, pageScope(viewer, siteID), func(ctx context.Context) (pageList, error) {
		if err := ensureSite(ctx, viewer, siteID); err != nil {
			return pageList{}, err
		}

		rows, err := db.Select[pageRow](ctx, `
			SELECT p.id, p.site_id, p.path, p.status, p.type_id, p.type_version_id,
			       p.published_version_id, p.created_at, p.updated_at,
			       COALESCE(
			           (SELECT v.title FROM page_versions v WHERE v.id = p.published_version_id),
			           (SELECT v.title FROM page_versions v WHERE v.page_id = p.id
			            ORDER BY v.updated_at DESC, v.id LIMIT 1),
			           p.path
			       ) AS title,
			       u.id AS author_id, u.email AS author_email
			FROM pages p
			LEFT JOIN users u ON u.id = p.created_by
			WHERE p.site_id = ?
			ORDER BY p.path
			LIMIT ? OFFSET ?`, siteID, limit, offset)
		if err != nil {
			return pageList{}, err
		}

		total, err := db.SelectOne[int64](ctx,
			`SELECT count(*) FROM pages WHERE site_id = ?`, siteID)
		if err != nil {
			return pageList{}, err
		}

		pages := make([]Page, 0, len(rows))
		for _, row := range rows {
			pages = append(pages, pageFromRow(row))
		}

		return pageList{Items: pages, Total: total}, nil
	})
	if err != nil {
		return nil, 0, err
	}

	return result.Items, result.Total, nil
}

// GetPage returns one page with the version it publishes, if any.
func GetPage(ctx context.Context, viewer Viewer, siteID, pageID uuid.UUID) (PageDetail, error) {
	return tenant.Value(ctx, pageScope(viewer, siteID), func(ctx context.Context) (PageDetail, error) {
		if err := ensureSite(ctx, viewer, siteID); err != nil {
			return PageDetail{}, err
		}

		return getPage(ctx, siteID, pageID)
	})
}

// CreatePage writes a draft page and its first version in one transaction.
func CreatePage(ctx context.Context, actor Actor, siteID uuid.UUID, path, title string, seo SEO) (PageDetail, Version, error) {
	path, err := NormalizePath(path)
	if err != nil {
		return PageDetail{}, Version{}, err
	}
	title, err = normalizeTitle(title)
	if err != nil {
		return PageDetail{}, Version{}, err
	}

	pageID, versionID := uuid.NewV7(), uuid.NewV7()
	err = tenant.Run(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) error {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return err
		}

		if _, err := db.Exec(ctx, `
			INSERT INTO pages (id, site_id, path, created_by)
			VALUES (?, ?, ?, ?)`, pageID, siteID, path, actor.UserID); err != nil {
			if db.IsUniqueViolation(err) {
				return ErrPathTaken
			}

			return err
		}

		if _, err := db.Exec(ctx, `
			INSERT INTO page_versions
			    (id, site_id, page_id, title, seo, author_id, actor_kind, name)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			versionID, siteID, pageID, title, db.NewJSON(normalizeSEO(seo)),
			actor.UserID, actor.Kind, "Initial version"); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return PageDetail{}, Version{}, err
	}

	detail, err := tenant.Value(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) (PageDetail, error) {
		return getPage(ctx, siteID, pageID)
	})
	if err != nil {
		return PageDetail{}, Version{}, err
	}

	created, err := tenant.Value(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) (Version, error) {
		return getVersion(ctx, siteID, pageID, versionID)
	})
	if err != nil {
		return PageDetail{}, Version{}, err
	}

	return detail, created, nil
}

// UpdatePage changes the path, the type and/or the pinned type version of a
// page. A nil path keeps the path; a TypeChange with Set false keeps the type.
func UpdatePage(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
	path *string,
	typeChange TypeChange,
) (Page, error) {
	if path == nil && !typeChange.Set && !typeChange.VersionSet {
		return Page{}, ErrNothingToUpdate
	}

	if path != nil {
		normalized, err := NormalizePath(*path)
		if err != nil {
			return Page{}, err
		}
		path = &normalized
	}

	return tenant.Value(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) (Page, error) {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return Page{}, err
		}

		current, err := getPage(ctx, siteID, pageID)
		if err != nil {
			return Page{}, err
		}

		nextTypeID := current.Page.TypeID
		if typeChange.Set {
			nextTypeID = typeChange.ID
			if nextTypeID != nil {
				var found uuid.UUID
				err := db.SelectOneInto(ctx, &found,
					`SELECT id FROM page_types WHERE id = ? AND site_id = ?`,
					*nextTypeID, siteID)
				if db.IsNotFound(err) {
					return Page{}, ErrPageTypeNotFound
				}
				if err != nil {
					return Page{}, err
				}
			}
		}

		nextVersionID := current.Page.TypeVersionID
		switch {
		case typeChange.VersionSet:
			nextVersionID = typeChange.VersionID
		case typeChange.Set:
			nextVersionID = nil
		}
		if nextTypeID == nil {
			nextVersionID = nil
		}
		if nextVersionID != nil {
			var found uuid.UUID
			err := db.SelectOneInto(ctx, &found, `
				SELECT id FROM page_type_versions
				WHERE id = ? AND type_id = ? AND site_id = ?`,
				*nextVersionID, *nextTypeID, siteID)
			if db.IsNotFound(err) {
				return Page{}, ErrPageTypeVersionNotFound
			}
			if err != nil {
				return Page{}, err
			}
		}

		sets := []string{"updated_at = now()"}
		args := make([]any, 0, 6)
		if path != nil {
			sets = append(sets, "path = ?")
			args = append(args, *path)
		}
		if typeChange.Set {
			sets = append(sets, "type_id = ?")
			var typeID any
			if nextTypeID != nil {
				typeID = *nextTypeID
			}
			args = append(args, typeID)
		}
		if typeChange.Set || typeChange.VersionSet {
			sets = append(sets, "type_version_id = ?")
			var versionID any
			if nextVersionID != nil {
				versionID = *nextVersionID
			}
			args = append(args, versionID)
		}
		args = append(args, pageID, siteID)

		result, err := db.Exec(ctx, `
			UPDATE pages SET `+strings.Join(sets, ", ")+`
			WHERE id = ? AND site_id = ?`, args...)
		if err != nil {
			if db.IsUniqueViolation(err) {
				return Page{}, ErrPathTaken
			}

			return Page{}, err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return Page{}, err
		}
		if affected == 0 {
			return Page{}, ErrPageNotFound
		}

		detail, err := getPage(ctx, siteID, pageID)
		if err != nil {
			return Page{}, err
		}

		return detail.Page, nil
	})
}

// DeletePage removes the page and, by cascade, its versions.
func DeletePage(ctx context.Context, actor Actor, siteID, pageID uuid.UUID) error {
	return tenant.Run(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) error {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return err
		}

		result, err := db.Exec(ctx,
			`DELETE FROM pages WHERE id = ? AND site_id = ?`, pageID, siteID)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrPageNotFound
		}

		return nil
	})
}

// ListVersions returns the page's versions, most recently updated first.
func ListVersions(ctx context.Context, viewer Viewer, siteID, pageID uuid.UUID, limit, offset int) ([]Version, int64, error) {
	limit, offset = pageBounds(limit, offset)

	result, err := tenant.Value(ctx, pageScope(viewer, siteID), func(ctx context.Context) (versionList, error) {
		if err := ensureSite(ctx, viewer, siteID); err != nil {
			return versionList{}, err
		}
		if err := requirePage(ctx, siteID, pageID); err != nil {
			return versionList{}, err
		}

		rows, err := db.Select[versionRow](ctx, `
			SELECT v.id, v.site_id, v.page_id, v.title, v.seo, v.variables, v.actor_kind,
			       v.name, v.comment, v.forked_from_version_id, v.revision,
			       v.created_at, v.updated_at,
			       u.id AS author_id, u.email AS author_email
			FROM page_versions v
			LEFT JOIN users u ON u.id = v.author_id
			WHERE v.site_id = ? AND v.page_id = ?
			ORDER BY v.updated_at DESC, v.id
			LIMIT ? OFFSET ?`, siteID, pageID, limit, offset)
		if err != nil {
			return versionList{}, err
		}

		total, err := db.SelectOne[int64](ctx,
			`SELECT count(*) FROM page_versions WHERE site_id = ? AND page_id = ?`,
			siteID, pageID)
		if err != nil {
			return versionList{}, err
		}

		versions := make([]Version, 0, len(rows))
		for _, row := range rows {
			versions = append(versions, versionFromRow(row))
		}

		return versionList{Items: versions, Total: total}, nil
	})
	if err != nil {
		return nil, 0, err
	}

	return result.Items, result.Total, nil
}

// GetVersion returns one version of a page.
func GetVersion(ctx context.Context, viewer Viewer, siteID, pageID, versionID uuid.UUID) (Version, error) {
	return tenant.Value(ctx, pageScope(viewer, siteID), func(ctx context.Context) (Version, error) {
		if err := ensureSite(ctx, viewer, siteID); err != nil {
			return Version{}, err
		}

		return getVersion(ctx, siteID, pageID, versionID)
	})
}

// CreateVersion writes a new version. With a source version the content is
// copied; otherwise the caller supplies the title and SEO.
func CreateVersion(
	ctx context.Context,
	actor Actor,
	siteID, pageID uuid.UUID,
	fromVersionID *uuid.UUID,
	title string,
	seo SEO,
	name, comment string,
) (Version, error) {
	if fromVersionID == nil {
		var err error
		title, err = normalizeTitle(title)
		if err != nil {
			return Version{}, err
		}
	}
	name, err := normalizeVersionName(name)
	if err != nil {
		return Version{}, err
	}
	comment, err = normalizeComment(comment)
	if err != nil {
		return Version{}, err
	}

	versionID := uuid.NewV7()
	err = tenant.Run(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) error {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return err
		}
		if err := requirePage(ctx, siteID, pageID); err != nil {
			return err
		}

		variables := map[string]any{}
		if fromVersionID != nil {
			source, err := getVersion(ctx, siteID, pageID, *fromVersionID)
			if err != nil {
				return err
			}

			title, seo = source.Title, source.SEO
			variables = source.Variables
			if name == "" {
				name = "Fork of " + source.Name
				if source.Name == "" {
					name = "Fork of " + source.Title
				}
			}
		}

		_, err := db.Exec(ctx, `
			INSERT INTO page_versions
			    (id, site_id, page_id, title, seo, variables, author_id, actor_kind, name, comment, forked_from_version_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			versionID, siteID, pageID, title, db.NewJSON(normalizeSEO(seo)), db.NewJSON(variables),
			actor.UserID, actor.Kind, name, comment, fromVersionID)

		return err
	})
	if err != nil {
		return Version{}, err
	}

	return GetVersion(ctx, actor.Viewer(), siteID, pageID, versionID)
}

// SaveVersion writes a version in place. A stale revision is a conflict.
func SaveVersion(
	ctx context.Context,
	actor Actor,
	siteID, pageID, versionID uuid.UUID,
	title string,
	seo SEO,
	name *string,
	comment *string,
	variables map[string]any,
	expectedRevision int64,
) (Version, error) {
	title, err := normalizeTitle(title)
	if err != nil {
		return Version{}, err
	}
	if expectedRevision < 1 {
		return Version{}, ErrVersionConflict
	}

	err = tenant.Run(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) error {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return err
		}

		current, err := getVersion(ctx, siteID, pageID, versionID)
		if err != nil {
			return err
		}

		label := current.Name
		if name != nil {
			label, err = normalizeVersionName(*name)
			if err != nil {
				return err
			}
		}

		versionComment := current.Comment
		if comment != nil {
			versionComment, err = normalizeComment(*comment)
			if err != nil {
				return err
			}
		}

		nextVariables := current.Variables
		if variables != nil {
			nextVariables, err = cleanVariables(ctx, siteID, pageID, variables)
			if err != nil {
				return err
			}
		}

		result, err := db.Exec(ctx, `
			UPDATE page_versions
			SET title = ?, seo = ?, variables = ?, name = ?, comment = ?,
			    revision = revision + 1, updated_at = now()
			WHERE id = ? AND page_id = ? AND site_id = ? AND revision = ?`,
			title, db.NewJSON(normalizeSEO(seo)), db.NewJSON(nextVariables), label, versionComment,
			versionID, pageID, siteID, expectedRevision)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrVersionConflict
		}

		return nil
	})
	if err != nil {
		return Version{}, err
	}

	return GetVersion(ctx, actor.Viewer(), siteID, pageID, versionID)
}

// DeleteVersion removes a version unless the page selects it.
func DeleteVersion(ctx context.Context, actor Actor, siteID, pageID, versionID uuid.UUID) error {
	return tenant.Run(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) error {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return err
		}

		page, err := getPage(ctx, siteID, pageID)
		if err != nil {
			return err
		}
		if page.Page.PublishedVersionID != nil && *page.Page.PublishedVersionID == versionID {
			return ErrVersionInUse
		}

		result, err := db.Exec(ctx, `
			DELETE FROM page_versions
			WHERE id = ? AND page_id = ? AND site_id = ?`, versionID, pageID, siteID)
		if err != nil {
			return err
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrVersionNotFound
		}

		return nil
	})
}

// Publish rolls out one version at the public path.
func Publish(ctx context.Context, actor Actor, siteID, pageID, versionID uuid.UUID) (Page, error) {
	return tenant.Value(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) (Page, error) {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return Page{}, err
		}
		if err := requirePage(ctx, siteID, pageID); err != nil {
			return Page{}, err
		}

		var found uuid.UUID
		err := db.SelectOneInto(ctx, &found, `
			SELECT id FROM page_versions
			WHERE id = ? AND page_id = ? AND site_id = ?`,
			versionID, pageID, siteID)
		if db.IsNotFound(err) {
			return Page{}, ErrVersionNotFound
		}
		if err != nil {
			return Page{}, err
		}

		if _, err := db.Exec(ctx, `
			UPDATE pages
			SET status = 'published', published_version_id = ?, updated_at = now()
			WHERE id = ? AND site_id = ?`, versionID, pageID, siteID); err != nil {
			return Page{}, err
		}

		detail, err := getPage(ctx, siteID, pageID)
		if err != nil {
			return Page{}, err
		}

		return detail.Page, nil
	})
}

// Hide hides a page and keeps its published version. A draft has nothing to
// hide, so it stays a draft.
func Hide(ctx context.Context, actor Actor, siteID, pageID uuid.UUID) (Page, error) {
	return tenant.Value(ctx, pageScope(actor.Viewer(), siteID), func(ctx context.Context) (Page, error) {
		if err := ensureSite(ctx, actor.Viewer(), siteID); err != nil {
			return Page{}, err
		}

		detail, err := getPage(ctx, siteID, pageID)
		if err != nil {
			return Page{}, err
		}

		if detail.Page.Status != "draft" {
			if _, err := db.Exec(ctx, `
				UPDATE pages SET status = 'hidden', updated_at = now()
				WHERE id = ? AND site_id = ?`, pageID, siteID); err != nil {
				return Page{}, err
			}
		}

		detail, err = getPage(ctx, siteID, pageID)
		if err != nil {
			return Page{}, err
		}

		return detail.Page, nil
	})
}

// NormalizePath lowercases and normalizes a path, and rejects the reserved
// prefixes of the public site.
func NormalizePath(value string) (string, error) {
	path := strings.ToLower(strings.TrimSpace(value))
	if path == "" {
		return "", ErrInvalidPath
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	for len(path) > 1 && strings.HasSuffix(path, "/") {
		path = strings.TrimSuffix(path, "/")
	}
	if len(path) > maxPathLength || strings.Contains(path, "//") {
		return "", ErrInvalidPath
	}
	for _, r := range path {
		if unicode.IsSpace(r) || unicode.IsControl(r) || r == '?' || r == '#' || r == '\\' {
			return "", ErrInvalidPath
		}
	}
	for _, segment := range strings.Split(path, "/") {
		if segment == "." || segment == ".." {
			return "", ErrInvalidPath
		}
	}
	if reservedPath(path) {
		return "", ErrInvalidPath
	}

	return path, nil
}

func reservedPath(path string) bool {
	switch path {
	case "/api", "/assets", "/healthz", "/sitemap.xml", "/robots.txt", "/storage":
		return true
	}
	for _, prefix := range []string{"/api/", "/assets/", "/_", "/storage/"} {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}

	return false
}

func normalizeTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > maxTitleLength {
		return "", ErrInvalidTitle
	}

	return title, nil
}

func normalizeVersionName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if utf8.RuneCountInString(name) > maxNameLength {
		return "", ErrInvalidVersionName
	}

	return name, nil
}

func normalizeComment(comment string) (string, error) {
	comment = strings.TrimSpace(comment)
	if utf8.RuneCountInString(comment) > maxCommentLength {
		return "", ErrInvalidComment
	}

	return comment, nil
}

func normalizeSEO(seo SEO) SEO {
	return SEO{
		Title:       strings.TrimSpace(seo.Title),
		Description: strings.TrimSpace(seo.Description),
	}
}

type pageRow struct {
	ID                 uuid.UUID
	SiteID             uuid.UUID
	Path               string
	Status             string
	TypeID             *uuid.UUID
	TypeVersionID      *uuid.UUID
	Title              string
	PublishedVersionID *uuid.UUID
	CreatedAt          time.Time
	UpdatedAt          time.Time
	AuthorID           *uuid.UUID
	AuthorEmail        *string
}

type versionRow struct {
	ID                  uuid.UUID
	SiteID              uuid.UUID
	PageID              uuid.UUID
	Title               string
	SEO                 db.JSON[SEO]
	Variables           db.JSON[map[string]any]
	ActorKind           string
	Name                string
	Comment             string
	ForkedFromVersionID *uuid.UUID
	Revision            int64
	CreatedAt           time.Time
	UpdatedAt           time.Time
	AuthorID            *uuid.UUID
	AuthorEmail         *string
}

type pageList struct {
	Items []Page
	Total int64
}

type pageTypeVariablesRow struct {
	Variables db.JSON[[]PageTypeVariable]
}

type versionList struct {
	Items []Version
	Total int64
}

func pageFromRow(row pageRow) Page {
	return Page{
		ID:                 row.ID,
		SiteID:             row.SiteID,
		Path:               row.Path,
		Title:              row.Title,
		Status:             row.Status,
		TypeID:             row.TypeID,
		TypeVersionID:      row.TypeVersionID,
		Author:             authorFromRow(row.AuthorID, row.AuthorEmail),
		PublishedVersionID: row.PublishedVersionID,
		CreatedAt:          row.CreatedAt,
		UpdatedAt:          row.UpdatedAt,
	}
}

func versionFromRow(row versionRow) Version {
	variables := row.Variables.V
	if variables == nil {
		variables = map[string]any{}
	}

	return Version{
		ID:                  row.ID,
		SiteID:              row.SiteID,
		PageID:              row.PageID,
		Title:               row.Title,
		SEO:                 row.SEO.V,
		Variables:           variables,
		Author:              authorFromRow(row.AuthorID, row.AuthorEmail),
		ActorKind:           row.ActorKind,
		Name:                row.Name,
		Comment:             row.Comment,
		ForkedFromVersionID: row.ForkedFromVersionID,
		Revision:            row.Revision,
		CreatedAt:           row.CreatedAt,
		UpdatedAt:           row.UpdatedAt,
	}
}

func authorFromRow(id *uuid.UUID, email *string) *Author {
	if id == nil || email == nil {
		return nil
	}

	return &Author{ID: *id, Email: *email}
}

func getPage(ctx context.Context, siteID, pageID uuid.UUID) (PageDetail, error) {
	row, err := db.SelectOne[pageRow](ctx, `
		SELECT p.id, p.site_id, p.path, p.status, p.type_id, p.type_version_id,
		       p.published_version_id, p.created_at, p.updated_at,
		       COALESCE(
		           (SELECT v.title FROM page_versions v WHERE v.id = p.published_version_id),
		           (SELECT v.title FROM page_versions v WHERE v.page_id = p.id
		            ORDER BY v.updated_at DESC, v.id LIMIT 1),
		           p.path
		       ) AS title,
		       u.id AS author_id, u.email AS author_email
		FROM pages p
		LEFT JOIN users u ON u.id = p.created_by
		WHERE p.id = ? AND p.site_id = ?`, pageID, siteID)
	if db.IsNotFound(err) {
		return PageDetail{}, ErrPageNotFound
	}
	if err != nil {
		return PageDetail{}, err
	}

	detail := PageDetail{Page: pageFromRow(row)}
	if row.PublishedVersionID != nil {
		version, err := getVersion(ctx, siteID, pageID, *row.PublishedVersionID)
		if err != nil && !errors.Is(err, ErrVersionNotFound) {
			return PageDetail{}, err
		}
		if err == nil {
			detail.PublishedVersion = &version
		}
	}

	return detail, nil
}

func getVersion(ctx context.Context, siteID, pageID, versionID uuid.UUID) (Version, error) {
	row, err := db.SelectOne[versionRow](ctx, `
		SELECT v.id, v.site_id, v.page_id, v.title, v.seo, v.variables, v.actor_kind,
		       v.name, v.comment, v.forked_from_version_id, v.revision,
		       v.created_at, v.updated_at,
		       u.id AS author_id, u.email AS author_email
		FROM page_versions v
		LEFT JOIN users u ON u.id = v.author_id
		WHERE v.id = ? AND v.page_id = ? AND v.site_id = ?`,
		versionID, pageID, siteID)
	if db.IsNotFound(err) {
		return Version{}, ErrVersionNotFound
	}
	if err != nil {
		return Version{}, err
	}

	return versionFromRow(row), nil
}

// cleanVariables keeps only the keys the page type declares and validates each
// value against its kind. A missing key stays missing, so the renderer falls
// back to the variable's default; an explicit empty value is kept. An array
// value is a list of objects whose fields are filled from their defaults when
// omitted. A page without a type accepts no variables.
func cleanVariables(ctx context.Context, siteID, pageID uuid.UUID, values map[string]any) (map[string]any, error) {
	var declared []PageTypeVariable
	row, err := db.SelectOne[pageTypeVariablesRow](ctx, `
		SELECT v.variables
		FROM pages p
		JOIN page_types t ON t.id = p.type_id AND t.site_id = p.site_id
		JOIN page_type_versions v
		  ON v.id = COALESCE(p.type_version_id, t.active_version_id)
		 AND v.site_id = p.site_id
		WHERE p.id = ? AND p.site_id = ?`, pageID, siteID)
	if db.IsNotFound(err) {
		declared = nil
	} else if err != nil {
		return nil, err
	} else {
		declared = row.Variables.V
	}

	declaredByKey := make(map[string]PageTypeVariable, len(declared))
	for _, variable := range declared {
		declaredByKey[variable.Key] = variable
	}

	clean := make(map[string]any, len(declared))
	for key, raw := range values {
		variable, ok := declaredByKey[key]
		if !ok {
			return nil, &VariableError{Key: key, Reason: "The page type does not declare this variable."}
		}
		if variable.Type == "array" {
			items, err := cleanArrayValue(ctx, siteID, key, variable, raw)
			if err != nil {
				return nil, err
			}
			clean[key] = items
			continue
		}
		normalized, reason, err := cleanScalarValue(ctx, siteID, variable, raw)
		if err != nil {
			return nil, err
		}
		if reason != "" {
			return nil, &VariableError{Key: key, Reason: reason}
		}
		clean[key] = normalized
	}

	return clean, nil
}

// cleanScalarValue validates one scalar variable value and resolves its file
// reference when the kind stores one.
func cleanScalarValue(ctx context.Context, siteID uuid.UUID, variable PageTypeVariable, raw any) (string, string, error) {
	value := ""
	if raw != nil {
		text, ok := raw.(string)
		if !ok {
			return "", "The value must be a string.", nil
		}
		value = text
	}
	normalized, reason := variable.NormalizeValue(value)
	if reason != "" {
		return "", reason, nil
	}
	if (variable.Type == "image" || variable.Type == "file") && normalized != "" {
		fileID, err := uuid.Parse(normalized)
		if err != nil {
			if variable.Type == "image" {
				return "", "Choose an image.", nil
			}

			return "", "Choose a file.", nil
		}
		file, err := fileByID(ctx, siteID, fileID)
		if err != nil {
			if errors.Is(err, ErrFileNotFound) {
				return "", "The file does not exist in this site.", nil
			}

			return "", "", err
		}
		if !variable.AcceptsFile(file) {
			if variable.Type == "image" {
				return "", "Choose an image.", nil
			}

			return "", "This file type is not allowed.", nil
		}
	}

	return normalized, "", nil
}

// cleanArrayValue validates every item of an array variable against its
// declared element fields.
func cleanArrayValue(
	ctx context.Context,
	siteID uuid.UUID,
	key string,
	variable PageTypeVariable,
	raw any,
) ([]map[string]string, error) {
	items := []map[string]string{}
	if raw == nil {
		return items, nil
	}
	input, ok := raw.([]any)
	if !ok {
		return nil, &VariableError{Key: key, Reason: "The value must be an array."}
	}
	limit := variable.Settings.ArrayMaxItems()
	if len(input) > limit {
		return nil, &VariableError{
			Key:    key,
			Reason: "The array has more than " + strconv.Itoa(limit) + " items.",
		}
	}

	fields := []PageTypeVariable{}
	if variable.Settings != nil {
		fields = variable.Settings.Fields
	}
	fieldsByKey := make(map[string]PageTypeVariable, len(fields))
	for _, field := range fields {
		fieldsByKey[field.Key] = field
	}

	for index, entry := range input {
		row, ok := entry.(map[string]any)
		if !ok {
			return nil, &VariableError{
				Key:    key + "." + strconv.Itoa(index),
				Reason: "Each item must be an object.",
			}
		}
		for fieldKey := range row {
			if _, declared := fieldsByKey[fieldKey]; !declared {
				return nil, &VariableError{
					Key:    key + "." + strconv.Itoa(index) + "." + fieldKey,
					Reason: "The array does not declare this field.",
				}
			}
		}

		clean := make(map[string]string, len(fields))
		for _, field := range fields {
			rawValue, ok := row[field.Key]
			if !ok {
				rawValue = field.Default
			}
			normalized, reason, err := cleanScalarValue(ctx, siteID, field, rawValue)
			if err != nil {
				return nil, err
			}
			if reason != "" {
				return nil, &VariableError{
					Key:    key + "." + strconv.Itoa(index) + "." + field.Key,
					Reason: reason,
				}
			}
			clean[field.Key] = normalized
		}
		items = append(items, clean)
	}

	return items, nil
}

func requirePage(ctx context.Context, siteID, pageID uuid.UUID) error {
	var found uuid.UUID
	err := db.SelectOneInto(ctx, &found,
		`SELECT id FROM pages WHERE id = ? AND site_id = ?`, pageID, siteID)
	if db.IsNotFound(err) {
		return ErrPageNotFound
	}

	return err
}

func ensureSite(ctx context.Context, viewer Viewer, siteID uuid.UUID) error {
	var found uuid.UUID
	err := db.SelectOneInto(ctx, &found, `
		SELECT id FROM sites
		WHERE id = ? AND (?::boolean OR EXISTS (
		    SELECT 1 FROM memberships m
		    WHERE m.site_id = sites.id AND m.user_id = ?
		))`, siteID, viewer.Workspace, viewer.UserID)
	if db.IsNotFound(err) {
		return ErrSiteNotFound
	}

	return err
}

func pageScope(viewer Viewer, siteID uuid.UUID) tenant.Scope {
	return tenant.Scope{
		SiteID:    siteID,
		UserID:    viewer.UserID,
		Workspace: viewer.Workspace,
	}
}
