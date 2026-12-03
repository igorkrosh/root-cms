package render

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"root-cms/internal/page"
	"root-cms/internal/shared/preview"
	"root-cms/internal/site"
)

type fakeSites struct {
	site site.Site
	err  error
}

func (f fakeSites) ByHost(context.Context, string) (site.Site, error) {
	return f.site, f.err
}

type fakePages struct {
	published  page.PublishedPage
	err        error
	content    page.Content
	contentErr error
}

func (f fakePages) PublishedByPath(context.Context, uuid.UUID, string) (page.PublishedPage, error) {
	return f.published, f.err
}

func (f fakePages) PreviewContent(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID) (page.Content, error) {
	return f.content, f.contentErr
}

func publishedPage(blocks []page.Block) page.PublishedPage {
	return page.PublishedPage{
		PageID: uuid.New(),
		SiteID: uuid.New(),
		Path:   "/about",
		Version: page.Version{
			Title:  "About us",
			SEO:    page.SEO{Description: "What we do"},
			Blocks: blocks,
		},
	}
}

func TestRendersPublishedBlocks(t *testing.T) {
	h := Handler{
		Sites: fakeSites{site: site.Site{
			ID:   uuid.New(),
			Name: "Site A",
			Host: "site-a.localhost",
		}},
		Pages: fakePages{published: publishedPage([]page.Block{
			{ID: "1", Type: "hero", Props: map[string]any{"heading": "Hello", "align": "center"}},
			{ID: "2", Type: "rich_text", Props: map[string]any{"html": "<p>Body</p>"}},
		})},
	}

	req := httptest.NewRequest("GET", "/about", nil)
	req.Host = "site-a.localhost"
	req.Header.Set("X-Forwarded-Proto", "https")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	body := rec.Body.String()
	for _, want := range []string{
		`<title>About us · Site A</title>`,
		`<meta name="description" content="What we do">`,
		`<link rel="canonical" href="https://site-a.localhost/about">`,
		`/assets/theme.css?v=`,
		`<h1 class="hero__heading">Hello</h1>`,
		`<div class="rich-text"><p>Body</p></div>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body does not contain %q", want)
		}
	}
}

func TestSanitizesRichTextOnRender(t *testing.T) {
	h := Handler{
		Sites: fakeSites{site: site.Site{ID: uuid.New(), Name: "Site A", Host: "site-a.localhost"}},
		Pages: fakePages{published: publishedPage([]page.Block{
			{ID: "1", Type: "rich_text", Props: map[string]any{
				"html": `<p onclick="alert(1)">ok</p><script>alert(1)</script>`,
			}},
		})},
	}

	req := httptest.NewRequest("GET", "/about", nil)
	req.Host = "site-a.localhost"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	body := rec.Body.String()
	if strings.Contains(body, "<script>") || strings.Contains(body, "onclick") {
		t.Fatalf("unsafe markup reached the page: %q", body)
	}
	if !strings.Contains(body, "<p>ok</p>") {
		t.Errorf("safe markup is missing: %q", body)
	}
}

func TestUnknownHostIsNotFound(t *testing.T) {
	h := Handler{Sites: fakeSites{err: site.ErrNotFound}, Pages: fakePages{}}

	req := httptest.NewRequest("GET", "/", nil)
	req.Host = "unknown.localhost"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != 404 {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestUnpublishedPageIsNotFound(t *testing.T) {
	h := Handler{
		Sites: fakeSites{site: site.Site{ID: uuid.New(), Name: "Site A", Host: "site-a.localhost"}},
		Pages: fakePages{err: page.ErrNotFound},
	}

	req := httptest.NewRequest("GET", "/about", nil)
	req.Host = "site-a.localhost"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != 404 {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestPageLookupFailureIsUnavailable(t *testing.T) {
	h := Handler{
		Sites: fakeSites{site: site.Site{ID: uuid.New(), Name: "Site A", Host: "site-a.localhost"}},
		Pages: fakePages{err: errors.New("postgres is down")},
	}

	req := httptest.NewRequest("GET", "/", nil)
	req.Host = "site-a.localhost"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != 503 {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}

func TestEscapesSiteName(t *testing.T) {
	h := Handler{
		Sites: fakeSites{site: site.Site{
			ID:   uuid.New(),
			Name: `<script>alert(1)</script>`,
			Host: "site-a.localhost",
		}},
		Pages: fakePages{published: publishedPage(nil)},
	}

	req := httptest.NewRequest("GET", "/about", nil)
	req.Host = "site-a.localhost"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	body := rec.Body.String()
	if strings.Contains(body, "<script>alert(1)</script>") {
		t.Fatal("site name reached the page unescaped")
	}
	if !strings.Contains(body, "&lt;script&gt;") {
		t.Errorf("escaped site name missing from the page: %q", body)
	}
}

func TestPreviewRendersDraft(t *testing.T) {
	siteID := uuid.New()
	pageID := uuid.New()
	draftID := uuid.New()
	signer := preview.NewSigner("0123456789abcdef0123456789abcdef", time.Minute)
	token, _ := signer.Sign(siteID, pageID, draftID, uuid.Nil)

	h := Handler{
		Sites:   fakeSites{site: site.Site{ID: siteID, Name: "Site A", Host: "site-a.localhost"}},
		Pages:   fakePages{content: page.Content{Title: "Draft", Blocks: []page.Block{{ID: "1", Type: "hero", Props: map[string]any{"heading": "Preview"}}}}},
		Preview: signer,
	}

	req := httptest.NewRequest("GET", "/_preview/"+token, nil)
	req.Host = "site-a.localhost"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	if got := rec.Header().Get("X-Robots-Tag"); got != "noindex, nofollow" {
		t.Errorf("X-Robots-Tag = %q", got)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `<meta name="robots" content="noindex, nofollow">`) {
		t.Error("preview body is missing the robots meta tag")
	}
	if !strings.Contains(body, `<h1 class="hero__heading">Preview</h1>`) {
		t.Error("preview body is missing the draft block")
	}
}

func TestPreviewRejectsWrongSite(t *testing.T) {
	signer := preview.NewSigner("0123456789abcdef0123456789abcdef", time.Minute)
	token, _ := signer.Sign(uuid.New(), uuid.New(), uuid.New(), uuid.Nil)

	h := Handler{
		Sites:   fakeSites{site: site.Site{ID: uuid.New(), Name: "Site A", Host: "site-a.localhost"}},
		Pages:   fakePages{},
		Preview: signer,
	}

	req := httptest.NewRequest("GET", "/_preview/"+token, nil)
	req.Host = "site-a.localhost"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != 404 {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestPreviewRejectsExpiredAndTamperedTokens(t *testing.T) {
	siteID := uuid.New()
	expired := preview.NewSigner("0123456789abcdef0123456789abcdef", -time.Minute)
	token, _ := expired.Sign(siteID, uuid.New(), uuid.New(), uuid.Nil)

	h := Handler{
		Sites:   fakeSites{site: site.Site{ID: siteID, Name: "Site A", Host: "site-a.localhost"}},
		Pages:   fakePages{},
		Preview: preview.NewSigner("0123456789abcdef0123456789abcdef", time.Minute),
	}

	for _, value := range []string{token, token + "x"} {
		req := httptest.NewRequest("GET", "/_preview/"+value, nil)
		req.Host = "site-a.localhost"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != 404 {
			t.Errorf("token %q: status = %d, want 404", value, rec.Code)
		}
	}
}

func TestThemeStylesheetThroughGinNoRoute(t *testing.T) {
	// Gin sets 404 before NoRoute runs; the asset handler must override it.
	router := gin.New()
	router.NoRoute(func(c *gin.Context) {
		Handler{}.ServeHTTP(c.Writer, c.Request)
	})

	req := httptest.NewRequest("GET", "/assets/theme.css", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), ".hero") {
		t.Error("stylesheet body is missing")
	}
}

func TestServesThemeStylesheet(t *testing.T) {
	h := Handler{}

	req := httptest.NewRequest("GET", "/assets/theme.css", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != 200 {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/css") {
		t.Errorf("content type = %q, want text/css", got)
	}
	if !strings.Contains(rec.Body.String(), ".hero") {
		t.Error("stylesheet body does not look like the theme")
	}
}
