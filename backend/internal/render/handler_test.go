package render

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"root-cms/internal/site"
)

type fakePinger struct{ err error }

func (f fakePinger) Ping(context.Context) error { return f.err }

type fakeSites struct {
	site site.Site
	err  error
}

func (f fakeSites) ByHost(context.Context, string) (site.Site, error) {
	return f.site, f.err
}

func TestPlaceholderReportsSiteStatus(t *testing.T) {
	h := Placeholder{
		Database: fakePinger{},
		Cache:    fakePinger{err: errors.New("redis is down")},
		Sites: fakeSites{site: site.Site{
			ID:   uuid.New(),
			Name: "Site A",
			Host: "site-a.localhost",
		}},
	}

	req := httptest.NewRequest("GET", "/about", nil)
	req.Host = "site-a.localhost"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	body := rec.Body.String()
	if rec.Code != 200 {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	for _, want := range []string{
		"Site A",
		"host: site-a.localhost",
		"path: /about",
		"postgres: ok",
		"redis: down",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body does not contain %q", want)
		}
	}
}

func TestPlaceholderUnknownHostIsNotFound(t *testing.T) {
	h := Placeholder{
		Database: fakePinger{},
		Cache:    fakePinger{},
		Sites:    fakeSites{err: site.ErrNotFound},
	}

	req := httptest.NewRequest("GET", "/", nil)
	req.Host = "unknown.localhost"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != 404 {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestPlaceholderLookupFailureIsUnavailable(t *testing.T) {
	h := Placeholder{
		Database: fakePinger{},
		Cache:    fakePinger{},
		Sites:    fakeSites{err: errors.New("postgres is down")},
	}

	req := httptest.NewRequest("GET", "/", nil)
	req.Host = "site-a.localhost"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != 503 {
		t.Fatalf("status = %d, want 503", rec.Code)
	}
}

func TestPlaceholderEscapesSiteName(t *testing.T) {
	h := Placeholder{
		Database: fakePinger{},
		Cache:    fakePinger{},
		Sites: fakeSites{site: site.Site{
			ID:   uuid.New(),
			Name: `<script>alert(1)</script>`,
			Host: "site-a.localhost",
		}},
	}

	req := httptest.NewRequest("GET", "/", nil)
	req.Host = "site-a.localhost"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	body := rec.Body.String()
	if strings.Contains(body, "<script>") {
		t.Fatal("site name reached the page unescaped")
	}
	if !strings.Contains(body, "&lt;script&gt;") {
		t.Errorf("escaped site name missing from the page: %q", body)
	}
}
