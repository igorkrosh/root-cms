package feature_test

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/laraveltest"

	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/tests"
)

func TestAClientThemeProvidesLayoutsAndAssets(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "themes", "corporate", "layouts", "base.html"), `<main>{{.Title}}</main>`)
	writeFile(t, filepath.Join(dir, "themes", "corporate", "layouts", "promo.html"), `<main class="promo">{{.Title}}</main>`)
	writeFile(t, filepath.Join(dir, "themes", "corporate", "public", "custom.css"), "body { color: red; }")

	client := tests.New(t, laraveltest.Env(map[string]string{"EXTENSIONS_DIR": dir}))
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	client.PatchJSON("/api/v1/sites/"+site, map[string]string{"theme": "corporate"}).
		AssertOK().
		AssertJSONPath("theme", "corporate")

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "Promo", "layout": "promo",
	}).AssertStatus(201).JSON[pageTypeJSON]()
	page, version := createPage(t, client, site, "/promo", "Promo page")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": created.ID,
	}).AssertOK()
	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/publish", map[string]string{
		"version_id": version,
	}).AssertOK()

	client.Get("https://site-a.localhost/promo").
		AssertOK().
		AssertSeeHTML(`<main class="promo">Promo page</main>`)
	client.Get("https://site-a.localhost/vendor/themes/corporate/custom.css").
		AssertOK().
		AssertSee("body { color: red; }")
	client.Get("https://site-a.localhost/vendor/extensions/custom.css").AssertStatus(404)
}

func TestTheEmbeddedFrontendAssetsAreServed(t *testing.T) {
	client := tests.New(t)

	client.Get("https://example.com/vendor/root-cms/manifest.json").
		AssertOK().
		AssertSee("resources/js/app.tsx")
	client.Get("https://example.com/favicon.ico").AssertOK()
}

func TestTheAdminPageLoadsEmbeddedAssetsWithoutAPublicDirectory(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_BASE_PATH": t.TempDir()}))

	client.Get("https://example.com/login").
		AssertOK().
		AssertSeeHTML(`src="https://example.com/vendor/root-cms/assets/app-`)
}

func writeFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}
