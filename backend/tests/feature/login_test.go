package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/tests"
)

func TestAGuestIsSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/login")
}

func TestTheLoginPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
}

func TestAnAdminSignsInThroughTheForm(t *testing.T) {
	client := tests.New(t)
	newUser(t, client, "admin@example.com", true, models.RoleAdmin)

	client.Post("/login", url.Values{
		"email":    {"admin@example.com"},
		"password": {password},
	}).AssertRedirect("/")

	client.Get("/").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("auth.user.email", "admin@example.com")
}

func TestTheProfilePageRenders(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)

	client.Get("/profile").AssertOK().AssertInertia("Profile")
}

func TestAPanelPageForASignedInUserIsNotStored(t *testing.T) {
	client := tests.New(t)
	newUser(t, client, "admin@example.com", true, models.RoleAdmin)

	client.Post("/login", url.Values{
		"email":    {"admin@example.com"},
		"password": {password},
	}).AssertRedirect("/")

	res := client.Get("/").AssertOK()
	if got := res.Header.Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
}

func TestABadPasswordReturnsToTheForm(t *testing.T) {
	client := tests.New(t)
	newUser(t, client, "admin@example.com", true, models.RoleAdmin)

	client.From("/login").Post("/login", url.Values{
		"email":    {"admin@example.com"},
		"password": {"wrong password"},
	}).AssertRedirectBackWithErrors("email")

	client.Get("/login").AssertOK()
	client.Get("/").AssertRedirect("/login")
}

func TestAUserWithoutAdminAccessCannotEnterThePanel(t *testing.T) {
	client := tests.New(t)
	user := newUser(t, client, "member@example.com", true, models.RoleAdmin)

	client.Post("/login", url.Values{
		"email":    {"member@example.com"},
		"password": {password},
	}).AssertRedirect("/")

	// Losing the permission ends access on the next request, without a
	// re-login: the gate reads the database every time.
	if _, err := db.Exec(client.Context(), `DELETE FROM user_roles WHERE user_id = $1`, user.ID); err != nil {
		t.Fatalf("revoking the role: %v", err)
	}

	client.Get("/").AssertStatus(403)
}

func TestSigningOutReturnsToTheLoginPage(t *testing.T) {
	client := tests.New(t)
	newUser(t, client, "admin@example.com", true, models.RoleAdmin)

	client.Post("/login", url.Values{
		"email":    {"admin@example.com"},
		"password": {password},
	}).AssertRedirect("/")

	client.Post("/logout", url.Values{}).AssertRedirect("/login")
	client.Get("/").AssertRedirect("/login")
}

func TestAWebRouteAnswersJSONToAClientThatAsksForIt(t *testing.T) {
	client := tests.New(t)

	client.WithHeader("Accept", "application/json").
		PostJSON("/login", map[string]string{
			"email":    "nobody@example.com",
			"password": password,
		}).
		AssertStatus(401).
		AssertJSON(map[string]string{
			"code":    "invalid_credentials",
			"message": "wrong email or password",
		})
}

// Inertia posts a JSON body with Accept: application/json, the same as an API
// client; only X-Inertia tells the two apart. These tests keep that difference
// honest.
func TestTheInertiaFormSignsIn(t *testing.T) {
	client := tests.New(t)
	newUser(t, client, "admin@example.com", true, models.RoleAdmin)

	client.WithHeader("Accept", "application/json").
		WithHeader("X-Inertia", "true").
		PostJSON("/login", map[string]string{
			"email":    "admin@example.com",
			"password": password,
		}).AssertRedirect("/")

	client.Get("/").AssertOK().AssertInertia("Dashboard")
}

func TestTheInertiaFormReportsAFailedLogin(t *testing.T) {
	client := tests.New(t)
	newUser(t, client, "admin@example.com", true, models.RoleAdmin)

	client.WithHeader("Accept", "application/json").
		WithHeader("X-Inertia", "true").
		PostJSON("/login", map[string]string{
			"email":    "admin@example.com",
			"password": "wrong password",
		}).
		AssertStatus(422).
		AssertJSONPath("errors.email.0", "wrong email or password")
}

func TestTheInertiaFormReportsEmptyFields(t *testing.T) {
	client := tests.New(t)

	client.WithHeader("Accept", "application/json").
		WithHeader("X-Inertia", "true").
		PostJSON("/login", map[string]string{
			"email":    "",
			"password": "",
		}).
		AssertStatus(422).
		AssertJSONPath("errors.email.0", "email and password are required")
}
