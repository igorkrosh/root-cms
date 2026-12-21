package feature_test

import (
	"testing"

	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/tests"
)

type siteVariablesJSON struct {
	Items    []map[string]any `json:"items"`
	Revision int64            `json:"revision"`
}

func TestSiteVariablesCanBeSavedAndRenderPublicly(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	client.GetJSON("/api/v1/sites/"+site+"/variables").
		AssertOK().
		AssertJSONPath("items", []any{}).
		AssertJSONPath("revision", float64(0))

	saved := client.PutJSON("/api/v1/sites/"+site+"/variables", map[string]any{
		"revision": 0,
		"variables": []map[string]any{
			{"key": "phone", "label": "Phone", "type": "text", "value": "+1 555 0100"},
			{"key": "fallback", "label": "Fallback", "type": "text", "value": "Default value"},
			{
				"key": "contacts", "label": "Contacts", "type": "array",
				"settings": map[string]any{
					"fields": []map[string]any{{"key": "value", "label": "Value", "type": "text"}},
				},
				"value": []map[string]string{{"value": "hello@example.com"}},
			},
		},
	}).AssertOK().JSON[siteVariablesJSON]()
	if saved.Revision != 1 || len(saved.Items) != 3 {
		t.Fatalf("saved = %+v, want revision 1 and 3 items", saved)
	}
	if saved.Items[1]["value"] != "Default value" {
		t.Fatalf("fallback value = %v, want the default", saved.Items[1]["value"])
	}

	client.Get("/sites/"+site+"/variables").
		AssertOK().
		AssertInertia("Variables/Show").
		AssertProp("variables.revision", 1).
		AssertProp("canWrite", true)

	page, version := createPage(t, client, site, "/contacts", "Contacts")
	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/publish", map[string]string{
		"version_id": version,
	}).AssertOK()

	client.Get("https://site-a.localhost/contacts").
		AssertOK().
		AssertSee("+1 555 0100").
		AssertSee("Default value").
		AssertSee("hello@example.com")

	client.PutJSON("/api/v1/sites/"+site+"/variables", map[string]any{
		"revision": 1,
		"variables": []map[string]any{
			{"key": "phone", "label": "Phone", "type": "text", "value": "+1 555 0101"},
		},
	}).AssertOK()

	client.Get("https://site-a.localhost/contacts").
		AssertOK().
		AssertSee("+1 555 0101").
		AssertDontSee("+1 555 0100")
}

func TestSiteVariablesRejectInvalidValuesAndStaleRevisions(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	other := createSite(t, client, "Site B", "site-b.localhost")

	client.PutJSON("/api/v1/sites/"+site+"/variables", map[string]any{
		"revision": 0,
		"variables": []map[string]any{
			{"key": "count", "label": "Count", "type": "number", "settings": map[string]string{"step": "1"},
				"value": "two"},
		},
	}).AssertStatus(422)

	client.PutJSON("/api/v1/sites/"+site+"/variables", map[string]any{
		"revision": 0,
		"variables": []map[string]any{
			{"key": "phone", "label": "Phone", "type": "text", "value": "   "},
		},
	}).AssertStatus(422)

	client.PutJSON("/api/v1/sites/"+site+"/variables", map[string]any{
		"revision": 0,
		"variables": []map[string]any{
			{
				"key": "contacts", "label": "Contacts", "type": "array",
				"settings": map[string]any{
					"fields": []map[string]any{{"key": "value", "label": "Value", "type": "text"}},
				},
				"value": []map[string]string{},
			},
		},
	}).AssertStatus(422)

	client.PutJSON("/api/v1/sites/"+site+"/variables", map[string]any{
		"revision": 0,
		"variables": []map[string]any{
			{"key": "count", "label": "Count", "type": "number", "settings": map[string]string{"step": "1"},
				"value": "2"},
			{"key": "second", "label": "Second", "type": "text", "value": "two"},
		},
	}).AssertOK()

	client.PutJSON("/api/v1/sites/"+site+"/variables", map[string]any{
		"revision": 0,
		"variables": []map[string]any{
			{"key": "count", "label": "Count", "type": "number", "settings": map[string]string{"step": "1"},
				"value": "3"},
		},
	}).AssertStatus(409)

	client.GetJSON("/api/v1/sites/"+other+"/variables").
		AssertOK().
		AssertJSONPath("revision", float64(0)).
		AssertJSONPath("items", []any{})

	member := newMember(t, client, "member@example.com")
	grantMembership(t, client, site, member.ID)
	client = client.ActingAs(member)

	client.GetJSON("/api/v1/sites/" + site + "/variables").AssertOK()
	client.GetJSON("/api/v1/sites/" + other + "/variables").AssertStatus(404)
	client.PutJSON("/api/v1/sites/"+site+"/variables", map[string]any{
		"revision": 1,
		"variables": []map[string]any{
			{"key": "count", "label": "Count", "type": "number", "settings": map[string]string{"step": "1"},
				"value": "3"},
		},
	}).AssertStatus(403)
}
