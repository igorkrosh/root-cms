package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

type mediaJSON struct {
	ID          string `json:"id"`
	URL         string `json:"url"`
	Name        string `json:"name"`
	Alt         string `json:"alt"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
}

func TestAnAdminUploadsAnImage(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	uploaded := client.Upload("/api/v1/sites/"+site+"/media", url.Values{"name": {"A cat"}},
		webtest.FakeImage("file", "photo.png", 4, 3)).
		AssertStatus(201).
		JSON[mediaJSON]()

	if uploaded.ID == "" || uploaded.ContentType != "image/png" || uploaded.Name != "A cat" {
		t.Fatalf("upload = %+v", uploaded)
	}
	if uploaded.Alt != "A cat" {
		t.Fatalf("alt = %q, want the name", uploaded.Alt)
	}
	if uploaded.URL != "/storage/media/"+site+"/"+uploaded.ID+".png" {
		t.Fatalf("url = %q", uploaded.URL)
	}

	client.AssertDatabaseHas("media", db.Values{"id": uploaded.ID, "site_id": site, "content_type": "image/png"})

	disk := storage.From(client.Context()).Disk("public")
	exists, err := disk.Exists(client.Context(), "media/"+site+"/"+uploaded.ID+".png")
	if err != nil || !exists {
		t.Fatalf("stored file exists = %v, err = %v", exists, err)
	}

	renamed := client.PatchJSON("/api/v1/sites/"+site+"/media/"+uploaded.ID, map[string]string{
		"name": "A sleeping cat",
	}).AssertOK().JSON[mediaJSON]()
	if renamed.Name != "A sleeping cat" || renamed.Alt != "A sleeping cat" {
		t.Fatalf("renamed = %+v", renamed)
	}

	cleared := client.PatchJSON("/api/v1/sites/"+site+"/media/"+uploaded.ID, map[string]string{
		"name": "",
	}).AssertOK().JSON[mediaJSON]()
	if cleared.Alt != uploaded.ID {
		t.Fatalf("alt = %q, want the file uuid", cleared.Alt)
	}
}

func TestUploadRejectsNonImages(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	client.Upload("/api/v1/sites/"+site+"/media", nil,
		webtest.FakeFile("file", "notes.txt", 1)).
		AssertStatus(422)
}

func TestUploadRejectsUnsafeSVG(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	path := "/api/v1/sites/" + site + "/media"

	safe := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><path d="M0 0h10v10H0z" fill="#000"/></svg>`
	client.Upload(path, nil, webtest.File{Field: "file", Name: "icon.svg", Content: []byte(safe)}).
		AssertStatus(201)

	unsafe := []string{
		`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg"><foreignObject><body xmlns="http://www.w3.org/1999/xhtml"/></foreignObject></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg"><rect fill="url(https://example.com/x.svg#a)"/></svg>`,
		`<svg xmlns="http://www.w3.org/2000/svg"><rect fill="url(#a) url(https://example.com/x.svg#a)"/></svg>`,
		`<!DOCTYPE svg><svg xmlns="http://www.w3.org/2000/svg"/>`,
	}
	for _, document := range unsafe {
		client.Upload(path, nil, webtest.File{Field: "file", Name: "bad.svg", Content: []byte(document)}).
			AssertStatus(422)
	}
}

func TestAMemberWithoutWriteCannotUpload(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	member := newMember(t, client, "member@example.com")
	grantMembership(t, client, site, member.ID)
	client = client.ActingAs(member)

	client.Upload("/api/v1/sites/"+site+"/media", nil,
		webtest.FakeImage("file", "photo.png", 2, 2)).
		AssertStatus(403)
}
