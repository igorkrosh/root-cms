// Package layouts exposes the page layouts of a site's theme so an agent can
// pick one when it creates or edits a page type.
package layouts

import (
	"errors"
	"net/http"
	"uuid"

	"go.laravel.com/web"

	"github.com/igorkrosh/root-cms/backend/actions"
	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/support/api"
	pagelayouts "github.com/igorkrosh/root-cms/backend/support/themes"
)

// Index lists the layouts the site's theme provides.
func Index(r *web.Request) *web.Response {
	siteID, err := uuid.Parse(r.PathValue("site"))
	if err != nil {
		return api.NotFound(r, "no such site")
	}

	user := models.CurrentUser(r)
	if user == nil {
		return api.Fail(http.StatusUnauthorized, "unauthorized", "no valid session")
	}
	workspace, err := models.Can(r, models.PermissionSiteManage)
	if err != nil {
		return web.Fail(err)
	}

	site, err := actions.Get(r, actions.Viewer{UserID: user.ID, Workspace: workspace}, siteID)
	if errors.Is(err, actions.ErrSiteNotFound) {
		return api.NotFound(r, "no such site")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(pagelayouts.Layouts(site.Theme))
}
