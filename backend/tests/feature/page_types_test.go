package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"

	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/tests"
)

type variableOptionJSON struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type variableSettingsJSON struct {
	Min        *string                `json:"min"`
	Max        *string                `json:"max"`
	Step       *string                `json:"step"`
	Options    []variableOptionJSON   `json:"options"`
	Extensions []string               `json:"extensions"`
	MaxItems   *int                   `json:"maxItems"`
	Fields     []pageTypeVariableJSON `json:"fields"`
}

type pageTypeVariableJSON struct {
	Key      string                `json:"key"`
	Label    string                `json:"label"`
	Type     string                `json:"type"`
	Default  string                `json:"default"`
	Group    string                `json:"group"`
	Settings *variableSettingsJSON `json:"settings"`
}

type pageTypeJSON struct {
	ID              string                 `json:"id"`
	Name            string                 `json:"name"`
	ActiveVersionID string                 `json:"active_version_id"`
	Layout          string                 `json:"layout"`
	Variables       []pageTypeVariableJSON `json:"variables"`
}

type pageTypeVersionJSON struct {
	ID        string                 `json:"id"`
	TypeID    string                 `json:"type_id"`
	Name      string                 `json:"name"`
	Comment   string                 `json:"comment"`
	Layout    string                 `json:"layout"`
	Revision  int64                  `json:"revision"`
	Variables []pageTypeVariableJSON `json:"variables"`
}

type pageTypeVersionListJSON struct {
	Items []pageTypeVersionJSON `json:"items"`
	Total int                   `json:"total"`
}

func TestAnAdminCreatesAPageType(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name":   "News",
		"layout": "base",
		"variables": []map[string]string{
			{"key": "lead", "label": "Lead"},
			{"key": "body", "label": "Body"},
		},
	}).AssertStatus(201).AssertJSONPath("name", "News").JSON[pageTypeJSON]()

	if len(created.Variables) != 2 || created.Variables[0].Key != "lead" {
		t.Fatalf("variables = %+v, want lead and body", created.Variables)
	}
	if created.Variables[0].Type != "text" {
		t.Fatalf("variable type = %q, want text", created.Variables[0].Type)
	}
	if created.Variables[0].Settings != nil {
		t.Fatalf("text settings = %+v, want null", created.Variables[0].Settings)
	}
	if created.ActiveVersionID == "" {
		t.Fatal("the type has no active version")
	}

	client.AssertDatabaseHas("page_types", db.Values{"id": created.ID, "site_id": site, "name": "News"})
	client.AssertDatabaseHas("page_type_versions", db.Values{
		"id": created.ActiveVersionID, "site_id": site, "type_id": created.ID, "layout": "base",
	})

	client.GetJSON("/api/v1/sites/"+site+"/page-types").
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("items.0.name", "News")

	client.GetJSON("/api/v1/sites/"+site+"/page-types/"+created.ID+"/versions").
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("items.0.name", "Initial version")

	client.Get("/sites/"+site+"/page-types").
		AssertOK().
		AssertInertia("PageTypes/Index").
		AssertProp("types.total", 1).
		AssertProp("types.items.0.name", "News").
		AssertProp("canManage", true)
}

func TestANumberVariableKeepsItsSettings(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "Shop", "layout": "base",
		"variables": []map[string]any{
			{
				"key": "price", "label": "Price", "type": "number", "default": "9.9",
				"settings": map[string]string{"min": "0", "max": "1000", "step": "0.1"},
			},
			{"key": "count", "label": "Count", "type": "number"},
		},
	}).AssertStatus(201).JSON[pageTypeJSON]()

	price := created.Variables[0]
	if price.Type != "number" || price.Default != "9.9" || price.Settings == nil {
		t.Fatalf("price variable = %+v, want a number with settings", price)
	}
	if price.Settings.Min == nil || *price.Settings.Min != "0" {
		t.Fatalf("price minimum = %v, want 0", price.Settings.Min)
	}
	if price.Settings.Max == nil || *price.Settings.Max != "1000" {
		t.Fatalf("price maximum = %v, want 1000", price.Settings.Max)
	}
	if price.Settings.Step == nil || *price.Settings.Step != "0.1" {
		t.Fatalf("price step = %v, want 0.1", price.Settings.Step)
	}

	count := created.Variables[1]
	if count.Settings == nil || count.Settings.Step == nil || *count.Settings.Step != "1" {
		t.Fatalf("count settings = %+v, want an integer step", count.Settings)
	}
}

func TestNumberVariableSettingsAreValidated(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	base := "/api/v1/sites/" + site + "/page-types"

	cases := []struct {
		name     string
		settings map[string]string
		defaultV string
	}{
		{"a minimum above the maximum", map[string]string{"min": "10", "max": "1"}, ""},
		{"a zero step", map[string]string{"step": "0"}, ""},
		{"a negative step", map[string]string{"step": "-0.5"}, ""},
		{"a fractional default on an integer", map[string]string{"step": "1"}, "1.5"},
		{"a default off the step", map[string]string{"step": "0.1"}, "1.25"},
		{"a default below the minimum", map[string]string{"min": "5"}, "4"},
	}

	for index, tc := range cases {
		client.PostJSON(base, map[string]any{
			"name": fmt.Sprintf("Bad %d", index), "layout": "base",
			"variables": []map[string]any{{
				"key": "amount", "label": "Amount", "type": "number",
				"default": tc.defaultV, "settings": tc.settings,
			}},
		}).AssertStatus(422)
	}
}

func TestATextareaVariableIsValidatedLikeText(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "News", "layout": "base",
		"variables": []map[string]any{
			{"key": "body", "label": "Body", "type": "textarea", "default": "First line\nSecond line"},
			{
				"key": "slider", "label": "Slider", "type": "array",
				"settings": map[string]any{
					"fields": []map[string]any{{"key": "note", "label": "Note", "type": "textarea"}},
				},
			},
		},
	}).AssertStatus(201).JSON[pageTypeJSON]()

	body := created.Variables[0]
	if body.Type != "textarea" || body.Default != "First line\nSecond line" || body.Settings != nil {
		t.Fatalf("textarea variable = %+v, want multiline text without settings", body)
	}
	if created.Variables[1].Settings.Fields[0].Type != "textarea" {
		t.Fatalf("array field = %+v, want a textarea", created.Variables[1].Settings.Fields[0])
	}

	page, version := createPage(t, client, site, "/news", "News")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": created.ID,
	}).AssertOK()
	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title": "News", "seo": map[string]string{}, "revision": 1,
		"variables": map[string]any{"body": "Line one\nLine two"},
	}).AssertOK().AssertJSONPath("variables.body", "Line one\nLine two")
}

func TestPageTypesArePaged(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	base := "/api/v1/sites/" + site + "/page-types"

	for _, name := range []string{"Alpha", "Beta", "Gamma"} {
		client.PostJSON(base, map[string]string{"name": name, "layout": "base"}).AssertStatus(201)
	}

	client.GetJSON(base+"?limit=1&offset=1").
		AssertOK().
		AssertJSONPath("total", 3).
		AssertJSONPath("items.0.name", "Beta")

	client.Get("/sites/"+site+"/page-types?offset=20").
		AssertOK().
		AssertInertia("PageTypes/Index").
		AssertProp("types.total", 3).
		AssertProp("page", 2).
		AssertProp("pageSize", 20)
}

func TestAPageTypeIsEditedOnItsPage(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]string{
		"name": "News", "layout": "base",
	}).AssertStatus(201).JSON[pageTypeJSON]()

	show := "/sites/" + site + "/page-types/" + created.ID

	client.Get(show).
		AssertOK().
		AssertInertia("PageTypes/Show").
		AssertProp("type.name", "News").
		AssertProp("versions.total", 1).
		AssertProp("version.id", created.ActiveVersionID).
		AssertProp("canManage", true)

	versions := client.GetJSON("/api/v1/sites/"+site+"/page-types/"+created.ID+"/versions").
		AssertOK().
		AssertJSONPath("total", 1).
		JSON[pageTypeVersionListJSON]()
	revision := versions.Items[0].Revision

	client.From(show).Put(show, url.Values{
		"name":     {"Article"},
		"layout":   {"base"},
		"revision": {strconv.FormatInt(revision, 10)},
	}).AssertRedirect(show)

	client.GetJSON("/api/v1/sites/"+site+"/page-types/"+created.ID).
		AssertOK().
		AssertJSONPath("name", "Article").
		AssertJSONPath("active_version_id", created.ActiveVersionID)

	member := newMember(t, client, "member@example.com")
	grantMembership(t, client, site, member.ID)
	client.ActingAs(member).Get(show).
		AssertOK().
		AssertInertia("PageTypes/Show").
		AssertProp("canManage", false)
}

func TestAPageTypeIsValidatedAndUnique(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	base := "/api/v1/sites/" + site + "/page-types"

	client.PostJSON(base, map[string]any{"name": "News", "layout": "base"}).AssertStatus(201)

	client.PostJSON(base, map[string]any{"name": "News", "layout": "base"}).
		AssertStatus(409).
		AssertJSONPath("code", "name_taken")

	client.PostJSON(base, map[string]any{
		"name": "Article", "layout": "base",
		"variables": []map[string]string{{"key": "Bad Key", "label": "Bad"}},
	}).AssertStatus(422)

	client.PostJSON(base, map[string]any{
		"name": "Article", "layout": "base",
		"variables": []map[string]string{{"key": "lead", "label": "Lead", "type": "video"}},
	}).AssertStatus(422)

	client.PostJSON(base, map[string]any{
		"name": "Article", "layout": "base",
		"variables": []map[string]string{
			{"key": "lead", "label": "Lead"},
			{"key": "lead", "label": "Again"},
		},
	}).AssertStatus(422)

	client.From("/sites/"+site+"/page-types").Post("/sites/"+site+"/page-types", url.Values{
		"name": {" "},
	}).AssertRedirectBackWithErrors("name")
}

func TestAMemberCannotManagePageTypes(t *testing.T) {
	client := tests.New(t)
	member := newMember(t, client, "member@example.com")
	site := createSite(t, client, "Site A", "site-a.localhost")
	grantMembership(t, client, site, member.ID)

	memberClient := client.ActingAs(member)
	memberClient.Get("/sites/"+site+"/page-types").
		AssertOK().
		AssertInertia("PageTypes/Index").
		AssertProp("canManage", false)

	memberClient.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]string{
		"name": "News", "layout": "base",
	}).AssertStatus(403)

	memberClient.GetJSON("/api/v1/sites/" + site + "/page-types").AssertOK()
	memberClient.DeleteJSON("/api/v1/sites/" + site + "/page-types/00000000-0000-0000-0000-000000000000").
		AssertStatus(403)

	guest := tests.New(t)
	guest.GetJSON("/api/v1/sites/" + site + "/page-types").AssertStatus(401)
	guest.Get("/sites/" + site + "/page-types").AssertRedirect("/login")
}

func TestAPageTypeVariableKeepsItsDefault(t *testing.T) {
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
	if len(created.Variables) != 1 || created.Variables[0].Default != "Write a lead" {
		t.Fatalf("variables = %+v, want the default", created.Variables)
	}

	versions := client.GetJSON("/api/v1/sites/" + site + "/page-types/" + created.ID + "/versions").
		AssertOK().
		JSON[pageTypeVersionListJSON]()
	if len(versions.Items) != 1 || versions.Items[0].Variables[0].Default != "Write a lead" {
		t.Fatalf("version variables = %+v, want the default", versions.Items)
	}

	fork := client.PostJSON("/api/v1/sites/"+site+"/page-types/"+created.ID+"/versions", map[string]any{
		"from_version_id": created.ActiveVersionID,
	}).AssertStatus(201).JSON[pageTypeVersionJSON]()
	if len(fork.Variables) != 1 || fork.Variables[0].Default != "Write a lead" {
		t.Fatalf("fork variables = %+v, want the default copied", fork.Variables)
	}
}

func TestPageTypeVariablesCanBeGrouped(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	base := "/api/v1/sites/" + site + "/page-types"

	created := client.PostJSON(base, map[string]any{
		"name": "Landing", "layout": "base",
		"variables": []map[string]string{
			{"key": "lead", "label": "Lead"},
			{"key": "image", "label": "Image", "type": "image", "group": " Slider "},
			{"key": "title", "label": "Title", "type": "text", "group": "Slider"},
			{"key": "link", "label": "Link", "type": "text", "group": "Slider"},
			{"key": "footer", "label": "Footer"},
		},
	}).AssertStatus(201).JSON[pageTypeJSON]()

	if len(created.Variables) != 5 || created.Variables[0].Group != "" ||
		created.Variables[1].Group != "Slider" || created.Variables[3].Group != "Slider" ||
		created.Variables[4].Group != "" {
		t.Fatalf("variables = %+v, want the Slider group kept together", created.Variables)
	}

	client.PostJSON(base, map[string]any{
		"name": "Split", "layout": "base",
		"variables": []map[string]string{
			{"key": "image", "label": "Image", "group": "Slider"},
			{"key": "lead", "label": "Lead"},
			{"key": "title", "label": "Title", "group": "Slider"},
		},
	}).AssertStatus(422)

	client.PostJSON(base, map[string]any{
		"name": "Nested", "layout": "base",
		"variables": []map[string]any{{
			"key": "slider", "label": "Slider", "type": "array",
			"settings": map[string]any{"fields": []map[string]string{
				{"key": "image", "label": "Image", "type": "image", "group": "Slider"},
			}},
		}},
	}).AssertStatus(422)

	long := make([]byte, 101)
	for i := range long {
		long[i] = 'a'
	}
	client.PostJSON(base, map[string]any{
		"name": "Long", "layout": "base",
		"variables": []map[string]string{
			{"key": "lead", "label": "Lead", "group": string(long)},
		},
	}).AssertStatus(422)
}

func TestAVersionFillsTheVariablesOfItsType(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]any{
		"name": "News", "layout": "base",
		"variables": []map[string]string{
			{"key": "lead", "label": "Lead"},
			{"key": "body", "label": "Body"},
		},
	}).AssertStatus(201).JSON[pageTypeJSON]()

	page, version := createPage(t, client, site, "/news/hello", "Hello")

	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": created.ID,
	}).AssertOK().AssertJSONPath("type_id", created.ID)

	saved := client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title":    "Hello",
		"seo":      map[string]string{"title": "", "description": ""},
		"revision": 1,
		"variables": map[string]string{
			"lead": "First line",
			"body": "The rest",
		},
	}).AssertOK().JSON[versionJSON]()
	if saved.Variables["lead"] != "First line" || saved.Variables["body"] != "The rest" {
		t.Fatalf("variables = %+v", saved.Variables)
	}

	var storedLead string
	if err := db.SelectOneInto(client.Context(), &storedLead,
		`SELECT variables->>'lead' FROM page_versions WHERE id = $1`, version); err != nil {
		t.Fatalf("reading the stored variables: %v", err)
	}
	if storedLead != "First line" {
		t.Fatalf("stored lead = %q", storedLead)
	}

	client.Get("/sites/"+site+"/pages/"+page+"?version="+version).
		AssertOK().
		AssertInertia("Pages/Show").
		AssertProp("page.type_id", created.ID).
		AssertProp("types.total", 1).
		AssertProp("version.variables.lead", "First line")

	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+version, map[string]any{
		"title":     "Hello",
		"seo":       map[string]string{},
		"revision":  2,
		"variables": map[string]string{"unknown": "x"},
	}).AssertStatus(422)

	fork := client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions", map[string]any{
		"from_version_id": version,
	}).AssertStatus(201).JSON[versionJSON]()
	if fork.Variables["lead"] != "First line" {
		t.Fatalf("fork variables = %+v, want a copy", fork.Variables)
	}

	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": nil,
	}).AssertOK().AssertJSONPath("type_id", nil)
}

func TestAPageTypeFromAnotherSiteCannotBeAssigned(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	first := createSite(t, client, "Site A", "site-a.localhost")
	second := createSite(t, client, "Site B", "site-b.localhost")

	created := client.PostJSON("/api/v1/sites/"+first+"/page-types", map[string]string{
		"name": "News", "layout": "base",
	}).AssertStatus(201).JSON[pageTypeJSON]()

	client.GetJSON("/api/v1/sites/" + second + "/page-types/" + created.ID).AssertStatus(404)

	page, _ := createPage(t, client, second, "/about", "About")
	client.PatchJSON("/api/v1/sites/"+second+"/pages/"+page, map[string]any{
		"type_id": created.ID,
	}).AssertStatus(404)
}

func TestDeletingAPageTypeInUseIsRefused(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	created := client.PostJSON("/api/v1/sites/"+site+"/page-types", map[string]string{
		"name": "News", "layout": "base",
	}).AssertStatus(201).JSON[pageTypeJSON]()

	page, _ := createPage(t, client, site, "/news", "News")
	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{
		"type_id": created.ID,
	}).AssertOK()

	client.DeleteJSON("/api/v1/sites/"+site+"/page-types/"+created.ID).
		AssertStatus(409).
		AssertJSONPath("code", "type_in_use")

	client.PatchJSON("/api/v1/sites/"+site+"/pages/"+page, map[string]any{"type_id": nil}).AssertOK()
	client.DeleteJSON("/api/v1/sites/" + site + "/page-types/" + created.ID).AssertStatus(204)
	client.AssertDatabaseMissing("page_types", db.Values{"id": created.ID})
}
