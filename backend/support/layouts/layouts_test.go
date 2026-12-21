package layouts

import (
	"testing"
	"testing/fstest"
)

func TestDiscoverListsLayoutsAndSkipsPartials(t *testing.T) {
	fsys := fstest.MapFS{
		"layouts/base.html":         {Data: []byte("<!doctype html>")},
		"layouts/news.html":         {Data: []byte("{{/* title: Новость */}}\n<h1>News</h1>")},
		"layouts/landing-page.html": {Data: []byte("<h1>Landing</h1>")},
		"layouts/_header.html":      {Data: []byte("<header>")},
		"layouts/notes.txt":         {Data: []byte("not a view")},
		"layouts/nested/page.html":  {Data: []byte("not a layout")},
	}

	found := discover(fsys, "")
	want := []Layout{
		{Name: "base", Title: "Base", View: "layouts.base"},
		{Name: "landing-page", Title: "Landing Page", View: "layouts.landing-page"},
		{Name: "news", Title: "Новость", View: "layouts.news"},
	}

	if len(found) != len(want) {
		t.Fatalf("layouts = %+v, want %+v", found, want)
	}
	for i := range want {
		if found[i] != want[i] {
			t.Fatalf("layouts[%d] = %+v, want %+v", i, found[i], want[i])
		}
	}
}

func TestTheAppShipsTheBaseLayout(t *testing.T) {
	if !Exists("base") {
		t.Fatal("the app must ship the base layout")
	}
	if Exists("_header") {
		t.Fatal("a partial must not be a selectable layout")
	}
}
