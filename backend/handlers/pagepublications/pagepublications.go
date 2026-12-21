// Package pagepublications implements publishing and hiding a page. They are
// separate operations because each names exactly what it changes: publish
// rolls out a version, hide keeps the pointer and answers 404 publicly.
package pagepublications

import (
	"net/http"
	"uuid"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/igorkrosh/root-cms/backend/actions"
	"github.com/igorkrosh/root-cms/backend/handlers/pages"
	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/support/api"
)

type publishPage struct {
	VersionID string `json:"version_id"`
}

func (f *publishPage) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.VersionID, rule.Required),
	)
}

// Store rolls out one version at the public path.
func Store(r *web.Request) *web.Response {
	siteID, pageID, actor, err := actorScope(r)
	if err != nil {
		return pages.Error(r, err)
	}

	form, err := r.Validate[publishPage]()
	if err != nil {
		return web.Fail(err)
	}

	versionID, err := uuid.Parse(form.VersionID)
	if err != nil {
		if api.Face(r) {
			return api.Fail(http.StatusBadRequest, "invalid_request", "version_id is not a UUID")
		}
		return web.Invalid("version_id", "Choose a version to publish.")
	}

	page, err := actions.Publish(r, actor, siteID, pageID, versionID)
	if err != nil {
		return pages.Error(r, err)
	}

	if api.Face(r) {
		return web.JSON(pages.ToPage(page))
	}

	return web.Redirect(pageURL(siteID, pageID))
}

// Destroy hides a published page and keeps the version it rolls out.
func Destroy(r *web.Request) *web.Response {
	siteID, pageID, actor, err := actorScope(r)
	if err != nil {
		return pages.Error(r, err)
	}

	page, err := actions.Hide(r, actor, siteID, pageID)
	if err != nil {
		return pages.Error(r, err)
	}

	if api.Face(r) {
		return web.JSON(pages.ToPage(page))
	}

	return web.Redirect(pageURL(siteID, pageID))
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

func pageURL(siteID, pageID uuid.UUID) string {
	return "/sites/" + siteID.String() + "/pages/" + pageID.String()
}
