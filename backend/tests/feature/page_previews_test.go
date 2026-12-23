package feature_test

import (
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/support/preview"
	"github.com/igorkrosh/root-cms/backend/tests"
)

type previewLinkJSON struct {
	URL       string    `json:"url"`
	Path      string    `json:"path"`
	ExpiresAt time.Time `json:"expires_at"`
}

func TestPreviewLinkRendersAnUnpublishedVersion(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	page, publishedVersion := createPage(t, client, site, "/about", "About us")

	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/publish", map[string]string{
		"version_id": publishedVersion,
	}).AssertOK()

	fork := client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions", map[string]any{
		"from_version_id": publishedVersion,
		"name":            "Unpublished draft",
	}).AssertStatus(201).JSON[versionJSON]()
	client.PutJSON("/api/v1/sites/"+site+"/pages/"+page+"/versions/"+fork.ID, map[string]any{
		"title":     "New version",
		"seo":       map[string]string{"title": "New SEO", "description": "Preview only"},
		"revision":  1,
		"variables": map[string]string{},
	}).AssertOK()

	link := client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/preview", map[string]string{
		"version_id": fork.ID,
	}).AssertStatus(200).JSON[previewLinkJSON]()

	if !strings.HasPrefix(link.URL, "https://site-a.localhost/_preview/") {
		t.Fatalf("preview URL = %q", link.URL)
	}
	if link.Path != strings.TrimPrefix(link.URL, "https://site-a.localhost") {
		t.Fatalf("preview path = %q, URL = %q", link.Path, link.URL)
	}

	guest := client.NewBrowser()
	res := guest.Get(link.URL)
	res.AssertStatus(200).
		AssertSeeHTML("<title>New SEO</title>").
		AssertSeeHTML(`<meta name="robots" content="noindex, nofollow">`).
		AssertSee("New version")
	if got := res.Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	if got := res.Header.Get("X-Robots-Tag"); got != "noindex, nofollow" {
		t.Errorf("X-Robots-Tag = %q, want noindex, nofollow", got)
	}
	if got := res.Header.Get("Referrer-Policy"); got != "no-referrer" {
		t.Errorf("Referrer-Policy = %q, want no-referrer", got)
	}

	guest.Get("https://site-a.localhost/about").
		AssertOK().
		AssertSee("About us").
		AssertDontSee("New version")
}

func TestPreviewLinkRequiresMembership(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	page, version := createPage(t, client, site, "/about", "About us")
	member := newMember(t, client, "member@example.com")

	guest := client.NewBrowser()
	guest.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/preview", map[string]string{
		"version_id": version,
	}).AssertStatus(401)

	outsider := client.ActingAs(member)
	outsider.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/preview", map[string]string{
		"version_id": version,
	}).AssertStatus(404).AssertJSONPath("code", "not_found")

	grantMembership(t, client, site, member.ID)
	outsider.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/preview", map[string]string{
		"version_id": version,
	}).AssertStatus(200)

	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/preview", map[string]string{
		"version_id": uuid.NewV7().String(),
	}).AssertStatus(404).AssertJSONPath("code", "not_found")

	client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/preview", map[string]string{
		"version_id": "not-a-uuid",
	}).AssertStatus(400).AssertJSONPath("code", "invalid_request")
}

func TestPreviewLinkRejectsInvalidTokensAndForeignHosts(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	other := createSite(t, client, "Site B", "site-b.localhost")
	page, version := createPage(t, client, site, "/about", "About us")
	otherPage, otherVersion := createPage(t, client, other, "/other", "Other")

	link := client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/preview", map[string]string{
		"version_id": version,
	}).AssertStatus(200).JSON[previewLinkJSON]()

	guest := client.NewBrowser()
	guest.Get(link.URL).AssertStatus(200)

	token := strings.TrimPrefix(link.Path, "/_preview/")
	last := token[len(token)-1]
	replacement := byte('A')
	if last == 'A' {
		replacement = 'B'
	}
	guest.Get("https://site-a.localhost/_preview/" + token[:len(token)-1] + string(replacement)).
		AssertStatus(404)

	guest.Get("https://site-b.localhost" + link.Path).AssertStatus(404)

	forged, err := preview.Sign("another-secret", preview.Claims{
		SiteID:    uuid.MustParse(site),
		PageID:    uuid.MustParse(page),
		VersionID: uuid.MustParse(version),
		ExpiresAt: time.Now().Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("signing a forged token: %v", err)
	}
	guest.Get("https://site-a.localhost/_preview/" + forged).AssertStatus(404)

	expired, err := preview.Sign("test-preview-secret", preview.Claims{
		SiteID:    uuid.MustParse(site),
		PageID:    uuid.MustParse(page),
		VersionID: uuid.MustParse(version),
		ExpiresAt: client.Now().Add(-time.Second),
	})
	if err != nil {
		t.Fatalf("signing an expired token: %v", err)
	}
	guest.Get("https://site-a.localhost/_preview/" + expired).AssertStatus(404)

	wrongVersion, err := preview.Sign("test-preview-secret", preview.Claims{
		SiteID:    uuid.MustParse(other),
		PageID:    uuid.MustParse(otherPage),
		VersionID: uuid.MustParse(otherVersion),
		ExpiresAt: client.Now().Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("signing a foreign token: %v", err)
	}
	guest.Get("https://site-a.localhost/_preview/" + wrongVersion).AssertStatus(404)

	client.Travel(16 * time.Minute)
	guest.Get(link.URL).AssertStatus(404)
}

func TestPreviewLinkUsesThePreviewTTLSetting(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	page, version := createPage(t, client, site, "/about", "About us")

	seeded := client.GetJSON("/api/v1/settings?search=preview.ttl").
		AssertOK().
		JSON[struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}]()
	client.PatchJSON("/api/v1/settings/"+seeded.Items[0].ID, map[string]any{
		"value": "30m",
	}).AssertOK()

	client = client.Freeze()
	link := client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/preview", map[string]string{
		"version_id": version,
	}).AssertStatus(200).JSON[previewLinkJSON]()

	if got := link.ExpiresAt.Sub(client.Now()); got != 30*time.Minute {
		t.Fatalf("preview expiry = %v from now, want 30m", got)
	}

	guest := client.NewBrowser()
	client.Travel(16 * time.Minute)
	guest.Get(link.URL).AssertStatus(200)

	client.Travel(15 * time.Minute)
	guest.Get(link.URL).AssertStatus(404)
}

func TestPreviewLinkStopsWorkingAfterTheVersionIsDeleted(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")
	page, version := createPage(t, client, site, "/about", "About us")

	link := client.PostJSON("/api/v1/sites/"+site+"/pages/"+page+"/preview", map[string]string{
		"version_id": version,
	}).AssertStatus(200).JSON[previewLinkJSON]()
	guest := client.NewBrowser()
	guest.Get(link.URL).AssertStatus(200)

	client.DeleteJSON("/api/v1/sites/" + site + "/pages/" + page).AssertNoContent()
	guest.Get(link.URL).AssertStatus(404)
}
