package feature_test

import (
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/tests"
)

func TestTheAPIListsAndSetsThemes(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	client.GetJSON("/api/v1/themes").
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("items.0.name", "default")

	client.GetJSON("/api/v1/sites/"+site).
		AssertOK().
		AssertJSONPath("theme", "default")

	client.PatchJSON("/api/v1/sites/"+site, map[string]string{"theme": "missing"}).
		AssertStatus(400).
		AssertJSONPath("code", "invalid_request")
	client.AssertDatabaseHas("sites", db.Values{"id": site, "theme": "default"})

	client.PatchJSON("/api/v1/sites/"+site, map[string]string{"name": "Renamed"}).
		AssertOK().
		AssertJSONPath("name", "Renamed").
		AssertJSONPath("theme", "default")

	client.PatchJSON("/api/v1/sites/"+site, map[string]string{"theme": "default"}).
		AssertOK().
		AssertJSONPath("theme", "default")

	client.Get("/sites/"+site).
		AssertOK().
		AssertInertia("Sites/Show").
		AssertProp("site.theme", "default").
		AssertProp("themes.total", 1).
		AssertProp("themes.items.0.name", "default")
}

func TestLayoutsFollowTheSiteTheme(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "themes", "corporate", "layouts", "base.html"),
		`<main data-theme="corporate-base">{{.Title}}</main>`)
	writeFile(t, filepath.Join(dir, "themes", "corporate", "layouts", "landing.html"),
		`<main data-theme="corporate-landing">{{.Title}}</main>`)

	client := tests.New(t, laraveltest.Env(map[string]string{"EXTENSIONS_DIR": dir}))
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	client.GetJSON("/api/v1/sites/"+site+"/layouts").
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("items.0.name", "base")

	client.PatchJSON("/api/v1/sites/"+site, map[string]string{"theme": "corporate"}).
		AssertOK()

	client.GetJSON("/api/v1/sites/"+site+"/layouts").
		AssertOK().
		AssertJSONPath("total", 2).
		AssertJSONPath("items.1.name", "landing")

	client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "Unknown layout", "layout": "news",
	}).AssertStatus(422)

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "Landing", "layout": "landing",
	}).AssertStatus(201).JSON[pageTypeJSON]()
	page, version := createPage(t, client, site, "/landing", "Landing page")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": created.ID,
	}).AssertOK()
	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/publish", map[string]string{
		"version_id": version,
	}).AssertOK()

	client.Get("https://site-a.localhost/landing").
		AssertOK().
		AssertSeeHTML(`<main data-theme="corporate-landing">Landing page</main>`)

	client.PatchJSON("/api/v1/sites/"+site, map[string]string{"theme": "default"}).
		AssertOK()

	client.Get("https://site-a.localhost/landing").
		AssertOK().
		AssertDontSee("corporate-landing").
		AssertSeeHTML("<h1>Landing page</h1>")

	client.GetJSON("/api/v1/sites/"+site+"/page-types/"+created.ID).
		AssertOK().
		AssertJSONPath("layout", "landing")
}

func TestAPublishedPageFallsBackWhenItsThemeIsRemoved(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	page, version := createPage(t, client, site, "/about", "About us")
	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/publish", map[string]string{
		"version_id": version,
	}).AssertOK()

	client.Get("https://site-a.localhost/about").
		AssertOK().
		AssertSeeHTML("<h1>About us</h1>")

	if _, err := db.Exec(client.Context(),
		`UPDATE sites SET theme = 'gone' WHERE id = $1`, site); err != nil {
		t.Fatalf("setting an unavailable theme: %v", err)
	}

	client.Get("https://site-a.localhost/about").
		AssertOK().
		AssertSeeHTML("<h1>About us</h1>")
}

func TestTheDefaultThemeAssetsAreServed(t *testing.T) {
	client := tests.New(t)

	client.Get("https://site-a.localhost/vendor/themes/default/theme.css").
		AssertOK().
		AssertSee("font-family")
}
