package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/tests"
)

type arrayVersionJSON struct {
	Revision  int64 `json:"revision"`
	Variables struct {
		Slider []map[string]string `json:"slider"`
	} `json:"variables"`
}

func TestAnArrayVariableKeepsItsFieldsAndLimit(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "Landing", "layout": "base",
		"variables": []map[string]any{{
			"key": "slider", "label": "Slider", "type": "array",
			"settings": map[string]any{
				"maxItems": 4,
				"fields": []map[string]any{
					{"key": "image", "label": "Image", "type": "image"},
					{"key": "title", "label": "Title", "type": "text", "default": "Untitled"},
					{"key": "link", "label": "Link", "type": "text"},
					{"key": "count", "label": "Count", "type": "number", "settings": map[string]any{"step": "1"}},
					{
						"key": "doc", "label": "Document", "type": "file",
						"settings": map[string]any{"extensions": []string{"pdf"}},
					},
				},
			},
		}},
	}).AssertStatus(201).JSON[pageTypeJSON]()

	slider := created.Variables[0]
	if slider.Type != "array" || slider.Settings == nil {
		t.Fatalf("array variable = %+v", slider)
	}
	if slider.Settings.MaxItems == nil || *slider.Settings.MaxItems != 4 {
		t.Fatalf("maxItems = %v, want 4", slider.Settings.MaxItems)
	}
	if len(slider.Settings.Fields) != 5 || slider.Settings.Fields[0].Type != "image" ||
		slider.Settings.Fields[1].Default != "Untitled" {
		t.Fatalf("fields = %+v", slider.Settings.Fields)
	}
}

func TestArrayVariableSettingsAreValidated(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	base := "/api/v1/sites/" + site + "/page-types"

	cases := []struct {
		name     string
		settings map[string]any
		def      string
	}{
		{"no fields", map[string]any{"fields": []map[string]any{}}, ""},
		{"nested array", map[string]any{"fields": []map[string]any{{
			"key": "inner", "label": "Inner", "type": "array",
			"settings": map[string]any{"fields": []map[string]any{{"key": "text", "label": "Text"}}},
		}}}, ""},
		{"duplicate field keys", map[string]any{"fields": []map[string]any{
			{"key": "text", "label": "One"},
			{"key": "text", "label": "Two"},
		}}, ""},
		{"zero max items", map[string]any{
			"maxItems": 0, "fields": []map[string]any{{"key": "text", "label": "Text"}},
		}, ""},
		{"too many max items", map[string]any{
			"maxItems": 1001, "fields": []map[string]any{{"key": "text", "label": "Text"}},
		}, ""},
		{"a default", map[string]any{"fields": []map[string]any{{"key": "text", "label": "Text"}}}, "[]"},
	}
	for index, tc := range cases {
		client.PostJSON(base, map[string]any{
			"name": "Bad " + string(rune('A'+index)), "layout": "base",
			"variables": []map[string]any{{
				"key": "slider", "label": "Slider", "type": "array",
				"default": tc.def, "settings": tc.settings,
			}},
		}).AssertStatus(422)
	}
}

func TestAPageVersionStoresArrayItems(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	image := client.Upload("/api/v1/sites/"+site+"/files", nil,
		webtest.FakeImage("file", "slide.png", 4, 3)).
		AssertStatus(201).
		JSON[fileJSON]()
	pdf := client.Upload("/api/v1/sites/"+site+"/files", nil,
		webtest.File{Field: "file", Name: "brochure.pdf", Content: []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n")}).
		AssertStatus(201).
		JSON[fileJSON]()

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "Landing", "layout": "base",
		"variables": []map[string]any{{
			"key": "slider", "label": "Slider", "type": "array",
			"settings": map[string]any{
				"maxItems": 2,
				"fields": []map[string]any{
					{"key": "image", "label": "Image", "type": "image"},
					{"key": "title", "label": "Title", "type": "text", "default": "Untitled"},
					{"key": "count", "label": "Count", "type": "number", "settings": map[string]any{"step": "0.5"}},
					{
						"key": "doc", "label": "Document", "type": "file",
						"settings": map[string]any{"extensions": []string{"pdf"}},
					},
				},
			},
		}},
	}).AssertStatus(201).JSON[pageTypeJSON]()

	page, version := createPage(t, client, site, "/slider", "Slider")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": created.ID,
	}).AssertOK()

	put := func(revision int, slider any) arrayVersionJSON {
		return client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
			"title": "Slider", "seo": map[string]string{}, "revision": revision,
			"variables": map[string]any{"slider": slider},
		}).AssertOK().JSON[arrayVersionJSON]()
	}

	first := put(1, []map[string]string{
		{"image": image.ID, "title": "First", "count": "1", "doc": pdf.ID},
		{"image": ""},
	})
	if len(first.Variables.Slider) != 2 {
		t.Fatalf("slider = %+v", first.Variables.Slider)
	}
	if first.Variables.Slider[0]["title"] != "First" || first.Variables.Slider[0]["doc"] != pdf.ID {
		t.Fatalf("first item = %+v", first.Variables.Slider[0])
	}
	if first.Variables.Slider[1]["title"] != "Untitled" {
		t.Fatalf("second item default = %+v, want Untitled", first.Variables.Slider[1])
	}

	invalid := []any{
		[]map[string]string{
			{"title": "One"}, {"title": "Two"}, {"title": "Three"},
		},
		[]any{"not an object"},
		[]map[string]string{{"unknown": "x"}},
		[]map[string]string{{"image": pdf.ID}},
		[]map[string]string{{"doc": image.ID}},
		[]map[string]string{{"count": "1.25"}},
	}
	for _, slider := range invalid {
		client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
			"title": "Slider", "seo": map[string]string{}, "revision": first.Revision,
			"variables": map[string]any{"slider": slider},
		}).AssertStatus(422)
	}

	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Slider", "seo": map[string]string{}, "revision": first.Revision,
		"variables": map[string]any{"slider": []map[string]string{{"image": image.ID}}},
	}).AssertOK()

	client.Get("/sites/"+site+"/pages/"+page+"?version="+version).
		AssertOK().
		AssertInertia("Pages/Show").
		AssertProp("files.0.id", image.ID)
}

func TestAPublishedPageRendersArrayItems(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	image := client.Upload("/api/v1/sites/"+site+"/files", url.Values{"name": {"Slide photo"}},
		webtest.FakeImage("file", "slide.png", 4, 3)).
		AssertStatus(201).
		JSON[fileJSON]()

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "Landing", "layout": "base",
		"variables": []map[string]any{{
			"key": "slider", "label": "Slider", "type": "array",
			"settings": map[string]any{
				"fields": []map[string]any{
					{"key": "image", "label": "Image", "type": "image"},
					{"key": "title", "label": "Title", "type": "text", "default": "Untitled"},
					{"key": "link", "label": "Link", "type": "text"},
				},
			},
		}},
	}).AssertStatus(201).JSON[pageTypeJSON]()

	page, version := createPage(t, client, site, "/slider", "Slider")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": created.ID,
	}).AssertOK()
	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Slider", "seo": map[string]string{}, "revision": 1,
		"variables": map[string]any{
			"slider": []map[string]string{
				{"image": image.ID, "title": "First slide", "link": "/first"},
				{"link": "/second"},
			},
		},
	}).AssertOK()
	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/publish", map[string]string{
		"version_id": version,
	}).AssertOK()

	client.Get("https://site-a.localhost/slider").
		AssertOK().
		AssertSeeHTML(`<img src="/storage/files/` + site + `/` + image.ID + `.png"`).
		AssertSeeHTML(`alt="Slide photo"`).
		AssertSee("First slide").
		AssertSee("/first").
		AssertSee("Untitled").
		AssertSee("/second")
}
