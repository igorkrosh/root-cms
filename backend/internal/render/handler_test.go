package render

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakePinger struct{ err error }

func (f fakePinger) Ping(context.Context) error { return f.err }

func TestPlaceholderReportsStatus(t *testing.T) {
	h := Placeholder{
		Database: fakePinger{},
		Cache:    fakePinger{err: errors.New("redis is down")},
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

func TestPlaceholderEscapesHost(t *testing.T) {
	h := Placeholder{Database: fakePinger{}, Cache: fakePinger{}}

	req := httptest.NewRequest("GET", "/", nil)
	req.Host = `<script>alert(1)</script>`
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	body := rec.Body.String()
	if strings.Contains(body, "<script>") {
		t.Fatal("Host header reached the page unescaped")
	}
	if !strings.Contains(body, "&lt;script&gt;") {
		t.Errorf("escaped Host missing from the page: %q", body)
	}
}
