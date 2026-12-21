package feature_test

import (
	"testing"

	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/tests"
)

func TestAPageVersionValidatesNumberVariables(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "Shop", "layout": "base",
		"variables": []map[string]any{
			{
				"key": "price", "label": "Price", "type": "number", "default": "9.9",
				"settings": map[string]string{"min": "0", "max": "100", "step": "0.1"},
			},
			{
				"key": "count", "label": "Count", "type": "number",
				"settings": map[string]string{"min": "1", "max": "10"},
			},
		},
	}).AssertStatus(201).JSON[pageTypeJSON]()

	page, version := createPage(t, client, site, "/shop", "Shop")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": created.ID,
	}).AssertOK()

	saved := client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Shop", "seo": map[string]string{}, "revision": 1,
		"variables": map[string]string{"price": "1e1", "count": "3"},
	}).AssertOK().JSON[versionJSON]()
	if saved.Variables["price"] != "10" || saved.Variables["count"] != "3" {
		t.Fatalf("variables = %+v, want canonical decimals", saved.Variables)
	}

	invalid := map[string]map[string]string{
		"not a number":   {"price": "cheap"},
		"below minimum":  {"price": "-1"},
		"above maximum":  {"price": "101"},
		"off the step":   {"price": "1.25"},
		"not an integer": {"count": "2.5"},
	}
	for name, values := range invalid {
		t.Run(name, func(t *testing.T) {
			client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
				"title": "Shop", "seo": map[string]string{}, "revision": 2,
				"variables": values,
			}).AssertStatus(422)
		})
	}

	saved = client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "Shop", "seo": map[string]string{}, "revision": 2,
		"variables": map[string]string{"price": "", "count": ""},
	}).AssertOK().JSON[versionJSON]()
	if price, ok := saved.Variables["price"]; !ok || price != "" {
		t.Fatalf("variables = %+v, want the empty number kept", saved.Variables)
	}
}
