// Package pageversions implements the version endpoints of api/openapi.yaml
// and the version actions of the page editor. Home-page reads the version
// list through the pages handler.
package pageversions

import (
	"net/http"
	"uuid"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/pages"
	"app/models"
	"app/support/api"
)

type newVersion struct {
	FromVersionID string    `json:"from_version_id"`
	Title         string    `json:"title"`
	SEO           pages.SEO `json:"seo"`
	Name          string    `json:"name"`
	Comment       string    `json:"comment"`
}

func (f *newVersion) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(500)),
		rule.Field(&f.Comment, rule.Max(2000)),
	)
}

type saveVersion struct {
	Title     string             `json:"title"`
	SEO       pages.SEO          `json:"seo"`
	Variables map[string]*string `json:"variables"`
	Name      *string            `json:"name"`
	Comment   *string            `json:"comment"`
	Revision  int64              `json:"revision"`
}

func (f *saveVersion) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(300)),
		rule.Field(&f.Name, rule.Max(500)),
		rule.Field(&f.Comment, rule.Max(2000)),
		rule.Field(&f.Revision, rule.Required, rule.Min(1)),
	)
}

// Index lists the versions of a page, most recently updated first. It is the
// agent face of the list the page editor renders as props.
func Index(r *web.Request) *web.Response {
	siteID, pageID, viewer, err := scope(r)
	if err != nil {
		return pages.Error(r, err)
	}

	params, err := r.Query[pagination]()
	if err != nil {
		return web.Fail(err)
	}

	versions, total, err := actions.ListVersions(r, viewer, siteID, pageID, params.Limit, params.Offset)
	if err != nil {
		return pages.Error(r, err)
	}

	return web.JSON(pages.VersionList{
		Items: toVersions(versions),
		Total: total,
	})
}

// Show answers one version. The panel renders it as part of the page editor.
func Show(r *web.Request) *web.Response {
	siteID, pageID, viewer, err := scope(r)
	if err != nil {
		return pages.Error(r, err)
	}

	versionID, err := versionID(r)
	if err != nil {
		return api.NotFound(r, "no such version")
	}

	version, err := actions.GetVersion(r, viewer, siteID, pageID, versionID)
	if err != nil {
		return pages.Error(r, err)
	}

	return web.JSON(toVersion(version))
}

// Store creates a version, or forks an existing one with from_version_id.
func Store(r *web.Request) *web.Response {
	siteID, pageID, actor, err := actorScope(r)
	if err != nil {
		return pages.Error(r, err)
	}

	form, err := r.Validate[newVersion]()
	if err != nil {
		return web.Fail(err)
	}

	var from *uuid.UUID
	if form.FromVersionID != "" {
		parsed, parseErr := uuid.Parse(form.FromVersionID)
		if parseErr != nil {
			if api.Face(r) {
				return api.Fail(http.StatusBadRequest, "invalid_request", "from_version_id is not a UUID")
			}
			return web.Invalid("from_version_id", "Choose a version to copy.")
		}
		from = &parsed
	}

	if from == nil && form.Title == "" {
		return web.Invalid("title", "A new version needs a title.")
	}

	version, err := actions.CreateVersion(
		r, actor, siteID, pageID, from, form.Title, actions.SEO(form.SEO), form.Name, form.Comment,
	)
	if err != nil {
		return pages.Error(r, err)
	}

	if api.Face(r) {
		return web.Created(toVersion(version))
	}

	return web.Redirect(pageURL(siteID, pageID) + "?version=" + version.ID.String())
}

// Update saves a version in place. A stale revision is a conflict.
func Update(r *web.Request) *web.Response {
	siteID, pageID, actor, err := actorScope(r)
	if err != nil {
		return pages.Error(r, err)
	}

	versionID, err := versionID(r)
	if err != nil {
		return api.NotFound(r, "no such version")
	}

	form, err := r.Validate[saveVersion]()
	if err != nil {
		return web.Fail(err)
	}

	// ConvertEmptyStrings turns a blank field into null. An explicit null or
	// empty value is an empty string; an omitted key stays absent so the
	// renderer falls back to the type variable's default.
	var variables map[string]string
	if form.Variables != nil {
		variables = make(map[string]string, len(form.Variables))
		for key, value := range form.Variables {
			if value != nil {
				variables[key] = *value
				continue
			}
			variables[key] = ""
		}
	}

	version, err := actions.SaveVersion(
		r, actor, siteID, pageID, versionID,
		form.Title, actions.SEO(form.SEO), form.Name, form.Comment, variables, form.Revision,
	)
	if err != nil {
		return pages.Error(r, err)
	}

	if api.Face(r) {
		return web.JSON(toVersion(version))
	}

	return web.Redirect(pageURL(siteID, pageID) + "?version=" + version.ID.String())
}

// Destroy deletes a version unless the page publishes it.
func Destroy(r *web.Request) *web.Response {
	siteID, pageID, actor, err := actorScope(r)
	if err != nil {
		return pages.Error(r, err)
	}

	versionID, err := versionID(r)
	if err != nil {
		return api.NotFound(r, "no such version")
	}

	if err := actions.DeleteVersion(r, actor, siteID, pageID, versionID); err != nil {
		return pages.Error(r, err)
	}

	if api.Face(r) {
		return web.NoContent()
	}

	return web.Redirect(pageURL(siteID, pageID))
}

type pagination struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

func scope(r *web.Request) (uuid.UUID, uuid.UUID, actions.Viewer, error) {
	siteID, pageID, actor, err := actorScope(r)

	return siteID, pageID, actor.Viewer(), err
}

func actorScope(r *web.Request) (uuid.UUID, uuid.UUID, actions.Actor, error) {
	siteID, err := uuid.Parse(r.PathValue("site"))
	if err != nil {
		return uuid.Nil(), uuid.Nil(), actions.Actor{}, actions.ErrSiteNotFound
	}
	pageID, err := uuid.Parse(r.PathValue("page"))
	if err != nil {
		return uuid.Nil(), uuid.Nil(), actions.Actor{}, actions.ErrPageNotFound
	}

	user := models.CurrentUser(r)
	if user == nil {
		return uuid.Nil(), uuid.Nil(), actions.Actor{}, actions.ErrPageNotFound
	}

	workspace, err := models.Can(r, models.PermissionSiteManage)
	if err != nil {
		return uuid.Nil(), uuid.Nil(), actions.Actor{}, err
	}

	return siteID, pageID, actions.Actor{
		UserID:    user.ID,
		Workspace: workspace,
		Kind:      actions.ActorHuman,
	}, nil
}

func versionID(r *web.Request) (uuid.UUID, error) {
	return uuid.Parse(r.PathValue("version"))
}

func pageURL(siteID, pageID uuid.UUID) string {
	return "/sites/" + siteID.String() + "/pages/" + pageID.String()
}

func toVersion(version actions.Version) pages.Version {
	return pages.Version{
		ID:                  version.ID,
		PageID:              version.PageID,
		Title:               version.Title,
		SEO:                 pages.SEO(version.SEO),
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

func toVersions(versions []actions.Version) []pages.Version {
	out := make([]pages.Version, 0, len(versions))
	for _, version := range versions {
		out = append(out, toVersion(version))
	}

	return out
}

func toAuthor(author *actions.Author) *pages.Author {
	if author == nil {
		return nil
	}

	return &pages.Author{ID: author.ID, Email: author.Email}
}
