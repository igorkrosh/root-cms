package themes

import (
	"io/fs"
	"testing"
	"testing/fstest"
)

func TestBuiltinThemeProvidesBase(t *testing.T) {
	entry := resolve(current(), "default")
	if entry.name != "default" {
		t.Fatalf("default theme = %q, want default", entry.name)
	}
	if !LayoutExists("default", "base") {
		t.Fatal("the built-in theme must provide base")
	}
}

func TestExtensionThemesAddLayoutsAndShadowBuiltinNames(t *testing.T) {
	extensions := fstest.MapFS{
		"corporate/layouts/base.html":    {Data: []byte("<main>corporate base</main>")},
		"corporate/layouts/landing.html": {Data: []byte("{{/* title: Landing page */}}<main>landing</main>")},
		"corporate/layouts/_nav.html":    {Data: []byte("<nav>")},
		"bad_name/layouts/base.html":     {Data: []byte("ignored")},
		"incomplete/layouts/page.html":   {Data: []byte("ignored")},
		"default/layouts/base.html":      {Data: []byte("<main>overridden default</main>")},
	}

	entries := collect(extensions)
	restore := install(entries)
	defer restore()

	corporate, ok := entries["corporate"]
	if !ok {
		t.Fatal("the corporate theme is missing")
	}
	if corporate.namespace != "themes_corporate" {
		t.Fatalf("namespace = %q, want themes_corporate", corporate.namespace)
	}
	if corporate.title != "Corporate" {
		t.Fatalf("title = %q, want Corporate", corporate.title)
	}
	if _, ok := entries["bad_name"]; ok {
		t.Fatal("a theme name with an underscore must be ignored")
	}
	if _, ok := entries["incomplete"]; ok {
		t.Fatal("a theme without a base layout must be ignored")
	}

	landing := Layouts("corporate")
	if landing.Total != 2 {
		t.Fatalf("corporate layouts = %+v, want base and landing", landing.Items)
	}
	if landing.Items[1].Title != "Landing page" {
		t.Fatalf("landing title = %q, want Landing page", landing.Items[1].Title)
	}
	if View("default", "base") != "themes_default::layouts.base" {
		t.Fatalf("default base view = %q", View("default", "base"))
	}
}

func TestLayoutsAndViewFallBack(t *testing.T) {
	entries := collect(fstest.MapFS{
		"corporate/layouts/base.html":    {Data: []byte("<main>base</main>")},
		"corporate/layouts/landing.html": {Data: []byte("<main>landing</main>")},
	})
	restore := install(entries)
	defer restore()

	if View("corporate", "landing") != "themes_corporate::layouts.landing" {
		t.Fatalf("corporate landing view = %q", View("corporate", "landing"))
	}
	if View("corporate", "missing") != "themes_corporate::layouts.base" {
		t.Fatalf("missing layout must fall back to the theme base, got %q", View("corporate", "missing"))
	}
	if View("gone", "landing") != "themes_default::layouts.base" {
		t.Fatalf("missing theme must fall back to default base, got %q", View("gone", "landing"))
	}
	if LayoutExists("corporate", "missing") {
		t.Fatal("a missing layout must not validate against the theme")
	}
	if got := Layouts("gone"); got.Total != 1 || got.Items[0].Name != "base" {
		t.Fatalf("layouts of a missing theme = %+v, want the default layouts", got.Items)
	}
}

func TestPublicFilesExposeOnlyThemeAssets(t *testing.T) {
	files := newPublicFiles(map[string]themeEntry{
		"corporate": {files: fstest.MapFS{
			"public/theme.css": {Data: []byte("body{}")},
		}},
	})

	if data, err := fs.ReadFile(files, "corporate/theme.css"); err != nil || string(data) != "body{}" {
		t.Fatalf("theme asset = %q, %v; want body{}", data, err)
	}
	if _, err := fs.ReadFile(files, "corporate/nav.html"); err == nil {
		t.Fatal("a source view must not be served as a theme asset")
	}
}

func install(entries map[string]themeEntry) func() {
	mu.Lock()
	previous := installed
	installed = entries
	mu.Unlock()

	return func() {
		mu.Lock()
		installed = previous
		mu.Unlock()
	}
}
