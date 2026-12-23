// Package public serves the published pages of a site host and keeps the admin
// panel off every other host.
package public

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"github.com/igorkrosh/root-cms/backend/actions"
	"github.com/igorkrosh/root-cms/backend/services"
	"github.com/igorkrosh/root-cms/backend/support/preview"
	"github.com/igorkrosh/root-cms/backend/support/themes"
)

// Dispatch runs before routing. The admin host and the API reach the panel;
// every other host is a public site, so a panel URL such as /login answers 404
// there instead of exposing the admin.
type Dispatch struct {
	AdminHost string
}

func (d Dispatch) Handle(r *web.Request, next web.Next) *web.Response {
	if d.AdminHost == "" {
		return next(r)
	}

	path := r.URL.Path
	if path == "/up" || path == "/api" || strings.HasPrefix(path, "/api/") ||
		path == "/storage" || strings.HasPrefix(path, "/storage/") ||
		strings.HasPrefix(path, "/vendor/") {
		return next(r)
	}

	if host, ok := actions.NormalizeHost(r.Host); ok && host == d.AdminHost {
		return next(r)
	}

	return Page(r)
}

// Page renders the published version at the request path. Only a host in
// site_domains and a published page answer; everything else is 404.
func Page(r *web.Request) *web.Response {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return web.Abort(http.StatusMethodNotAllowed).WithHeader("Allow", "GET, HEAD")
	}

	if strings.HasPrefix(r.URL.Path, "/_preview/") {
		return Preview(r)
	}

	host, ok := actions.NormalizeHost(r.Host)
	if !ok {
		return notFound()
	}

	site, err := actions.SiteByHost(r, host)
	if errors.Is(err, actions.ErrSiteNotFound) {
		return notFound()
	}
	if err != nil {
		return web.Fail(err)
	}

	path, err := actions.NormalizePath(r.URL.Path)
	if err != nil {
		return notFound()
	}

	page, err := actions.PublishedPageByPath(r, site.ID, path)
	if errors.Is(err, actions.ErrPageNotFound) {
		return notFound()
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.View(themes.View(site.Theme, page.Layout), page).
		WithHeader("Cache-Control", "public, max-age=0, must-revalidate")
}

// Preview renders a saved version addressed by a signed preview token on its
// own site host. Invalid, expired or foreign-site tokens are 404.
func Preview(r *web.Request) *web.Response {
	token := strings.TrimPrefix(r.URL.Path, "/_preview/")
	if token == "" || strings.Contains(token, "/") {
		return previewNotFound()
	}

	claims, err := preview.Verify(services.From(r).PreviewSecret, token, date.Now(r))
	if err != nil {
		return previewNotFound()
	}

	host, ok := actions.NormalizeHost(r.Host)
	if !ok {
		return previewNotFound()
	}

	site, err := actions.SiteByHost(r, host)
	if errors.Is(err, actions.ErrSiteNotFound) {
		return previewNotFound()
	}
	if err != nil {
		return web.Fail(err)
	}
	if site.ID != claims.SiteID {
		return previewNotFound()
	}

	page, err := actions.PreviewPageByVersion(r, site.ID, claims.PageID, claims.VersionID)
	if errors.Is(err, actions.ErrPageNotFound) {
		return previewNotFound()
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.View(themes.View(site.Theme, page.Layout), page).
		WithHeader("Cache-Control", "no-store").
		WithHeader("X-Robots-Tag", "noindex, nofollow").
		WithHeader("Referrer-Policy", "no-referrer")
}

func notFound() *web.Response {
	return web.View("public.not_found", nil).
		WithStatus(http.StatusNotFound).
		WithHeader("Cache-Control", "no-store")
}

func previewNotFound() *web.Response {
	return notFound().
		WithHeader("X-Robots-Tag", "noindex, nofollow").
		WithHeader("Referrer-Policy", "no-referrer")
}
