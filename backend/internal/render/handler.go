// Package render turns the published version of a page into public HTML.
package render

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/google/uuid"

	"root-cms/internal/content"
	"root-cms/internal/page"
	"root-cms/internal/shared/preview"
	"root-cms/internal/site"
	"root-cms/theme"
	"root-cms/theme/component"
	"root-cms/theme/layouts"
)

// SiteResolver resolves a request host to its site.
type SiteResolver interface {
	ByHost(ctx context.Context, host string) (site.Site, error)
}

// PageReader answers with the version the published pointer selects and, for a
// signed preview, with one explicit version.
type PageReader interface {
	PublishedByPath(ctx context.Context, siteID uuid.UUID, path string) (page.PublishedPage, error)
	PreviewContent(ctx context.Context, siteID, pageID, versionID uuid.UUID) (page.Content, error)
}

// PatternReader resolves the immutable pattern versions pinned by blocks.
type PatternReader interface {
	BlocksByVersionIDs(ctx context.Context, siteID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID][]page.Block, error)
}

// Handler is the public page renderer. It never reads a version except through
// the published pointer or a verified preview token.
type Handler struct {
	Sites    SiteResolver
	Pages    PageReader
	Patterns PatternReader
	Preview  *preview.Signer
}

// ServeHTTP resolves the host and the path, then renders the published page.
// An unknown host or a path without a published version is a 404 before any
// content is rendered.
func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/assets/theme.css" {
		serveAsset(w, r)
		return
	}

	if strings.HasPrefix(r.URL.Path, "/_preview/") {
		h.servePreview(w, r)
		return
	}

	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeError(w, r, http.StatusMethodNotAllowed, "Method not allowed", "This page answers GET and HEAD only.")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	resolved, err := h.Sites.ByHost(ctx, r.Host)
	switch {
	case errors.Is(err, site.ErrNotFound):
		writeError(w, r, http.StatusNotFound, "Page not found", "There is no site on this host.")
		return
	case err != nil:
		writeError(w, r, http.StatusServiceUnavailable, "Page unavailable", "The site could not be loaded. Try again later.")
		return
	}

	path, err := page.NormalizePath(r.URL.Path)
	if err != nil {
		writeError(w, r, http.StatusNotFound, "Page not found", "This page does not exist.")
		return
	}

	published, err := h.Pages.PublishedByPath(ctx, resolved.ID, path)
	switch {
	case errors.Is(err, page.ErrNotFound):
		writeError(w, r, http.StatusNotFound, "Page not found", "This page does not exist.")
		return
	case err != nil:
		writeError(w, r, http.StatusServiceUnavailable, "Page unavailable", "The page could not be loaded. Try again later.")
		return
	}

	content := published.Version.Content()
	meta := component.Meta{
		Title:       documentTitle(resolved.Name, content),
		Description: content.SEO.Description,
		Canonical:   canonicalURL(r, resolved.Host, published.Path),
		SiteName:    resolved.Name,
	}

	blocks, err := h.expandPatterns(ctx, resolved.ID, content.Blocks)
	if err != nil {
		writeError(w, r, http.StatusServiceUnavailable, "Page unavailable", "The page could not be loaded. Try again later.")
		return
	}

	body := Blocks(blockComponents(blocks))

	var rendered bytes.Buffer
	if err := layouts.Base(meta, body).Render(ctx, &rendered); err != nil {
		writeError(w, r, http.StatusInternalServerError, "Page unavailable", "The page could not be rendered.")
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=0, must-revalidate")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
	w.WriteHeader(http.StatusOK)

	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(rendered.Bytes())
}

func blockComponents(blocks []page.Block) []templ.Component {
	components := make([]templ.Component, 0, len(blocks))
	for _, block := range blocks {
		rendered, err := theme.Render(block.Type, block.Props)
		if err != nil {
			// Versions are validated on write; a bad row is skipped rather than
			// breaking the whole page.
			continue
		}
		components = append(components, rendered)
	}

	return components
}

// expandPatterns replaces every pinned pattern block with the blocks of that
// immutable pattern version. A missing version is skipped, consistent with an
// unknown component: one broken reference must not take the page down.
func (h Handler) expandPatterns(ctx context.Context, siteID uuid.UUID, blocks []page.Block) ([]page.Block, error) {
	if h.Patterns == nil {
		return blocks, nil
	}

	ids := make([]uuid.UUID, 0, len(blocks))
	seen := make(map[uuid.UUID]bool, len(blocks))
	for _, block := range blocks {
		if block.Type != content.PatternType {
			continue
		}
		id, ok := patternVersionID(block.Props)
		if !ok || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return blocks, nil
	}

	versions, err := h.Patterns.BlocksByVersionIDs(ctx, siteID, ids)
	if err != nil {
		return nil, err
	}

	expanded := make([]page.Block, 0, len(blocks))
	for _, block := range blocks {
		if block.Type != content.PatternType {
			expanded = append(expanded, block)
			continue
		}
		id, ok := patternVersionID(block.Props)
		if !ok {
			continue
		}
		resolved, ok := versions[id]
		if !ok {
			continue
		}
		expanded = append(expanded, resolved...)
	}

	return expanded, nil
}

func patternVersionID(props map[string]any) (uuid.UUID, bool) {
	raw, ok := props["pattern_version_id"].(string)
	if !ok {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, false
	}
	return id, true
}

func documentTitle(siteName string, content page.Content) string {
	title := content.SEO.Title
	if title == "" {
		title = content.Title
	}
	if siteName == "" || title == siteName {
		return title
	}

	return fmt.Sprintf("%s · %s", title, siteName)
}

func canonicalURL(r *http.Request, host, path string) string {
	scheme := "https"
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		scheme = proto
	} else if r.TLS == nil {
		scheme = "http"
	}

	if host == "" {
		host = r.Host
	}
	if path == "" {
		path = "/"
	}

	return scheme + "://" + host + path
}

func (h Handler) servePreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeError(w, r, http.StatusMethodNotAllowed, "Method not allowed", "This page answers GET and HEAD only.")
		return
	}

	token := strings.TrimPrefix(r.URL.Path, "/_preview/")
	if token == "" || h.Preview == nil {
		writeError(w, r, http.StatusNotFound, "Preview not found", "This preview link is invalid or has expired.")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	resolved, err := h.Sites.ByHost(ctx, r.Host)
	switch {
	case errors.Is(err, site.ErrNotFound):
		writeError(w, r, http.StatusNotFound, "Preview not found", "This preview link is invalid or has expired.")
		return
	case err != nil:
		writeError(w, r, http.StatusServiceUnavailable, "Preview unavailable", "The preview could not be loaded. Try again later.")
		return
	}

	claims, err := h.Preview.Verify(token)
	if err != nil || claims.SiteID != resolved.ID {
		writeError(w, r, http.StatusNotFound, "Preview not found", "This preview link is invalid or has expired.")
		return
	}

	content, err := h.Pages.PreviewContent(ctx, resolved.ID, claims.PageID, claims.VersionID)
	switch {
	case errors.Is(err, page.ErrNotFound):
		writeError(w, r, http.StatusNotFound, "Preview not found", "This page or version no longer exists.")
		return
	case err != nil:
		writeError(w, r, http.StatusServiceUnavailable, "Preview unavailable", "The preview could not be loaded. Try again later.")
		return
	}

	meta := component.Meta{
		Title:       documentTitle(resolved.Name, content),
		Description: content.SEO.Description,
		SiteName:    resolved.Name,
		NoIndex:     true,
	}
	blocks, err := h.expandPatterns(ctx, resolved.ID, content.Blocks)
	if err != nil {
		writeError(w, r, http.StatusServiceUnavailable, "Preview unavailable", "The preview could not be loaded. Try again later.")
		return
	}

	body := Blocks(blockComponents(blocks))

	var rendered bytes.Buffer
	if err := layouts.Base(meta, body).Render(ctx, &rendered); err != nil {
		writeError(w, r, http.StatusInternalServerError, "Preview unavailable", "The preview could not be rendered.")
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)

	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(rendered.Bytes())
}

func serveAsset(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)

	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(theme.CSS)
}

func writeError(w http.ResponseWriter, r *http.Request, status int, title, message string) {
	var rendered bytes.Buffer
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	// A layout failure must still produce a response.
	if err := layouts.ErrorPage(http.StatusText(status), title, message).Render(ctx, &rendered); err != nil {
		http.Error(w, title, status)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Robots-Tag", "noindex")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)

	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(rendered.Bytes())
}
