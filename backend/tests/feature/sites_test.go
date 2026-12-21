package feature_test

import (
	"net/url"
	"testing"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/tests"
)

func TestAGuestCannotSeeSites(t *testing.T) {
	client := tests.New(t)

	client.Get("/sites").AssertRedirect("/login")
	client.GetJSON("/api/v1/sites").AssertStatus(401)
}

func TestAnAdminCreatesASite(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)

	client.Post("/sites", url.Values{
		"name": {"Site A"},
		"host": {"Site-A.LocalHost"},
	}).AssertRedirectContains("/sites/")

	client.AssertDatabaseHas("sites", db.Values{"name": "Site A"})
	client.AssertDatabaseHas("site_domains", db.Values{"host": "site-a.localhost"})
	client.AssertDatabaseHas("memberships", db.Values{"user_id": admin.ID})

	client.Get("/sites").
		AssertOK().
		AssertInertia("Sites/Index").
		AssertProp("sites.total", 1).
		AssertProp("sites.items.0.name", "Site A").
		AssertProp("sites.items.0.host", "site-a.localhost").
		AssertProp("panelSites.0.name", "Site A").
		AssertProp("panelSites.0.host", "site-a.localhost").
		AssertProp("canManage", true)
}

func TestTheAPICreatesAndListsSites(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)

	client.PostJSON("/api/v1/sites", map[string]string{
		"name": "Site A",
		"host": "site-a.localhost",
	}).AssertStatus(201).
		AssertJSONPath("name", "Site A").
		AssertJSONPath("host", "site-a.localhost")

	client.GetJSON("/api/v1/sites").
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("items.0.name", "Site A")
}

func TestASiteNameAndHostAreValidated(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)

	client.From("/sites").Post("/sites", url.Values{
		"name": {""},
		"host": {""},
	}).AssertRedirectBackWithErrors("name", "host")

	client.PostJSON("/api/v1/sites", map[string]string{
		"name": "",
		"host": "",
	}).AssertStatus(422)

	client.From("/sites").Post("/sites", url.Values{
		"name": {"Site A"},
		"host": {"not a host"},
	}).AssertRedirectBackWithErrors("host")
}

func TestAHostBelongsToOneSite(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)

	createSite(t, client, "Site A", "site-a.localhost")

	client.From("/sites").Post("/sites", url.Values{
		"name": {"Site B"},
		"host": {"SITE-A.localhost"},
	}).AssertRedirectBackWithErrors("host")

	client.PostJSON("/api/v1/sites", map[string]string{
		"name": "Site B",
		"host": "site-a.localhost",
	}).AssertStatus(409).
		AssertJSONPath("code", "host_taken")
}

func TestAMemberSeesOnlyTheirSites(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)

	mine := createSite(t, client, "Mine", "mine.localhost")
	createSite(t, client, "Somebody else", "other.localhost")

	member := newMember(t, client, "member@example.com")
	grantMembership(t, client, mine, member.ID)

	client = client.ActingAs(member)

	client.Get("/sites").
		AssertOK().
		AssertInertia("Sites/Index").
		AssertProp("sites.total", 1).
		AssertProp("sites.items.0.id", mine).
		AssertProp("panelSites.0.id", mine).
		AssertProp("canManage", false)

	client.GetJSON("/api/v1/sites").
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("items.0.id", mine)

	client.Get("/sites/" + mine).AssertOK()
	client.GetJSON("/api/v1/sites/" + mine).AssertOK()
}

func TestAMemberCannotSeeAnotherSite(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	other := createSite(t, client, "Somebody else", "other.localhost")

	member := newMember(t, client, "member@example.com")
	client = client.ActingAs(member)

	client.Get("/sites/" + other).AssertStatus(404)
	client.GetJSON("/api/v1/sites/"+other).AssertStatus(404).AssertJSONPath("code", "not_found")
}

func TestAMemberCannotManageSites(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	member := newMember(t, client, "member@example.com")
	grantMembership(t, client, site, member.ID)
	client = client.ActingAs(member)

	client.Post("/sites", url.Values{
		"name": {"Site B"},
		"host": {"site-b.localhost"},
	}).AssertStatus(403)

	client.PostJSON("/api/v1/sites", map[string]string{
		"name": "Site B",
		"host": "site-b.localhost",
	}).AssertStatus(403).AssertJSONPath("code", "forbidden")

	client.Delete("/sites/" + site).AssertStatus(403)

	client.Post("/sites/"+site+"/domains", url.Values{
		"host": {"blog.example.com"},
	}).AssertStatus(403)
}

func TestASiteIsRenamedAndDeleted(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	client.Patch("/sites/"+site, url.Values{
		"name": {"Renamed"},
	}).AssertRedirectContains("/sites/")

	client.AssertDatabaseHas("sites", db.Values{"id": site, "name": "Renamed"})

	client.Delete("/sites/" + site).AssertRedirect("/sites")

	client.AssertDatabaseMissing("sites", db.Values{"id": site})
	client.AssertDatabaseMissing("site_domains", db.Values{"site_id": site})
}

func TestTheAPIAnswers404ForAnUnknownSite(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)

	client.GetJSON("/api/v1/sites/"+uuid.NewV7().String()).
		AssertStatus(404).
		AssertJSONPath("code", "not_found")
}

func TestDomainsAreAddedAndRemoved(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	client.From("/sites/"+site).
		Post("/sites/"+site+"/domains", url.Values{"host": {"Blog.Example.com"}}).
		AssertRedirectBack()

	client.AssertDatabaseHas("site_domains", db.Values{
		"site_id": site,
		"host":    "blog.example.com",
	})

	client.Delete("/sites/" + site + "/domains/" + "blog.example.com").
		AssertRedirect("/sites/" + site)

	client.AssertDatabaseMissing("site_domains", db.Values{
		"site_id": site,
		"host":    "blog.example.com",
	})
}

func TestTheLastDomainIsKept(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	client.From("/sites/" + site).
		Delete("/sites/" + site + "/domains/" + "site-a.localhost").
		AssertRedirectBackWithErrors("host")

	client.AssertDatabaseHas("site_domains", db.Values{"host": "site-a.localhost"})
}

func TestTheAPIAnswersDomainConflictsWithCodes(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)
	site := createSite(t, client, "Site A", "site-a.localhost")

	client.PostJSON("/api/v1/sites/"+site+"/domains", map[string]string{
		"host": "site-a.localhost",
	}).AssertStatus(409).AssertJSONPath("code", "host_taken")

	client.PostJSON("/api/v1/sites/"+site+"/domains", map[string]string{
		"host": "blog.example.com",
	}).AssertStatus(201).AssertJSONPath("host", "blog.example.com")

	client.DeleteJSON("/api/v1/sites/" + site + "/domains/blog.example.com").AssertNoContent()

	client.GetJSON("/api/v1/sites/"+site+"/domains").
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("items.0.host", "site-a.localhost")

	client.DeleteJSON("/api/v1/sites/"+site+"/domains/site-a.localhost").
		AssertStatus(409).
		AssertJSONPath("code", "last_domain")
}

func createSite(t *testing.T, client *laraveltest.Client, name, host string) string {
	t.Helper()

	id := uuid.NewV7().String()
	ctx := client.Context()
	if _, err := db.Exec(ctx, `INSERT INTO sites (id, name) VALUES ($1, $2)`, id, name); err != nil {
		t.Fatalf("creating the site: %v", err)
	}
	if _, err := db.Exec(ctx,
		`INSERT INTO site_domains (host, site_id) VALUES ($1, $2)`, host, id); err != nil {
		t.Fatalf("creating the domain: %v", err)
	}

	return id
}

// newMember creates a user who may enter the panel but does not manage the
// workspace; only an admin role carries site:manage.
func newMember(t *testing.T, client *laraveltest.Client, email string) *models.User {
	t.Helper()

	user := newUser(t, client, email, true, "")
	ctx := client.Context()

	if _, err := db.Exec(ctx, `
		INSERT INTO roles (name, description) VALUES ('member', 'Panel member')
		ON CONFLICT (name) DO NOTHING`); err != nil {
		t.Fatalf("creating the member role: %v", err)
	}
	if _, err := db.Exec(ctx, `
		INSERT INTO role_permissions (role_id, permission_id)
		SELECT r.id, p.id FROM roles r, permissions p
		WHERE r.name = 'member' AND p.name = $1
		ON CONFLICT DO NOTHING`, models.PermissionAdminAccess); err != nil {
		t.Fatalf("granting admin:access: %v", err)
	}
	if _, err := db.Exec(ctx, `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id FROM roles WHERE name = 'member'`, user.ID); err != nil {
		t.Fatalf("granting the member role: %v", err)
	}

	return user
}

func grantMembership(t *testing.T, client *laraveltest.Client, siteID, userID string) {
	t.Helper()

	if _, err := db.Exec(client.Context(),
		`INSERT INTO memberships (site_id, user_id) VALUES ($1, $2)`, siteID, userID); err != nil {
		t.Fatalf("granting membership: %v", err)
	}
}
