// Package render turns resolved content into public HTML.
package render

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"time"

	"root-cms/internal/site"
)

// Pinger reports whether a dependency answers.
type Pinger interface {
	Ping(context.Context) error
}

// SiteResolver resolves a request host to its site.
type SiteResolver interface {
	ByHost(ctx context.Context, host string) (site.Site, error)
}

// Placeholder is the stub public page used until real rendering exists.
type Placeholder struct {
	Database Pinger
	Cache    Pinger
	Sites    SiteResolver
}

// ServeHTTP resolves the host and writes the site status. An unknown host is a
// 404 before any site data is loaded.
func (p Placeholder) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	resolved, err := p.Sites.ByHost(ctx, r.Host)
	switch {
	case errors.Is(err, site.ErrNotFound):
		writeHTML(w, http.StatusNotFound, notFoundHTML)
		return
	case err != nil:
		writeHTML(w, http.StatusServiceUnavailable, unavailableHTML)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)

	// Everything from the request and the database is escaped before it reaches
	// the page.
	_, _ = fmt.Fprintf(w, pageHTML,
		html.EscapeString(resolved.Name),
		html.EscapeString(resolved.Name),
		html.EscapeString(resolved.Host),
		html.EscapeString(r.URL.Path),
		status(ctx, p.Database),
		status(ctx, p.Cache),
	)
}

func status(ctx context.Context, p Pinger) string {
	if p == nil {
		return "disabled"
	}
	if err := p.Ping(ctx); err != nil {
		return "down"
	}
	return "ok"
}

func writeHTML(w http.ResponseWriter, code int, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_, _ = fmt.Fprint(w, body)
}

const pageHTML = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>%s</title></head>
<body>
<h1>%s</h1>
<p>host: %s</p>
<p>path: %s</p>
<p>postgres: %s</p>
<p>redis: %s</p>
</body>
</html>
`

const notFoundHTML = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Site not found</title></head>
<body><h1>No site on this host</h1></body>
</html>
`

const unavailableHTML = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Unavailable</title></head>
<body><h1>Site lookup failed</h1></body>
</html>
`
