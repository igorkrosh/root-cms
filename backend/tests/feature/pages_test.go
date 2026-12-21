package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/tests"
)

type pageJSON struct {
	ID     string `json:"id"`
	Path   string `json:"path"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

type versionJSON struct {
	ID        string            `json:"id"`
	PageID    string            `json:"page_id"`
	Title     string            `json:"title"`
	Name      string            `json:"name"`
	Comment   string            `json:"comment"`
	Revision  int64             `json:"revision"`
	Variables map[string]string `json:"variables"`
	SEO       struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	} `json:"seo"`
	ForkedFromVersionID *string `json:"forked_from_version_id"`
}

type pageDetailJSON struct {
	Page             pageJSON     `json:"page"`
	PublishedVersion *versionJSON `json:"published_version"`
}

func TestAGuestCannotSeePages(t *testing.T) {
	client := tests.New(t)
	site := createSite(t, client, "Site A", "site-a.localhost")

	client.Get("/sites/" + site + "/pages").AssertRedirect("/login")
	client.GetJSON("/api/v1/sites/" + site + "/pages").AssertStatus(401)
}

func TestAnAdminCreatesAPageAndItsFirstVersion(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	client.Post("/sites/"+site+"/pages", url.Values{
		"path":  {"/About/"},
		"title": {"About us"},
	}).AssertRedirectContains("/pages/")

	client.AssertDatabaseHas("pages", db.Values{"site_id": site, "path": "/about", "status": "draft"})
	client.AssertDatabaseHas("page_versions", db.Values{"title": "About us", "actor_kind": "human"})

	client.Get("/sites/"+site+"/pages").
		AssertOK().
		AssertInertia("Pages/Index").
		AssertProp("pages.total", 1).
		AssertProp("pages.items.0.path", "/about").
		AssertProp("pages.items.0.title", "About us").
		AssertProp("canWrite", true)
}

func TestTheAPIAnswersAPageAndItsVersions(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	created := client.PostJSON("/api/v1/sites/"+site+"/pages", map[string]any{
		"path":  "/about",
		"title": "About us",
		"seo":   map[string]string{"title": "About", "description": "Who we are"},
	}).AssertStatus(201).JSON[pageDetailJSON]()

	client.GetJSON("/api/v1/sites/"+site+"/pages/"+created.Page.ID).
		AssertOK().
		AssertJSONPath("page.path", "/about").
		AssertJSONPath("page.title", "About us")

	versions := client.GetJSON("/api/v1/sites/"+site+"/pages/"+created.Page.ID+"/versions").
		AssertOK().
		AssertJSONPath("total", 1).
		JSON[struct {
		Items []versionJSON `json:"items"`
	}]()
	if len(versions.Items) != 1 || versions.Items[0].SEO.Title != "About" {
		t.Fatalf("versions = %+v, want one with the SEO title", versions.Items)
	}
}

func TestAPathIsNormalizedAndUnique(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	client.PostJSON("/api/v1/sites/"+site+"/pages", map[string]string{
		"path": "/About/", "title": "About us",
	}).AssertStatus(201).AssertJSONPath("page.path", "/about")

	client.PostJSON("/api/v1/sites/"+site+"/pages", map[string]string{
		"path": "/ABOUT", "title": "Again",
	}).AssertStatus(409).AssertJSONPath("code", "path_taken")

	client.From("/sites/"+site+"/pages").Post("/sites/"+site+"/pages", url.Values{
		"path":  {"/about"},
		"title": {"Again"},
	}).AssertRedirectBackWithErrors("path")

	client.PostJSON("/api/v1/sites/"+site+"/pages", map[string]string{
		"path": "/api", "title": "Reserved",
	}).AssertStatus(400)
}

func TestAVersionIsSavedAndConflictsOnAStaleRevision(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	page, version := createPage(t, client, site, "/about", "About us")

	saved := client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title":    "About the team",
		"seo":      map[string]string{"title": "Team", "description": ""},
		"name":     "Rework",
		"comment":  "Tightened the intro",
		"revision": 1,
	}).AssertOK().AssertJSONPath("revision", 2).JSON[versionJSON]()
	if saved.Title != "About the team" || saved.Name != "Rework" || saved.Comment != "Tightened the intro" {
		t.Fatalf("saved = %+v", saved)
	}

	fork := client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions", map[string]any{
		"from_version_id": version,
	}).AssertStatus(201).JSON[versionJSON]()
	if fork.Comment != "" {
		t.Fatalf("fork comment = %q, want it not copied", fork.Comment)
	}
	client.AssertDatabaseHas("page_versions", db.Values{"id": version, "comment": "Tightened the intro"})

	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Stale", "seo": map[string]string{}, "revision": 1,
	}).AssertStatus(409).AssertJSONPath("code", "version_conflict")

	client.From("/sites/"+site+"/pages/"+page).
		Put("/sites/"+site+"/pages/"+page+"/versions/"+version, url.Values{
			"title": {"Stale"}, "revision": {"1"},
		}).AssertRedirectBackWithErrors("revision")
}

func TestAVersionCanBeForked(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	page, version := createPage(t, client, site, "/about", "About us")

	fork := client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions", map[string]any{
		"from_version_id": version,
	}).AssertStatus(201).JSON[versionJSON]()

	if fork.ID == version {
		t.Fatal("a fork must be a new version")
	}
	if fork.Title != "About us" || fork.ForkedFromVersionID == nil || *fork.ForkedFromVersionID != version {
		t.Fatalf("fork = %+v", fork)
	}
}

func TestPublishingAndHidingKeepTheVersion(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	page, version := createPage(t, client, site, "/about", "About us")

	published := client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/publish", map[string]string{
		"version_id": version,
	}).AssertOK().JSON[pageJSON]()
	if published.Status != "published" {
		t.Fatalf("status = %q, want published", published.Status)
	}

	detail := client.GetJSON("/api/v1/sites/" + site + "/pages/" + page).AssertOK().JSON[pageDetailJSON]()
	if detail.PublishedVersion == nil || detail.PublishedVersion.ID != version {
		t.Fatalf("published version = %+v", detail.PublishedVersion)
	}

	hidden := client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/hide", map[string]string{}).
		AssertOK().
		JSON[pageJSON]()
	if hidden.Status != "hidden" {
		t.Fatalf("status = %q, want hidden", hidden.Status)
	}

	client.AssertDatabaseHas("pages", db.Values{
		"id":                   page,
		"status":               "hidden",
		"published_version_id": version,
	})
}

func TestThePublishedVersionCannotBeDeleted(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	page, version := createPage(t, client, site, "/about", "About us")

	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/publish", map[string]string{
		"version_id": version,
	}).AssertOK()

	client.DeleteJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version).
		AssertStatus(409).
		AssertJSONPath("code", "version_in_use")
}

func TestAPageIsDeletedWithItsVersions(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	page, _ := createPage(t, client, site, "/about", "About us")

	client.Delete("/sites/" + site + "/pages/" + page).
		AssertRedirect("/sites/" + site + "/pages")

	client.AssertDatabaseMissing("pages", db.Values{"id": page})
	client.AssertDatabaseMissing("page_versions", db.Values{"page_id": page})
}

func TestAMemberWithoutWriteCannotChangePages(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	page, version := createPage(t, client, site, "/about", "About us")

	member := newMember(t, client, "member@example.com")
	grantMembership(t, client, site, member.ID)
	client = client.ActingAs(member)

	client.Get("/sites/"+site+"/pages").
		AssertOK().
		AssertInertia("Pages/Index").
		AssertProp("canWrite", false)

	client.GetJSON("/api/v1/sites/" + site + "/pages/" + page).AssertOK()

	client.PostJSON("/api/v1/sites/"+site+"/pages", map[string]string{
		"path": "/member", "title": "Member",
	}).AssertStatus(403)

	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Member edit", "revision": 1,
	}).AssertStatus(403)

	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/publish", map[string]string{
		"version_id": version,
	}).AssertStatus(403)
}

func TestAPageTitleAndPathAreValidated(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	client.PostJSON("/api/v1/sites/"+site+"/pages", map[string]string{
		"path": "/about", "title": "",
	}).AssertStatus(422)

	client.PostJSON("/api/v1/sites/"+site+"/pages", map[string]string{
		"path": "", "title": "About",
	}).AssertStatus(422)

	client.PostJSON("/api/v1/sites/"+site+"/pages", map[string]string{
		"path": "/storage/photo", "title": "About",
	}).AssertStatus(400)
}

func TestASavedVersionKeepsAnOmittedVariableAbsent(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "News", "layout": "base",
		"variables": []map[string]string{
			{"key": "lead", "label": "Lead", "default": "Write a lead"},
		},
	}).AssertStatus(201).JSON[pageTypeJSON]()

	page, version := createPage(t, client, site, "/news/absent", "Hello")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": created.ID,
	}).AssertOK()

	saved := client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Hello", "seo": map[string]string{}, "revision": 1,
		"variables": map[string]string{},
	}).AssertOK().JSON[versionJSON]()
	if _, ok := saved.Variables["lead"]; ok {
		t.Fatalf("variables = %+v, want the omitted key absent", saved.Variables)
	}
}

// createPage creates a page through the API and returns the page and its first
// version.
func createPage(t *testing.T, client *laraveltest.Client, site, path, title string) (string, string) {
	t.Helper()

	detail := client.PostJSON("/api/v1/sites/"+site+"/pages", map[string]string{
		"path": path, "title": title,
	}).AssertStatus(201).JSON[pageDetailJSON]()

	var version string
	if err := db.From(client.Context()).QueryRowContext(client.Context(),
		`SELECT id FROM page_versions WHERE page_id = $1 ORDER BY created_at LIMIT 1`,
		detail.Page.ID).Scan(&version); err != nil {
		t.Fatalf("reading the first version: %v", err)
	}

	return detail.Page.ID, version
}
