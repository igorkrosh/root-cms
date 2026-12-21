package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/tests"
)

type fileJSON struct {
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

	uploaded := client.Upload("/api/v1/sites/"+site+"/files", url.Values{"name": {"A cat"}},
		webtest.FakeImage("file", "photo.png", 4, 3)).
		AssertStatus(201).
		JSON[fileJSON]()

	if uploaded.ID == "" || uploaded.ContentType != "image/png" || uploaded.Name != "A cat" {
		t.Fatalf("upload = %+v", uploaded)
	}
	if uploaded.Alt != "A cat" {
		t.Fatalf("alt = %q, want the name", uploaded.Alt)
	}
	if uploaded.URL != "/storage/files/"+site+"/"+uploaded.ID+".png" {
		t.Fatalf("url = %q", uploaded.URL)
	}

	client.AssertDatabaseHas("files", db.Values{"id": uploaded.ID, "site_id": site, "content_type": "image/png"})

	disk := storage.From(client.Context()).Disk("public")
	exists, err := disk.Exists(client.Context(), "files/"+site+"/"+uploaded.ID+".png")
	if err != nil || !exists {
		t.Fatalf("stored file exists = %v, err = %v", exists, err)
	}

	renamed := client.PatchJSON("/api/v1/sites/"+site+"/files/"+uploaded.ID, map[string]string{
		"name": "A sleeping cat",
	}).AssertOK().JSON[fileJSON]()
	if renamed.Name != "A sleeping cat" || renamed.Alt != "A sleeping cat" {
		t.Fatalf("renamed = %+v", renamed)
	}

	cleared := client.PatchJSON("/api/v1/sites/"+site+"/files/"+uploaded.ID, map[string]string{
		"name": "",
	}).AssertOK().JSON[fileJSON]()
	if cleared.Alt != uploaded.ID {
		t.Fatalf("alt = %q, want the file uuid", cleared.Alt)
	}
}

func TestAnAdminUploadsAFile(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	uploaded := client.Upload("/api/v1/sites/"+site+"/files", url.Values{"name": {"Brochure"}},
		webtest.File{Field: "file", Name: "brochure.pdf", Content: []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n")}).
		AssertStatus(201).
		JSON[fileJSON]()

	if uploaded.ContentType != "application/pdf" || uploaded.Name != "Brochure" {
		t.Fatalf("upload = %+v", uploaded)
	}
	if uploaded.URL != "/storage/files/"+site+"/"+uploaded.ID+".pdf" {
		t.Fatalf("url = %q", uploaded.URL)
	}
}

func TestUploadRejectsActiveContent(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	path := "/api/v1/sites/" + site + "/files"

	client.Upload(path, nil,
		webtest.File{Field: "file", Name: "page.html", Content: []byte("<!doctype html><html><body>hi</body></html>")}).
		AssertStatus(422)
	client.Upload(path, nil,
		webtest.File{Field: "file", Name: "data.xml", Content: []byte(`<?xml version="1.0"?><root/>`)}).
		AssertStatus(422)
}

func TestUploadRejectsUnsafeSVG(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	path := "/api/v1/sites/" + site + "/files"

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

	client.Upload("/api/v1/sites/"+site+"/files", nil,
		webtest.FakeImage("file", "photo.png", 2, 2)).
		AssertStatus(403)
}
