// Package public serves the published pages of a site host and keeps the admin
// panel off every other host.
package public

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/web"

	"github.com/igorkrosh/root-cms/backend/actions"
	"github.com/igorkrosh/root-cms/backend/support/layouts"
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

	layout, ok := layouts.Lookup(page.Layout)
	if !ok {
		layout, _ = layouts.Lookup("base")
	}

	return web.View(layout.View, page).
		WithHeader("Cache-Control", "public, max-age=0, must-revalidate")
}

func notFound() *web.Response {
	return web.View("public.not_found", nil).
		WithStatus(http.StatusNotFound).
		WithHeader("Cache-Control", "no-store")
}
