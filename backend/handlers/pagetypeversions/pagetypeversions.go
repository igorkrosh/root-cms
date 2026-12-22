// Package pagetypeversions implements the version endpoints of a page type
// under api/openapi.yaml. The panel reads versions through the type handler;
// this package is the agent face of creating, saving, rolling out and deleting
// them.
package pagetypeversions

import (
	"net/http"
	"uuid"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/igorkrosh/root-cms/backend/actions"
	"github.com/igorkrosh/root-cms/backend/handlers/pagetypes"
	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/support/api"
)

type newVersion struct {
	FromVersionID string               `json:"from_version_id"`
	Name          string               `json:"name"`
	Comment       string               `json:"comment"`
	Layout        string               `json:"layout"`
	Variables     []pagetypes.Variable `json:"variables"`
}

func (f *newVersion) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(500)),
		rule.Field(&f.Comment, rule.Max(2000)),
		rule.Field(&f.Layout, rule.Max(100)),
		rule.Field(&f.Variables, rule.Max(50)),
	)
}

type saveVersion struct {
	Name      *string              `json:"name"`
	Comment   *string              `json:"comment"`
	Layout    string               `json:"layout"`
	Variables []pagetypes.Variable `json:"variables"`
	Revision  int64                `json:"revision"`
}

func (f *saveVersion) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Max(500)),
		rule.Field(&f.Comment, rule.Max(2000)),
		rule.Field(&f.Layout, rule.Required, rule.Max(100)),
		rule.Field(&f.Variables, rule.Max(50)),
		rule.Field(&f.Revision, rule.Required, rule.Min(1)),
	)
}

type publishForm struct {
	Force bool `json:"force"`
}

type pagination struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// Index lists the versions of a type, most recently updated first.
func Index(r *web.Request) *web.Response {
	siteID, typeID, viewer, err := scope(r)
	if err != nil {
		return pagetypes.Error(r, err)
	}

	params, err := r.Query[pagination]()
	if err != nil {
		return web.Fail(err)
	}

	versions, total, err := actions.ListPageTypeVersions(
		r, viewer, siteID, typeID, params.Limit, params.Offset,
	)
	if err != nil {
		return pagetypes.Error(r, err)
	}

	return web.JSON(pagetypes.PageTypeVersionList{
		Items: pagetypes.ToPageTypeVersions(versions),
		Total: total,
	})
}

// Show answers one version of a type.
func Show(r *web.Request) *web.Response {
	siteID, typeID, viewer, err := scope(r)
	if err != nil {
		return pagetypes.Error(r, err)
	}

	versionID, err := versionID(r)
	if err != nil {
		return api.NotFound(r, "no such page type version")
	}

	version, err := actions.GetPageTypeVersion(r, viewer, siteID, typeID, versionID)
	if err != nil {
		return pagetypes.Error(r, err)
	}

	return web.JSON(pagetypes.ToPageTypeVersion(version))
}

// Store creates a version, or forks one with from_version_id.
func Store(r *web.Request) *web.Response {
	siteID, typeID, actor, err := actorScope(r)
	if err != nil {
		return pagetypes.Error(r, err)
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

	layout := ""
	variables := []actions.PageTypeVariable{}
	if from == nil {
		site, err := actions.Get(r, actor.Viewer(), siteID)
		if err != nil {
			return pagetypes.Error(r, err)
		}

		var invalid *web.Response
		layout, invalid = pagetypes.NormalizeLayout(form.Layout, site.Theme)
		if invalid != nil {
			return invalid
		}
		variables, invalid = pagetypes.NormalizeVariables(form.Variables)
		if invalid != nil {
			return invalid
		}
	}

	version, err := actions.CreatePageTypeVersion(
		r, actor, siteID, typeID, from, form.Name, form.Comment, layout, variables,
	)
	if err != nil {
		return pagetypes.Error(r, err)
	}

	if api.Face(r) {
		return web.Created(pagetypes.ToPageTypeVersion(version))
	}

	return web.Redirect(typeURL(siteID, typeID) + "?version=" + version.ID.String())
}

// Update saves a version in place. A stale revision is a conflict.
func Update(r *web.Request) *web.Response {
	siteID, typeID, actor, err := actorScope(r)
	if err != nil {
		return pagetypes.Error(r, err)
	}

	versionID, err := versionID(r)
	if err != nil {
		return api.NotFound(r, "no such page type version")
	}

	form, err := r.Validate[saveVersion]()
	if err != nil {
		return web.Fail(err)
	}

	site, err := actions.Get(r, actor.Viewer(), siteID)
	if err != nil {
		return pagetypes.Error(r, err)
	}

	layout, invalid := pagetypes.NormalizeLayout(form.Layout, site.Theme)
	if invalid != nil {
		return invalid
	}
	variables, invalid := pagetypes.NormalizeVariables(form.Variables)
	if invalid != nil {
		return invalid
	}

	version, err := actions.UpdatePageTypeVersion(
		r, actor, siteID, typeID, versionID,
		form.Name, form.Comment, layout, variables, form.Revision,
	)
	if err != nil {
		return pagetypes.Error(r, err)
	}

	if api.Face(r) {
		return web.JSON(pagetypes.ToPageTypeVersion(version))
	}

	return web.Redirect(typeURL(siteID, typeID) + "?version=" + version.ID.String())
}

// Destroy deletes a version that is neither active nor pinned by a page.
func Destroy(r *web.Request) *web.Response {
	siteID, typeID, actor, err := actorScope(r)
	if err != nil {
		return pagetypes.Error(r, err)
	}

	versionID, err := versionID(r)
	if err != nil {
		return api.NotFound(r, "no such page type version")
	}

	if err := actions.DeletePageTypeVersion(r, actor, siteID, typeID, versionID); err != nil {
		return pagetypes.Error(r, err)
	}

	if api.Face(r) {
		return web.NoContent()
	}

	return web.Redirect(typeURL(siteID, typeID))
}

// Publish makes a version active. Force also clears every per-page pin.
func Publish(r *web.Request) *web.Response {
	siteID, typeID, actor, err := actorScope(r)
	if err != nil {
		return pagetypes.Error(r, err)
	}

	versionID, err := versionID(r)
	if err != nil {
		return api.NotFound(r, "no such page type version")
	}

	form, err := r.Bind[publishForm]()
	if err != nil {
		return web.Fail(err)
	}

	found, err := actions.PublishPageTypeVersion(
		r, actor, siteID, typeID, versionID, form.Force,
	)
	if err != nil {
		return pagetypes.Error(r, err)
	}

	if api.Face(r) {
		return web.JSON(pagetypes.ToPageType(found))
	}

	return web.Redirect(typeURL(siteID, typeID))
}

func scope(r *web.Request) (uuid.UUID, uuid.UUID, actions.Viewer, error) {
	siteID, typeID, actor, err := actorScope(r)

	return siteID, typeID, actor.Viewer(), err
}

func actorScope(r *web.Request) (uuid.UUID, uuid.UUID, actions.Actor, error) {
	siteID, err := uuid.Parse(r.PathValue("site"))
	if err != nil {
		return uuid.Nil(), uuid.Nil(), actions.Actor{}, actions.ErrSiteNotFound
	}
	typeID, err := uuid.Parse(r.PathValue("type"))
	if err != nil {
		return uuid.Nil(), uuid.Nil(), actions.Actor{}, actions.ErrPageTypeNotFound
	}

	user := models.CurrentUser(r)
	if user == nil {
		return uuid.Nil(), uuid.Nil(), actions.Actor{}, actions.ErrPageTypeNotFound
	}

	workspace, err := models.Can(r, models.PermissionSiteManage)
	if err != nil {
		return uuid.Nil(), uuid.Nil(), actions.Actor{}, err
	}

	return siteID, typeID, actions.Actor{
		UserID:    user.ID,
		Workspace: workspace,
		Kind:      actions.ActorHuman,
	}, nil
}

func versionID(r *web.Request) (uuid.UUID, error) {
	return uuid.Parse(r.PathValue("version"))
}

func typeURL(siteID, typeID uuid.UUID) string {
	return "/sites/" + siteID.String() + "/page-types/" + typeID.String()
}
