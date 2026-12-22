package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/view"

	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/support/themes"
	"github.com/igorkrosh/root-cms/backend/tests"
)

func TestThePublicHostRendersAPublishedPage(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	detail := client.PostJSON("/api/v1/sites/"+site+"/pages", map[string]any{
		"path": "/about", "title": "About us",
		"seo": map[string]string{"title": "About", "description": "Who we are"},
	}).AssertStatus(201).JSON[pageDetailJSON]()
	version := firstVersionID(t, client, detail.Page.ID)

	client.Get("https://site-a.localhost/about").AssertStatus(404)

	client.PostJSON("/api/v1/sites/"+site+"/pages/"+detail.Page.ID+"/publish", map[string]string{
		"version_id": version,
	}).AssertOK()

	client.Get("https://site-a.localhost/about").
		AssertOK().
		AssertSeeHTML("<title>About</title>").
		AssertSeeHTML(`<meta name="description" content="Who we are">`).
		AssertSee("About us").
		AssertSee("Site A")
}

func TestHiddenPagesAreNotPublic(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	page, version := createPage(t, client, site, "/about", "About us")

	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/publish", map[string]string{
		"version_id": version,
	}).AssertOK()
	client.Get("https://site-a.localhost/about").AssertOK()

	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/hide", map[string]string{}).
		AssertOK()

	client.Get("https://site-a.localhost/about").AssertStatus(404)
}

func TestAPublishedPageRendersItsTypeVariables(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "News", "layout": "base",
		"variables": []map[string]string{
			{"key": "lead", "label": "Lead"},
			{"key": "body", "label": "Body"},
		},
	}).AssertStatus(201).JSON[pageTypeJSON]()

	page, version := createPage(t, client, site, "/news/hello", "Hello")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": created.ID,
	}).AssertOK()
	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title":    "Hello",
		"seo":      map[string]string{},
		"revision": 1,
		"variables": map[string]string{
			"lead": "First line",
			"body": "The rest",
		},
	}).AssertOK()
	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/publish", map[string]string{
		"version_id": version,
	}).AssertOK()

	client.Get("https://site-a.localhost/news/hello").
		AssertOK().
		AssertSee("Hello").
		AssertSee("Lead").
		AssertSee("First line").
		AssertSee("Body").
		AssertSee("The rest")
}

func TestAPageVersionWithoutAValueRendersTheVariableDefault(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "News", "layout": "base",
		"variables": []map[string]string{
			{"key": "lead", "label": "Lead", "default": "Default lead"},
		},
	}).AssertStatus(201).JSON[pageTypeJSON]()

	page, version := createPage(t, client, site, "/news/defaults", "Hello")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": created.ID,
	}).AssertOK()
	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/publish", map[string]string{
		"version_id": version,
	}).AssertOK()

	client.Get("https://site-a.localhost/news/defaults").AssertOK().AssertSee("Default lead")

	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Hello", "seo": map[string]string{}, "revision": 1,
		"variables": map[string]string{"lead": ""},
	}).AssertOK()

	client.Get("https://site-a.localhost/news/defaults").AssertOK().AssertDontSee("Default lead")
}

func TestEveryRegisteredLayoutViewExists(t *testing.T) {
	client := tests.New(t)

	for _, theme := range themes.Available().Items {
		for _, layout := range themes.Layouts(theme.Name).Items {
			if !view.Exists(client.Context(), layout.View) {
				t.Fatalf("theme %q layout %q names the missing view %q", theme.Name, layout.Name, layout.View)
			}
		}
	}
}

func TestAnotherHostAndPathAre404(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	createPage(t, client, site, "/about", "About us")

	client.Get("https://not-a-site.localhost/about").AssertStatus(404)
	client.Get("https://site-a.localhost/missing").AssertStatus(404)
}

func TestThePanelStaysOnTheAdminHost(t *testing.T) {
	client := tests.New(t)
	createSite(t, client, "Site A", "site-a.localhost")

	client.Get("https://example.com/sites").AssertRedirect("/login")
	client.Get("https://site-a.localhost/login").AssertStatus(404)

	// Caddy's TLS ask reaches the API on any host.
	client.Get("http://backend:8080/api/internal/tls/allow?secret=" + internalSecret +
		"&domain=site-a.localhost").AssertStatus(204)
}

func firstVersionID(t *testing.T, client *laraveltest.Client, pageID string) string {
	t.Helper()

	var id string
	if err := db.From(client.Context()).QueryRowContext(client.Context(),
		`SELECT id FROM page_versions WHERE page_id = $1 ORDER BY created_at LIMIT 1`,
		pageID).Scan(&id); err != nil {
		t.Fatalf("reading the first version: %v", err)
	}

	return id
}
