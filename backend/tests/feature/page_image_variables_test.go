package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/tests"
)

func TestAPageVersionStoresAnImage(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	uploaded := client.Upload("/api/v1/sites/"+site+"/files", nil,
		webtest.FakeImage("file", "photo.png", 4, 3)).
		AssertStatus(201).
		JSON[fileJSON]()

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "News", "layout": "base",
		"variables": []map[string]any{
			{"key": "photo", "label": "Photo", "type": "image"},
		},
	}).AssertStatus(201).JSON[pageTypeJSON]()
	if created.Variables[0].Type != "image" || created.Variables[0].Settings != nil {
		t.Fatalf("image variable = %+v", created.Variables[0])
	}

	page, version := createPage(t, client, site, "/news/photo", "Hello")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": created.ID,
	}).AssertOK()

	saved := client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Hello", "seo": map[string]string{}, "revision": 1,
		"variables": map[string]string{"photo": uploaded.ID},
	}).AssertOK().JSON[versionJSON]()
	if saved.Variables["photo"] != uploaded.ID {
		t.Fatalf("variables = %+v, want the file id", saved.Variables)
	}

	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Hello", "seo": map[string]string{}, "revision": 2,
		"variables": map[string]string{"photo": ""},
	}).AssertOK()

	other := createSite(t, client, "Site B", "site-b.localhost")
	otherType := client.PostJSON("/api/v1/sites/"+other+"/page-types", map[string]any{
		"name": "News", "layout": "base",
		"variables": []map[string]any{
			{"key": "photo", "label": "Photo", "type": "image"},
		},
	}).AssertStatus(201).JSON[pageTypeJSON]()
	otherPage, otherVersion := createPage(t, client, other, "/news/photo", "Hello")
	client.PatchJSON("/api/v1/sites/"+other+"/pages/"+otherPage, map[string]any{
		"type_id": otherType.ID,
	}).AssertOK()

	client.PutJSON("/api/v1/sites/"+other+"/pages/"+otherPage+"/versions/"+otherVersion, map[string]any{
		"title": "Hello", "seo": map[string]string{}, "revision": 1,
		"variables": map[string]string{"photo": uploaded.ID},
	}).AssertStatus(422)
}

func TestAnImageVariableRejectsADefault(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "News", "layout": "base",
		"variables": []map[string]any{
			{"key": "photo", "label": "Photo", "type": "image", "default": "photo.png"},
		},
	}).AssertStatus(422)
}

func TestAPublishedPageRendersAnImage(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	uploaded := client.Upload("/api/v1/sites/"+site+"/files", url.Values{"name": {"A cat"}},
		webtest.FakeImage("file", "photo.png", 4, 3)).
		AssertStatus(201).
		JSON[fileJSON]()

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "News", "layout": "base",
		"variables": []map[string]any{
			{"key": "photo", "label": "Photo", "type": "image"},
		},
	}).AssertStatus(201).JSON[pageTypeJSON]()

	page, version := createPage(t, client, site, "/news/photo", "Hello")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": created.ID,
	}).AssertOK()
	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Hello", "seo": map[string]string{}, "revision": 1,
		"variables": map[string]string{"photo": uploaded.ID},
	}).AssertOK()
	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/publish", map[string]string{
		"version_id": version,
	}).AssertOK()

	client.Get("https://site-a.localhost/news/photo").
		AssertOK().
		AssertSeeHTML(`<img src="/storage/files/` + site + `/` + uploaded.ID + `.png"`).
		AssertSeeHTML(`alt="A cat"`)

	file := client.Get("https://site-a.localhost" + uploaded.URL)
	file.AssertOK()
	if contentType := file.Header.Get("Content-Type"); contentType != "image/png" {
		t.Fatalf("content type = %q, want image/png", contentType)
	}
	if file.Body == "" {
		t.Fatal("the public host answered no file bytes")
	}
}
