package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/db"

	"github.com/igorkrosh/root-cms/backend/actions"
	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/tests"
)

func TestSettingsRequireTheSettingsManagePermission(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	member := newMember(t, client, "member@example.com")
	regular := newUser(t, client, "user@example.com", true, models.RoleUser)

	client.Get("/settings").AssertRedirect("/login")
	client.GetJSON("/api/v1/settings").AssertStatus(401)

	client = client.ActingAs(member)
	client.Get("/settings").AssertStatus(403)
	client.GetJSON("/api/v1/settings").AssertStatus(403)
	client.PostJSON("/api/v1/settings", map[string]any{
		"name": "Title", "key": "site.title", "value": "Hello", "category": "General",
	}).AssertStatus(403)

	client = client.ActingAs(regular)
	client.Get("/settings").AssertStatus(403)
	client.GetJSON("/api/v1/settings").AssertStatus(403)

	client = client.ActingAs(admin)
	client.Get("/settings").AssertOK().AssertInertia("Settings/Index")
	client.GetJSON("/api/v1/settings").AssertOK()
}

func TestAnAdminCreatesListsUpdatesAndDeletesSettings(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)

	created := client.PostJSON("/api/v1/settings", map[string]any{
		"name":     "Site title",
		"key":      "site.title",
		"value":    "Hello",
		"category": "General",
	}).AssertStatus(201).
		AssertJSONPath("name", "Site title").
		AssertJSONPath("key", "site.title").
		AssertJSONPath("value", "Hello").
		AssertJSONPath("category", "General").
		JSON[struct {
		ID string `json:"id"`
	}]()

	client.AssertDatabaseHas("settings", db.Values{"key": "site.title", "value": "Hello"})

	client.PostJSON("/api/v1/settings", map[string]any{
		"name": "Duplicate", "key": "site.title", "value": "Other", "category": "General",
	}).AssertStatus(409).AssertJSONPath("code", "key_taken")

	client.From("/settings").Post("/settings", url.Values{
		"name":     {"Contact email"},
		"key":      {"contact.email"},
		"value":    {"hello@example.com"},
		"category": {"Contact"},
	}).AssertRedirect("/settings")

	client.GetJSON("/api/v1/settings").
		AssertOK().
		AssertJSONPath("total", 3).
		AssertJSONPath("categories.0", "Contact").
		AssertJSONPath("categories.1", "General").
		AssertJSONPath("categories.2", "Page previews").
		AssertJSONPath("items.0.key", "contact.email")

	client.Get("/settings").
		AssertOK().
		AssertInertia("Settings/Index").
		AssertProp("settings.total", 3).
		AssertProp("settings.items.0.name", "Contact email").
		AssertProp("filters.search", "").
		AssertProp("filters.category", "")

	client.PatchJSON("/api/v1/settings/"+created.ID, map[string]any{
		"value": "A new title",
	}).AssertOK().
		AssertJSONPath("name", "Site title").
		AssertJSONPath("value", "A new title").
		AssertJSONPath("category", "General")

	client.PatchJSON("/api/v1/settings/"+created.ID, map[string]any{
		"name":     "Renamed",
		"key":      "site.name",
		"category": "Brand",
		"value":    "",
	}).AssertOK().
		AssertJSONPath("name", "Renamed").
		AssertJSONPath("key", "site.name").
		AssertJSONPath("value", "").
		AssertJSONPath("category", "Brand")

	client.PatchJSON("/api/v1/settings/"+created.ID, map[string]any{
		"key": "contact.email",
	}).AssertStatus(409).AssertJSONPath("code", "key_taken")

	client.From("/settings").Patch("/settings/"+created.ID, url.Values{
		"name":     {"Edited in panel"},
		"key":      {"site.name"},
		"value":    {"From panel"},
		"category": {"Brand"},
	}).AssertRedirect("/settings")
	client.AssertDatabaseHas("settings", db.Values{"id": created.ID, "name": "Edited in panel", "value": "From panel"})

	contact := client.GetJSON("/api/v1/settings?search=contact.email").
		AssertOK().
		JSON[struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}]()
	client.DeleteJSON("/api/v1/settings/" + contact.Items[0].ID).AssertNoContent()

	client.Delete("/settings/" + created.ID).AssertRedirect("/settings")
	client.DeleteJSON("/api/v1/settings/"+created.ID).
		AssertStatus(404).
		AssertJSONPath("code", "not_found")

	client.DeleteJSON("/api/v1/settings/"+uuid.NewV7().String()).
		AssertStatus(404).
		AssertJSONPath("code", "not_found")
}

func TestSettingsAreValidated(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)

	client.From("/settings").Post("/settings", url.Values{
		"name":     {""},
		"key":      {""},
		"category": {""},
	}).AssertRedirectBackWithErrors("name", "key", "category")

	client.PostJSON("/api/v1/settings", map[string]any{
		"name": "", "key": "", "category": "",
	}).AssertStatus(422)

	client.PostJSON("/api/v1/settings", map[string]any{
		"name":     "Too long key",
		"key":      strings.Repeat("a", 101),
		"category": "General",
	}).AssertStatus(422)

	client.PatchJSON("/api/v1/settings/"+uuid.NewV7().String(), map[string]any{
		"name": "Missing",
	}).AssertStatus(404).AssertJSONPath("code", "not_found")
}

func TestSettingsSearchFilterAndPagination(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)

	settings := []struct {
		name, key, value, category string
	}{
		{"Site title", "site.title", "Hello", "General"},
		{"Banner text", "site.banner", "Welcome", "SEO"},
		{"Contact email", "contact.email", "hello@example.com", "Contact"},
		{"Percent key", "rate_100%", "50", "General"},
	}
	for _, setting := range settings {
		client.PostJSON("/api/v1/settings", map[string]any{
			"name": setting.name, "key": setting.key, "value": setting.value, "category": setting.category,
		}).AssertStatus(201)
	}

	client.GetJSON("/api/v1/settings?search=BANNER").
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("items.0.key", "site.banner").
		AssertJSONPath("categories.0", "Contact").
		AssertJSONPath("categories.2", "Page previews").
		AssertJSONPath("categories.3", "SEO")

	client.GetJSON("/api/v1/settings?search=contact.email").
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("items.0.name", "Contact email")

	client.GetJSON("/api/v1/settings?category=SEO").
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("items.0.name", "Banner text")

	client.GetJSON("/api/v1/settings?search=site&category=General").
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("items.0.key", "site.title")

	client.GetJSON("/api/v1/settings?search=%25").
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("items.0.key", "rate_100%")

	client.GetJSON("/api/v1/settings?limit=2&offset=1").
		AssertOK().
		AssertJSONPath("total", 5).
		AssertJSONPath("items.0.key", "rate_100%").
		AssertJSONPath("items.1.key", "site.title")

	client.Get("/settings?search=banner&category=SEO").
		AssertOK().
		AssertInertia("Settings/Index").
		AssertProp("settings.total", 1).
		AssertProp("filters.search", "banner").
		AssertProp("filters.category", "SEO")
}

func TestSettingsPanelPaginationUsesTwentyPerPage(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)

	for i := range 21 {
		if _, err := db.Exec(client.Context(), `
			INSERT INTO settings (name, key, value, category)
			VALUES ($1, $2, $3, $4)`,
			"Setting", "setting.key."+string(rune('a'+i)), "value", "General"); err != nil {
			t.Fatalf("creating setting %d: %v", i, err)
		}
	}

	client.Get("/settings").
		AssertOK().
		AssertInertia("Settings/Index").
		AssertProp("settings.total", 22).
		AssertProp("pageSize", 20).
		AssertProp("page", 1)

	client.Get("/settings?offset=20").
		AssertOK().
		AssertInertia("Settings/Index").
		AssertProp("page", 2).
		AssertProp("settings.total", 22)
}

func TestPreviewTTLSettingFallsBackToTheCodeDefault(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	ctx := client.Context()

	if value, err := actions.SettingValue(ctx, "missing.key", "fallback"); err != nil || value != "fallback" {
		t.Fatalf("missing setting = %q, %v; want the fallback", value, err)
	}
	if value, err := actions.SettingValue(ctx, actions.PreviewTTLSettingKey, "fallback"); err != nil || value != "15m" {
		t.Fatalf("seeded preview.ttl = %q, %v; want 15m", value, err)
	}

	ttl, err := actions.PreviewTTL(ctx)
	if err != nil || ttl != actions.DefaultPreviewTTL {
		t.Fatalf("preview TTL = %v, %v; want the default 15m", ttl, err)
	}

	seeded := client.GetJSON("/api/v1/settings?search=preview.ttl").
		AssertOK().
		JSON[struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}]()
	id := seeded.Items[0].ID

	client.PatchJSON("/api/v1/settings/"+id, map[string]any{"value": "30m"}).AssertOK()
	if ttl, err := actions.PreviewTTL(ctx); err != nil || ttl != 30*time.Minute {
		t.Fatalf("preview TTL = %v, %v; want 30m", ttl, err)
	}

	for _, value := range []string{"", "not-a-duration", "0s", "-5m"} {
		client.PatchJSON("/api/v1/settings/"+id, map[string]any{"value": value}).AssertOK()
		if ttl, err := actions.PreviewTTL(ctx); err != nil || ttl != actions.DefaultPreviewTTL {
			t.Fatalf("preview TTL for %q = %v, %v; want the default 15m", value, ttl, err)
		}
	}

	client.DeleteJSON("/api/v1/settings/" + id).AssertNoContent()
	if ttl, err := actions.PreviewTTL(ctx); err != nil || ttl != actions.DefaultPreviewTTL {
		t.Fatalf("preview TTL after deleting the setting = %v, %v; want the default 15m", ttl, err)
	}
}
