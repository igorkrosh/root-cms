package frontend

import (
	"strings"
	"testing"
)

func TestEmbeddedTagsLoadTheAppAndPageEntry(t *testing.T) {
	tags, err := renderTags(func(file string) string {
		return "/vendor/root-cms/" + file
	}, "resources/js/app.tsx", "resources/js/pages/Auth/Login.tsx")
	if err != nil {
		t.Fatal(err)
	}

	html := string(tags)
	if !strings.Contains(html, `<script type="module" src="/vendor/root-cms/assets/app-`) {
		t.Errorf("tags do not load the app entry: %s", html)
	}
	if !strings.Contains(html, `src="/vendor/root-cms/assets/Login-`) {
		t.Errorf("tags do not load the page entry: %s", html)
	}
	if !strings.Contains(html, `rel="stylesheet" href="/vendor/root-cms/assets/app-`) {
		t.Errorf("tags do not load the app stylesheet: %s", html)
	}
}

func TestEmbeddedTagsRejectAMissingEntry(t *testing.T) {
	_, err := renderTags(func(file string) string { return file }, "resources/js/missing.tsx")
	if err == nil || !strings.Contains(err.Error(), "embedded manifest") {
		t.Fatalf("err = %v, want a missing entry error", err)
	}
}
