package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/tests"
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
