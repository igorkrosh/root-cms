// Package pages implements the page pages of the admin panel and the page
// endpoints of api/openapi.yaml. One handler serves both faces: an agent API
// request gets JSON, an Inertia visit gets props.
package pages

import (
	"errors"
	"net/http"
	"time"
	"uuid"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/files"
	"app/handlers/pagetypes"
	"app/models"
	"app/support/api"
)

// Author is the user a page or version records.
type Author struct {
	ID    uuid.UUID `json:"id"`
	Email string    `json:"email"`
}

// SEO is the search metadata of a version.
type SEO struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Page is the API shape of a page.
type Page struct {
	ID                 uuid.UUID  `json:"id"`
	Path               string     `json:"path"`
	Title              string     `json:"title"`
	Status             string     `json:"status"`
	TypeID             *uuid.UUID `json:"type_id"`
	TypeVersionID      *uuid.UUID `json:"type_version_id"`
	PublishedVersionID *uuid.UUID `json:"published_version_id"`
	Author             *Author    `json:"author,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// PageList is a page of pages.
type PageList struct {
	Items []Page `json:"items"`
	Total int64  `json:"total"`
}

// Version is the API shape of a version.
type Version struct {
	ID                  uuid.UUID         `json:"id"`
	PageID              uuid.UUID         `json:"page_id"`
	Title               string            `json:"title"`
	SEO                 SEO               `json:"seo"`
	Variables           map[string]string `json:"variables"`
	Author              *Author           `json:"author,omitempty"`
	ActorKind           string            `json:"actor_kind"`
	Name                string            `json:"name"`
	Comment             string            `json:"comment"`
	ForkedFromVersionID *uuid.UUID        `json:"forked_from_version_id"`
	Revision            int64             `json:"revision"`
	CreatedAt           time.Time         `json:"created_at"`
	UpdatedAt           time.Time         `json:"updated_at"`
}

// VersionList is a page of versions.
type VersionList struct {
	Items []Version `json:"items"`
	Total int64     `json:"total"`
}

// PageDetail is a page with the version it publishes, if any.
type PageDetail struct {
	Page             Page     `json:"page"`
	PublishedVersion *Version `json:"published_version,omitempty"`
}

type newPage struct {
	Path  string `json:"path"`
	Title string `json:"title"`
	SEO   SEO    `json:"seo"`
}

func (f *newPage) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Path, rule.Required),
		rule.Field(&f.Title, rule.Required, rule.Max(300)),
	)
}

type updatePage struct {
	Path          validation.Sometimes[string]  `json:"path"`
	TypeID        validation.Sometimes[*string] `json:"type_id"`
	TypeVersionID validation.Sometimes[*string] `json:"type_version_id"`
}

func (f *updatePage) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Path, rule.Required),
		rule.Field(&f.TypeID, rule.UUID),
		rule.Field(&f.TypeVersionID, rule.UUID),
	)
}

type pagination struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

type versionFilter struct {
	Version string `json:"version"`
}

// panelPageSize is the pages table size; the API keeps the shared default.
const panelPageSize = 20

// Index lists the pages of a site, by path.
func Index(r *web.Request) *web.Response {
	siteID, err := siteID(r)
	if err != nil {
		return api.NotFound(r, "no such site")
	}

	viewer, err := viewer(r)
	if err != nil {
		return web.Fail(err)
	}

	params, err := r.Query[pagination]()
	if err != nil {
		return web.Fail(err)
	}

	if !api.Face(r) && (params.Limit <= 0 || params.Limit > panelPageSize) {
		params.Limit = panelPageSize
	}

	found, total, err := actions.ListPages(r, viewer, siteID, params.Limit, params.Offset)
	if err != nil {
		return Error(r, err)
	}

	list := PageList{Items: toPages(found), Total: total}
	if api.Face(r) {
		return web.JSON(list)
	}

	canWrite, canPublish, err := permissions(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Pages"})

	return inertia.Render("Pages/Index", inertia.Props{
		"siteID":     siteID,
		"pages":      list,
		"page":       pageNumber(params.Limit, params.Offset),
		"pageSize":   params.Limit,
		"canWrite":   canWrite,
		"canPublish": canPublish,
	})
}

// pageNumber turns an offset into the 1-based page the table shows.
func pageNumber(limit, offset int) int {
	if limit <= 0 || offset < 0 {
		return 1
	}

	return offset/limit + 1
}

// Show renders one page with its versions and the selected version.
func Show(r *web.Request) *web.Response {
	siteID, err := siteID(r)
	if err != nil {
		return api.NotFound(r, "no such site")
	}
	pageID, err := pageID(r)
	if err != nil {
		return api.NotFound(r, "no such page")
	}

	viewer, err := viewer(r)
	if err != nil {
		return web.Fail(err)
	}

	detail, err := actions.GetPage(r, viewer, siteID, pageID)
	if err != nil {
		return Error(r, err)
	}

	if api.Face(r) {
		return web.JSON(toDetail(detail))
	}

	// shortcut: the editor loads up to 100 versions without paging; add query
	// paging when a site grows past that.
	versions, total, err := actions.ListVersions(r, viewer, siteID, pageID, 100, 0)
	if err != nil {
		return Error(r, err)
	}

	selected := selectVersion(r, versions, detail.PublishedVersion)
	canWrite, canPublish, err := permissions(r)
	if err != nil {
		return web.Fail(err)
	}

	// shortcut: the editor loads up to 100 types without paging; add selector
	// paging when a site grows past that.
	types, typeTotal, err := actions.ListPageTypes(r, viewer, siteID, 100, 0)
	if err != nil {
		return Error(r, err)
	}

	typeVersions := pagetypes.PageTypeVersionList{Items: []pagetypes.PageTypeVersion{}}
	var typeVersion *pagetypes.PageTypeVersion
	if detail.Page.TypeID != nil {
		// shortcut: the page editor loads up to 100 type versions without
		// paging; add selector paging when a type grows past that.
		found, foundTotal, err := actions.ListPageTypeVersions(
			r, viewer, siteID, *detail.Page.TypeID, 100, 0,
		)
		if err != nil {
			return Error(r, err)
		}
		typeVersions = pagetypes.PageTypeVersionList{
			Items: pagetypes.ToPageTypeVersions(found),
			Total: foundTotal,
		}

		effective, err := actions.PageTypeVersionForPage(r, viewer, siteID, pageID)
		if err != nil {
			return Error(r, err)
		}
		typeVersion = pagetypes.ToPageTypeVersionPtr(effective)
	}

	fileIDs := make([]uuid.UUID, 0)
	if selected != nil && typeVersion != nil {
		for _, variable := range typeVersion.Variables {
			if variable.Type != "image" && variable.Type != "file" {
				continue
			}
			if id, err := uuid.Parse(selected.Variables[variable.Key]); err == nil {
				fileIDs = append(fileIDs, id)
			}
		}
	}
	storedFiles, err := actions.ListFilesByID(r, viewer, siteID, fileIDs)
	if err != nil {
		return Error(r, err)
	}

	head.Merge(r, head.Head{Title: detail.Page.Title})

	return inertia.Render("Pages/Show", inertia.Props{
		"siteID":           siteID,
		"page":             ToPage(detail.Page),
		"publishedVersion": toVersionPtr(detail.PublishedVersion),
		"versions":         VersionList{Items: toVersions(versions), Total: total},
		"version":          toVersionPtr(selected),
		"types":            pagetypes.PageTypeList{Items: pagetypes.ToPageTypes(types), Total: typeTotal},
		"typeVersions":     typeVersions,
		"typeVersion":      typeVersion,
		"files":            files.ToFileList(storedFiles),
		"canWrite":         canWrite,
		"canPublish":       canPublish,
	})
}

// Store creates a draft page and its first version.
func Store(r *web.Request) *web.Response {
	siteID, err := siteID(r)
	if err != nil {
		return api.NotFound(r, "no such site")
	}

	actor, err := actor(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[newPage]()
	if err != nil {
		return web.Fail(err)
	}

	detail, created, err := actions.CreatePage(r, actor, siteID, form.Path, form.Title, actions.SEO(form.SEO))
	if err != nil {
		return Error(r, err)
	}

	if api.Face(r) {
		return web.Created(toDetail(detail))
	}

	return web.Redirect(pageURL(siteID, detail.Page.ID) + "?version=" + created.ID.String())
}

// Update changes the path and/or the type of a page.
func Update(r *web.Request) *web.Response {
	siteID, err := siteID(r)
	if err != nil {
		return api.NotFound(r, "no such site")
	}
	pageID, err := pageID(r)
	if err != nil {
		return api.NotFound(r, "no such page")
	}

	actor, err := actor(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[updatePage]()
	if err != nil {
		return web.Fail(err)
	}

	var path *string
	if form.Path.Present {
		path = &form.Path.Value
	}

	change := actions.TypeChange{Set: form.TypeID.Present, VersionSet: form.TypeVersionID.Present}
	if form.TypeID.Present && form.TypeID.Value != nil && *form.TypeID.Value != "" {
		parsed, parseErr := uuid.Parse(*form.TypeID.Value)
		if parseErr != nil {
			if api.Face(r) {
				return api.Fail(http.StatusBadRequest, "invalid_request", "type_id is not a UUID")
			}
			return web.Invalid("type_id", "Choose a type from this site.")
		}
		change.ID = &parsed
	}
	if form.TypeVersionID.Present && form.TypeVersionID.Value != nil && *form.TypeVersionID.Value != "" {
		parsed, parseErr := uuid.Parse(*form.TypeVersionID.Value)
		if parseErr != nil {
			if api.Face(r) {
				return api.Fail(http.StatusBadRequest, "invalid_request", "type_version_id is not a UUID")
			}
			return web.Invalid("type_version_id", "Choose a version of this type.")
		}
		change.VersionID = &parsed
	}

	page, err := actions.UpdatePage(r, actor, siteID, pageID, path, change)
	if err != nil {
		return Error(r, err)
	}

	if api.Face(r) {
		return web.JSON(ToPage(page))
	}

	return web.Redirect(pageURL(siteID, pageID))
}

// Destroy deletes a page and its versions.
func Destroy(r *web.Request) *web.Response {
	siteID, err := siteID(r)
	if err != nil {
		return api.NotFound(r, "no such site")
	}
	pageID, err := pageID(r)
	if err != nil {
		return api.NotFound(r, "no such page")
	}

	actor, err := actor(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.DeletePage(r, actor, siteID, pageID); err != nil {
		return Error(r, err)
	}

	if api.Face(r) {
		return web.NoContent()
	}

	return web.Redirect("/sites/" + siteID.String() + "/pages")
}

// SelectVersion picks the version the editor opens: the requested one, then
// the published one, then the most recently updated.
func selectVersion(r *web.Request, versions []actions.Version, published *actions.Version) *actions.Version {
	filter, err := r.Query[versionFilter]()
	if err == nil && filter.Version != "" {
		if id, err := uuid.Parse(filter.Version); err == nil {
			for i := range versions {
				if versions[i].ID == id {
					return &versions[i]
				}
			}
		}
	}

	if published != nil {
		return published
	}
	if len(versions) > 0 {
		return &versions[0]
	}

	return nil
}

func actor(r *web.Request) (actions.Actor, error) {
	user := models.CurrentUser(r)
	if user == nil {
		return actions.Actor{}, errors.New("pages: no signed-in user")
	}

	workspace, err := models.Can(r, models.PermissionSiteManage)
	if err != nil {
		return actions.Actor{}, err
	}

	return actions.Actor{UserID: user.ID, Workspace: workspace, Kind: actions.ActorHuman}, nil
}

func viewer(r *web.Request) (actions.Viewer, error) {
	a, err := actor(r)
	if err != nil {
		return actions.Viewer{}, err
	}

	return a.Viewer(), nil
}

func permissions(r *web.Request) (canWrite, canPublish bool, err error) {
	canWrite, err = models.Can(r, models.PermissionContentWrite)
	if err != nil {
		return false, false, err
	}
	canPublish, err = models.Can(r, models.PermissionContentPublish)

	return canWrite, canPublish, err
}

func siteID(r *web.Request) (uuid.UUID, error) {
	return uuid.Parse(r.PathValue("site"))
}

func pageID(r *web.Request) (uuid.UUID, error) {
	return uuid.Parse(r.PathValue("page"))
}

func pageURL(siteID, pageID uuid.UUID) string {
	return "/sites/" + siteID.String() + "/pages/" + pageID.String()
}

func Error(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, actions.ErrSiteNotFound):
		return api.NotFound(r, "no such site")
	case errors.Is(err, actions.ErrPageNotFound):
		return api.NotFound(r, "no such page")
	case errors.Is(err, actions.ErrVersionNotFound):
		return api.NotFound(r, "no such version")
	case errors.Is(err, actions.ErrInvalidPath):
		if api.Face(r) {
			return api.Fail(http.StatusBadRequest, "invalid_request", "the path is malformed or reserved")
		}
		return web.Invalid("path", "Enter an absolute path such as /about.")
	case errors.Is(err, actions.ErrInvalidTitle):
		if api.Face(r) {
			return api.Fail(http.StatusBadRequest, "invalid_request", "the title is empty or too long")
		}
		return web.Invalid("title", "The title is required and must be at most 300 characters.")
	case errors.Is(err, actions.ErrInvalidVersionName):
		if api.Face(r) {
			return api.Fail(http.StatusBadRequest, "invalid_request", "the version name is too long")
		}
		return web.Invalid("name", "The name must be at most 500 characters.")
	case errors.Is(err, actions.ErrInvalidComment):
		if api.Face(r) {
			return api.Fail(http.StatusBadRequest, "invalid_request", "the version comment is too long")
		}
		return web.Invalid("comment", "The comment must be at most 2000 characters.")
	case errors.Is(err, actions.ErrPathTaken):
		if api.Face(r) {
			return api.Fail(http.StatusConflict, "path_taken", "this path already exists in the site")
		}
		return web.Invalid("path", "A page with this path already exists.")
	case errors.Is(err, actions.ErrVersionConflict):
		if api.Face(r) {
			return api.Fail(http.StatusConflict, "version_conflict", "the version changed since it was read")
		}
		return web.Invalid("revision", "This version changed in another tab. Reload and try again.")
	case errors.Is(err, actions.ErrVersionInUse):
		if api.Face(r) {
			return api.Fail(http.StatusConflict, "version_in_use", "the page publishes this version")
		}
		return web.Invalid("version", "The page publishes this version; publish another one first.")
	case errors.Is(err, actions.ErrNothingToUpdate):
		if api.Face(r) {
			return api.Fail(http.StatusUnprocessableEntity, "invalid_request", "nothing to update")
		}
		return web.Invalid("path", "Nothing to update.")
	case errors.Is(err, actions.ErrPageTypeNotFound):
		return api.NotFound(r, "no such page type")
	case errors.Is(err, actions.ErrPageTypeVersionNotFound):
		return api.NotFound(r, "no such page type version")
	}

	var variableErr *actions.VariableError
	if errors.As(err, &variableErr) {
		return web.Invalid("variables."+variableErr.Key, variableErr.Reason)
	}

	return web.Fail(err)
}

func ToPage(page actions.Page) Page {
	return Page{
		ID:                 page.ID,
		Path:               page.Path,
		Title:              page.Title,
		Status:             page.Status,
		TypeID:             page.TypeID,
		TypeVersionID:      page.TypeVersionID,
		PublishedVersionID: page.PublishedVersionID,
		Author:             toAuthor(page.Author),
		CreatedAt:          page.CreatedAt,
		UpdatedAt:          page.UpdatedAt,
	}
}

func toPages(pages []actions.Page) []Page {
	out := make([]Page, 0, len(pages))
	for _, page := range pages {
		out = append(out, ToPage(page))
	}

	return out
}

func toVersion(version actions.Version) Version {
	return Version{
		ID:                  version.ID,
		PageID:              version.PageID,
		Title:               version.Title,
		SEO:                 SEO(version.SEO),
		Variables:           version.Variables,
		Author:              toAuthor(version.Author),
		ActorKind:           version.ActorKind,
		Name:                version.Name,
		Comment:             version.Comment,
		ForkedFromVersionID: version.ForkedFromVersionID,
		Revision:            version.Revision,
		CreatedAt:           version.CreatedAt,
		UpdatedAt:           version.UpdatedAt,
	}
}

func toVersions(versions []actions.Version) []Version {
	out := make([]Version, 0, len(versions))
	for _, version := range versions {
		out = append(out, toVersion(version))
	}

	return out
}

func toVersionPtr(version *actions.Version) *Version {
	if version == nil {
		return nil
	}

	converted := toVersion(*version)

	return &converted
}

func toDetail(detail actions.PageDetail) PageDetail {
	return PageDetail{
		Page:             ToPage(detail.Page),
		PublishedVersion: toVersionPtr(detail.PublishedVersion),
	}
}

func toAuthor(author *actions.Author) *Author {
	if author == nil {
		return nil
	}

	return &Author{ID: author.ID, Email: author.Email}
}
