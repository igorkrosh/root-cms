package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/tests"
)

func TestATypeVersionChangeReachesPagesThatFollowIt(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "News", "layout": "base",
		"variables": []map[string]string{{"key": "lead", "label": "Lead"}},
	}).AssertStatus(201).JSON[pageTypeJSON]()

	page, version := createPage(t, client, site, "/news/hello", "Hello")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": created.ID,
	}).AssertOK()
	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Hello", "seo": map[string]string{}, "revision": 1,
		"variables": map[string]string{"lead": "First line"},
	}).AssertOK()
	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/publish", map[string]string{
		"version_id": version,
	}).AssertOK()

	client.Get("https://site-a.localhost/news/hello").AssertOK().AssertSee("First line")

	next := client.PostJSON("/api/v1/sites/"+site+"/page-types/"+created.ID+"/versions", map[string]any{
		"from_version_id": created.ActiveVersionID,
	}).AssertStatus(201).JSON[pageTypeVersionJSON]()
	if next.Layout != "base" || len(next.Variables) != 1 {
		t.Fatalf("fork = %+v, want the active version copied", next)
	}
	if next.Name != "Fork of Initial version" {
		t.Fatalf("fork name = %q, want the source named", next.Name)
	}

	client.PutJSON("/api/v1/sites/"+site+"/page-types/"+created.ID+"/versions/"+next.ID, map[string]any{
		"layout":    "base",
		"revision":  next.Revision,
		"variables": []map[string]string{{"key": "lead", "label": "Summary"}},
	}).AssertOK()

	client.PostJSON("/api/v1/sites/"+site+"/page-types/"+created.ID+"/versions/"+next.ID+"/publish", map[string]any{}).
		AssertOK().
		AssertJSONPath("active_version_id", next.ID)

	client.Get("https://site-a.localhost/news/hello").AssertOK().AssertSee("Summary").AssertSee("First line")
}

func TestEditingTheActiveTypeVersionReachesThePublicPage(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "News", "layout": "base",
		"variables": []map[string]string{{"key": "lead", "label": "Lead"}},
	}).AssertStatus(201).JSON[pageTypeJSON]()

	page, version := createPage(t, client, site, "/news/hello", "Hello")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": created.ID,
	}).AssertOK()
	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Hello", "seo": map[string]string{}, "revision": 1,
		"variables": map[string]string{"lead": "First line"},
	}).AssertOK()
	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/publish", map[string]string{
		"version_id": version,
	}).AssertOK()

	client.Get("https://site-a.localhost/news/hello").AssertOK().AssertSee("Lead")

	versions := client.GetJSON("/api/v1/sites/" + site + "/page-types/" + created.ID + "/versions").
		AssertOK().
		JSON[pageTypeVersionListJSON]()

	client.PutJSON("/api/v1/sites/"+site+"/page-types/"+created.ID, map[string]any{
		"name":      "News",
		"layout":    "base",
		"revision":  versions.Items[0].Revision,
		"variables": []map[string]string{{"key": "lead", "label": "Summary"}},
	}).AssertOK()

	client.Get("https://site-a.localhost/news/hello").
		AssertOK().
		AssertSee("Summary").
		AssertSee("First line")
}

func TestAPagePinsOneTypeVersion(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	first := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "News", "layout": "base",
		"variables": []map[string]string{{"key": "lead", "label": "Lead"}},
	}).AssertStatus(201).JSON[pageTypeJSON]()

	page, version := createPage(t, client, site, "/news/hello", "Hello")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": first.ID,
	}).AssertOK()
	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Hello", "seo": map[string]string{}, "revision": 1,
		"variables": map[string]string{"lead": "First line"},
	}).AssertOK()
	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/publish", map[string]string{
		"version_id": version,
	}).AssertOK()

	second := client.PostJSON("/api/v1/sites/"+site+"/page-types/"+first.ID+"/versions", map[string]any{
		"from_version_id": first.ActiveVersionID,
	}).AssertStatus(201).JSON[pageTypeVersionJSON]()
	client.PutJSON("/api/v1/sites/"+site+"/page-types/"+first.ID+"/versions/"+second.ID, map[string]any{
		"layout":    "base",
		"revision":  second.Revision,
		"variables": []map[string]string{{"key": "lead", "label": "Summary"}},
	}).AssertOK()
	client.PostJSON("/api/v1/sites/"+site+"/page-types/"+first.ID+"/versions/"+second.ID+"/publish", map[string]any{}).
		AssertOK()

	client.Get("https://site-a.localhost/news/hello").AssertOK().AssertSee("Summary")

	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_version_id": first.ActiveVersionID,
	}).AssertOK().
		AssertJSONPath("type_version_id", first.ActiveVersionID)

	client.Get("https://site-a.localhost/news/hello").AssertOK().AssertSee("Lead").AssertSee("First line")

	client.Get("/sites/"+site+"/pages/"+page).
		AssertOK().
		AssertInertia("Pages/Show").
		AssertProp("page.type_version_id", first.ActiveVersionID).
		AssertProp("typeVersions.total", 2).
		AssertProp("typeVersion.id", first.ActiveVersionID)

	other := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]string{
		"name": "Landing", "layout": "base",
	}).AssertStatus(201).JSON[pageTypeJSON]()
	foreign := client.PostJSON("/api/v1/sites/"+site+"/page-types/"+other.ID+"/versions", map[string]string{
		"layout": "base",
	}).AssertStatus(201).JSON[pageTypeVersionJSON]()

	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_version_id": foreign.ID,
	}).AssertStatus(404)

	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{"type_id": nil}).
		AssertOK().
		AssertJSONPath("type_version_id", nil)
}

func TestAForcedTypeRolloutClearsPagePins(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	first := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "News", "layout": "base",
		"variables": []map[string]string{{"key": "lead", "label": "Lead"}},
	}).AssertStatus(201).JSON[pageTypeJSON]()

	page, _ := createPage(t, client, site, "/news/hello", "Hello")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": first.ID, "type_version_id": first.ActiveVersionID,
	}).AssertOK()

	second := client.PostJSON("/api/v1/sites/"+site+"/page-types/"+first.ID+"/versions", map[string]any{
		"from_version_id": first.ActiveVersionID,
	}).AssertStatus(201).JSON[pageTypeVersionJSON]()
	client.PutJSON("/api/v1/sites/"+site+"/page-types/"+first.ID+"/versions/"+second.ID, map[string]any{
		"layout":    "base",
		"revision":  second.Revision,
		"variables": []map[string]string{{"key": "lead", "label": "Summary"}},
	}).AssertOK()

	client.PostJSON("/api/v1/sites/"+site+"/page-types/"+first.ID+"/versions/"+second.ID+"/publish", map[string]any{}).
		AssertOK()

	client.AssertDatabaseHas("pages", db.Values{"id": page, "type_version_id": first.ActiveVersionID})

	client.PostJSON("/api/v1/sites/"+site+"/page-types/"+first.ID+"/versions/"+second.ID+"/publish", map[string]any{
		"force": true,
	}).AssertOK()

	client.AssertDatabaseHas("pages", db.Values{"id": page, "type_version_id": nil})
}

func TestTypeVersionsAreSavedWithARevisionAndValidated(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]string{
		"name": "News", "layout": "base",
	}).AssertStatus(201).JSON[pageTypeJSON]()
	base := "/api/v1/sites/" + site + "/page-types/" + created.ID + "/versions"

	version := client.PostJSON(base, map[string]any{
		"name":      "Editorial",
		"comment":   "First structure",
		"layout":    "base",
		"variables": []map[string]string{{"key": "lead", "label": "Lead"}},
	}).AssertStatus(201).JSON[pageTypeVersionJSON]()
	if version.Revision != 1 {
		t.Fatalf("revision = %d, want 1", version.Revision)
	}
	if version.Name != "Editorial" || version.Comment != "First structure" {
		t.Fatalf("version = %+v, want the notes stored", version)
	}

	client.PutJSON(base+"/"+version.ID, map[string]any{
		"name":      "Editorial v2",
		"comment":   "Split the intro",
		"layout":    "base",
		"revision":  version.Revision,
		"variables": []map[string]string{{"key": "lead", "label": "Intro"}},
	}).AssertOK().
		AssertJSONPath("revision", 2).
		AssertJSONPath("name", "Editorial v2").
		AssertJSONPath("comment", "Split the intro")

	client.PutJSON(base+"/"+version.ID, map[string]any{
		"layout":    "base",
		"revision":  version.Revision,
		"variables": []map[string]string{{"key": "lead", "label": "Stale"}},
	}).AssertStatus(409).
		AssertJSONPath("code", "version_conflict")

	client.PutJSON(base+"/"+version.ID, map[string]any{
		"layout":    "missing",
		"revision":  2,
		"variables": []map[string]string{{"key": "lead", "label": "Intro"}},
	}).AssertStatus(422)

	client.PutJSON(base+"/"+version.ID, map[string]any{
		"layout":    "base",
		"revision":  2,
		"variables": []map[string]string{{"key": "lead", "label": "Intro", "type": "video"}},
	}).AssertStatus(422)

	client.GetJSON(base).AssertOK().AssertJSONPath("total", 2)
	client.GetJSON(base+"/"+version.ID).AssertOK().AssertJSONPath("id", version.ID)

	client.PutJSON(base+"/00000000-0000-0000-0000-000000000000", map[string]any{
		"layout": "base", "revision": 1,
	}).AssertStatus(404)

	member := newMember(t, client, "member@example.com")
	grantMembership(t, client, site, member.ID)
	client.ActingAs(member).PostJSON(base, map[string]string{"layout": "base"}).AssertStatus(403)
}

func TestDeletingATypeVersionIsGuarded(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]string{
		"name": "News", "layout": "base",
	}).AssertStatus(201).JSON[pageTypeJSON]()
	base := "/api/v1/sites/" + site + "/page-types/" + created.ID + "/versions"

	version := client.PostJSON(base, map[string]string{"layout": "base"}).
		AssertStatus(201).
		JSON[pageTypeVersionJSON]()

	client.DeleteJSON(base+"/"+created.ActiveVersionID).
		AssertStatus(409).
		AssertJSONPath("code", "version_in_use")

	page, _ := createPage(t, client, site, "/news", "News")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": created.ID, "type_version_id": version.ID,
	}).AssertOK()

	client.DeleteJSON(base+"/"+version.ID).
		AssertStatus(409).
		AssertJSONPath("code", "version_in_use")

	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_version_id": nil,
	}).AssertOK()
	client.DeleteJSON(base + "/" + version.ID).AssertStatus(204)
	client.AssertDatabaseMissing("page_type_versions", db.Values{"id": version.ID})
}
