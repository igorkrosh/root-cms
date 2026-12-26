package feature_test

import (
	"path/filepath"
	"testing"

	"go.laravel.com/laraveltest"

	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/tests"
)

func TestASelectVariableKeepsItsOptionsAndRendersValueAndLabel(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "themes", "corporate", "layouts", "base.html"),
		`<main>{{range .Variables}}[{{.Key}}={{.Value}}|{{.Alt}}]{{range .Items}}{{range .Fields}}({{.Key}}={{.Value}}|{{.Alt}}){{end}}{{end}}{{end}}|global={{with index .Globals "theme"}}{{.Value}}|{{.Alt}}{{end}}</main>`)

	client := tests.New(t, laraveltest.Env(map[string]string{"EXTENSIONS_DIR": dir}))
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	client.PatchJSON("/api/v1/sites/"+site, map[string]string{"theme": "corporate"}).AssertOK()

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "Landing", "layout": "base",
		"variables": []map[string]any{
			{
				"key": "theme", "label": "Theme", "type": "select", "default": "dark",
				"settings": map[string]any{"options": []map[string]string{
					{"value": " dark ", "label": " Dark "},
					{"value": "light", "label": "Light"},
				}},
			},
			{
				"key": "slider", "label": "Slider", "type": "array",
				"settings": map[string]any{"fields": []map[string]any{{
					"key": "mode", "label": "Mode", "type": "select",
					"settings": map[string]any{"options": []map[string]string{
						{"value": "std", "label": "Standard"},
						{"value": "pro", "label": "Pro"},
					}},
				}}},
			},
		},
	}).AssertStatus(201).JSON[pageTypeJSON]()

	theme := created.Variables[0]
	if theme.Type != "select" || theme.Default != "dark" || theme.Settings == nil ||
		len(theme.Settings.Options) != 2 {
		t.Fatalf("select variable = %+v", theme)
	}
	if theme.Settings.Options[0].Value != "dark" || theme.Settings.Options[0].Label != "Dark" {
		t.Fatalf("options = %+v, want trimmed options", theme.Settings.Options)
	}
	mode := created.Variables[1].Settings.Fields[0]
	if mode.Type != "select" || mode.Settings == nil || len(mode.Settings.Options) != 2 {
		t.Fatalf("array select field = %+v", mode)
	}

	page, version := createPage(t, client, site, "/landing", "Landing")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": created.ID,
	}).AssertOK()

	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Landing", "seo": map[string]string{}, "revision": 1,
		"variables": map[string]any{"theme": "neon", "slider": []map[string]string{}},
	}).AssertStatus(422)
	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Landing", "seo": map[string]string{}, "revision": 1,
		"variables": map[string]any{"slider": []map[string]string{{"mode": "unknown"}}},
	}).AssertStatus(422)

	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Landing", "seo": map[string]string{}, "revision": 1,
		"variables": map[string]any{
			"theme":  "light",
			"slider": []map[string]string{{"mode": "pro"}},
		},
	}).AssertOK().AssertJSONPath("variables.theme", "light")

	client.PutJSON("/api/v1/sites/"+site+"/variables", map[string]any{
		"revision": 0,
		"variables": []map[string]any{{
			"key": "theme", "label": "Theme", "type": "select", "value": "light",
			"settings": map[string]any{"options": []map[string]string{
				{"value": "dark", "label": "Dark"},
				{"value": "light", "label": "Light"},
			}},
		}},
	}).AssertOK()
	client.PutJSON("/api/v1/sites/"+site+"/variables", map[string]any{
		"revision": 1,
		"variables": []map[string]any{{
			"key": "theme", "label": "Theme", "type": "select", "value": "neon",
			"settings": map[string]any{"options": []map[string]string{
				{"value": "dark", "label": "Dark"},
				{"value": "light", "label": "Light"},
			}},
		}},
	}).AssertStatus(422)
	client.PutJSON("/api/v1/sites/"+site+"/variables", map[string]any{
		"revision": 1,
		"variables": []map[string]any{{
			"key": "theme", "label": "Theme", "type": "select", "value": "",
			"settings": map[string]any{"options": []map[string]string{
				{"value": "dark", "label": "Dark"},
				{"value": "light", "label": "Light"},
			}},
		}},
	}).AssertStatus(422)

	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/publish", map[string]string{
		"version_id": version,
	}).AssertOK()
	client.Get("https://site-a.localhost/landing").
		AssertOK().
		AssertSee("theme=light|Light").
		AssertSee("(mode=pro|Pro)").
		AssertSee("global=light|Light")

	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Landing", "seo": map[string]string{}, "revision": 2,
		"variables": map[string]any{"theme": ""},
	}).AssertOK()
	client.Get("https://site-a.localhost/landing").
		AssertOK().
		AssertSee("theme=|").
		AssertDontSee("theme=light|Light")
}

func TestSelectVariableDefinitionsAreValidated(t *testing.T) {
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
		{"no options", map[string]any{"options": []map[string]string{}}, ""},
		{"missing settings", nil, ""},
		{"empty value", map[string]any{"options": []map[string]string{{"value": " ", "label": "Dark"}}}, ""},
		{"empty label", map[string]any{"options": []map[string]string{{"value": "dark", "label": " "}}}, ""},
		{"duplicate values", map[string]any{"options": []map[string]string{
			{"value": "dark", "label": "Dark"},
			{"value": "dark", "label": "Night"},
		}}, ""},
		{"default not an option", map[string]any{"options": []map[string]string{{"value": "dark", "label": "Dark"}}}, "light"},
	}
	for index, tc := range cases {
		client.PostJSON(base, map[string]any{
			"name": "Bad " + string(rune('A'+index)), "layout": "base",
			"variables": []map[string]any{{
				"key": "theme", "label": "Theme", "type": "select",
				"default": tc.def, "settings": tc.settings,
			}},
		}).AssertStatus(422)
	}
}
