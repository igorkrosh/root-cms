// Package render turns resolved content into public HTML.
package render

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"time"
)

// Pinger reports whether a dependency answers.
type Pinger interface {
	Ping(context.Context) error
}

// Placeholder is the stub public page used until real rendering exists.
type Placeholder struct {
	Database Pinger
	Cache    Pinger
}

// ServeHTTP writes the request host, path and dependency status.
func (p Placeholder) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")

	// The Host header is client-controlled: everything from the request is
	// escaped before it reaches the page.
	fmt.Fprintf(w, pageHTML,
		html.EscapeString(r.Host),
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

const pageHTML = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Root CMS backend</title></head>
<body>
<h1>Root CMS backend is running</h1>
<p>host: %s</p>
<p>path: %s</p>
<p>postgres: %s</p>
<p>redis: %s</p>
</body>
</html>
`
