// Package pagepreviews creates signed links that render one saved page version
// on the site host without publishing it.
package pagepreviews

import (
	"net/http"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/igorkrosh/root-cms/backend/actions"
	"github.com/igorkrosh/root-cms/backend/handlers/pages"
	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/services"
	"github.com/igorkrosh/root-cms/backend/support/api"
	"github.com/igorkrosh/root-cms/backend/support/preview"
)

type createPreview struct {
	VersionID string `json:"version_id"`
}

func (f *createPreview) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.VersionID, rule.Required),
	)
}

// Link is the API shape of a preview link.
type Link struct {
	URL       string    `json:"url"`
	Path      string    `json:"path"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Store creates a short-lived signed preview link for one version.
func Store(r *web.Request) *web.Response {
	siteID, err := uuid.Parse(r.PathValue("site"))
	if err != nil {
		return api.NotFound(r, "no such site")
	}
	pageID, err := uuid.Parse(r.PathValue("page"))
	if err != nil {
		return api.NotFound(r, "no such page")
	}

	user := models.CurrentUser(r)
	if user == nil {
		return api.Fail(http.StatusUnauthorized, "unauthorized", "no valid session")
	}
	workspace, err := models.Can(r, models.PermissionSiteManage)
	if err != nil {
		return web.Fail(err)
	}
	viewer := actions.Viewer{UserID: user.ID, Workspace: workspace}

	form, err := r.Validate[createPreview]()
	if err != nil {
		return web.Fail(err)
	}

	versionID, err := uuid.Parse(form.VersionID)
	if err != nil {
		return api.Fail(http.StatusBadRequest, "invalid_request", "version_id is not a UUID")
	}

	if _, err := actions.GetVersion(r, viewer, siteID, pageID, versionID); err != nil {
		return pages.Error(r, err)
	}

	site, err := actions.Get(r, viewer, siteID)
	if err != nil {
		return pages.Error(r, err)
	}

	ttl, err := actions.PreviewTTL(r)
	if err != nil {
		return web.Fail(err)
	}

	expiresAt := date.Now(r).Add(ttl).UTC()
	token, err := preview.Sign(services.From(r).PreviewSecret, preview.Claims{
		SiteID:    siteID,
		PageID:    pageID,
		VersionID: versionID,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return web.Fail(err)
	}

	path := "/_preview/" + token

	return web.JSON(Link{
		URL:       "https://" + site.Host + path,
		Path:      path,
		ExpiresAt: expiresAt,
	})
}
