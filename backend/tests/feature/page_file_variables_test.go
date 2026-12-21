package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/tests"
)

func TestAPageVersionStoresAFile(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	uploaded := client.Upload("/api/v1/sites/"+site+"/files", url.Values{"name": {"Brochure"}},
		webtest.File{Field: "file", Name: "brochure.pdf", Content: []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n")}).
		AssertStatus(201).
		JSON[fileJSON]()

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "News", "layout": "base",
		"variables": []map[string]any{
			{
				"key": "brochure", "label": "Brochure", "type": "file",
				"settings": map[string]any{"extensions": []string{"PDF"}},
			},
		},
	}).AssertStatus(201).JSON[pageTypeJSON]()
	if created.Variables[0].Type != "file" || created.Variables[0].Settings == nil {
		t.Fatalf("file variable = %+v", created.Variables[0])
	}
	if len(created.Variables[0].Settings.Extensions) != 1 || created.Variables[0].Settings.Extensions[0] != "pdf" {
		t.Fatalf("file extensions = %+v, want [pdf]", created.Variables[0].Settings.Extensions)
	}

	page, version := createPage(t, client, site, "/news/file", "Hello")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": created.ID,
	}).AssertOK()

	saved := client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Hello", "seo": map[string]string{}, "revision": 1,
		"variables": map[string]string{"brochure": uploaded.ID},
	}).AssertOK().JSON[versionJSON]()
	if saved.Variables["brochure"] != uploaded.ID {
		t.Fatalf("variables = %+v, want the file id", saved.Variables)
	}

	client.Get("/sites/"+site+"/pages/"+page+"?version="+version).
		AssertOK().
		AssertInertia("Pages/Show").
		AssertProp("files.0.id", uploaded.ID)

	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Hello", "seo": map[string]string{}, "revision": 2,
		"variables": map[string]string{"brochure": ""},
	}).AssertOK()
}

func TestAFileVariableEnforcesItsSettings(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	pdf := client.Upload("/api/v1/sites/"+site+"/files", nil,
		webtest.File{Field: "file", Name: "brochure.pdf", Content: []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n")}).
		AssertStatus(201).
		JSON[fileJSON]()
	text := client.Upload("/api/v1/sites/"+site+"/files", nil,
		webtest.File{Field: "file", Name: "notes.txt", Content: []byte("hello world\n")}).
		AssertStatus(201).
		JSON[fileJSON]()
	image := client.Upload("/api/v1/sites/"+site+"/files", nil,
		webtest.FakeImage("file", "photo.png", 2, 2)).
		AssertStatus(201).
		JSON[fileJSON]()

	limited := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "Brochures", "layout": "base",
		"variables": []map[string]any{
			{
				"key": "brochure", "label": "Brochure", "type": "file",
				"settings": map[string]any{"extensions": []string{"pdf"}},
			},
		},
	}).AssertStatus(201).JSON[pageTypeJSON]()

	page, version := createPage(t, client, site, "/brochure", "Brochure")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": limited.ID,
	}).AssertOK()

	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Brochure", "seo": map[string]string{}, "revision": 1,
		"variables": map[string]string{"brochure": text.ID},
	}).AssertStatus(422)
	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Brochure", "seo": map[string]string{}, "revision": 1,
		"variables": map[string]string{"brochure": image.ID},
	}).AssertStatus(422)

	unrestricted := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "Downloads", "layout": "base",
		"variables": []map[string]any{
			{"key": "document", "label": "Document", "type": "file"},
			{"key": "photo", "label": "Photo", "type": "image"},
		},
	}).AssertStatus(201).JSON[pageTypeJSON]()
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": unrestricted.ID,
	}).AssertOK()

	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Brochure", "seo": map[string]string{}, "revision": 1,
		"variables": map[string]string{"document": text.ID, "photo": image.ID},
	}).AssertOK()
	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Brochure", "seo": map[string]string{}, "revision": 2,
		"variables": map[string]string{"document": text.ID, "photo": pdf.ID},
	}).AssertStatus(422)
}

func TestFileVariablesRejectInvalidSettings(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	base := "/api/v1/sites/" + site + "/page-types"

	for index, extensions := range [][]string{{"html"}, {"svg"}, {"bad ext"}} {
		client.PostJSON(base, map[string]any{
			"name": "Bad " + string(rune('A'+index)), "layout": "base",
			"variables": []map[string]any{{
				"key": "document", "label": "Document", "type": "file",
				"settings": map[string]any{"extensions": extensions},
			}},
		}).AssertStatus(422)
	}

	client.PostJSON(base, map[string]any{
		"name": "Defaulted", "layout": "base",
		"variables": []map[string]any{
			{"key": "document", "label": "Document", "type": "file", "default": "brochure.pdf"},
		},
	}).AssertStatus(422)
}

func TestAPublishedPageRendersAFileLink(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	uploaded := client.Upload("/api/v1/sites/"+site+"/files", url.Values{"name": {"Brochure"}},
		webtest.File{Field: "file", Name: "brochure.pdf", Content: []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n")}).
		AssertStatus(201).
		JSON[fileJSON]()

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "News", "layout": "base",
		"variables": []map[string]any{
			{"key": "brochure", "label": "Brochure", "type": "file"},
		},
	}).AssertStatus(201).JSON[pageTypeJSON]()

	page, version := createPage(t, client, site, "/news/brochure", "Hello")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": created.ID,
	}).AssertOK()
	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Hello", "seo": map[string]string{}, "revision": 1,
		"variables": map[string]string{"brochure": uploaded.ID},
	}).AssertOK()
	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/publish", map[string]string{
		"version_id": version,
	}).AssertOK()

	client.Get("https://site-a.localhost/news/brochure").
		AssertOK().
		AssertSeeHTML(`<a href="/storage/files/` + site + `/` + uploaded.ID + `.pdf" download>Brochure</a>`)

	file := client.Get("https://site-a.localhost" + uploaded.URL)
	file.AssertOK()
	if contentType := file.Header.Get("Content-Type"); contentType != "application/pdf" {
		t.Fatalf("content type = %q, want application/pdf", contentType)
	}
}
