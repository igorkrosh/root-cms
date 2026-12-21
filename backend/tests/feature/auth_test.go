package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/tests"
)

const password = "correct horse battery staple"

// newUser creates an account with the named role; an empty role leaves the
// user without permissions.
func newUser(t *testing.T, client *laraveltest.Client, email string, active bool, role string) *models.User {
	t.Helper()

	ctx := client.Context()
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		t.Fatalf("hashing the password: %v", err)
	}

	user := models.User{Email: email, Password: hashed, IsActive: active}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatalf("creating the user: %v", err)
	}

	if role != "" {
		if _, err := db.Exec(ctx, `
			INSERT INTO user_roles (user_id, role_id)
			SELECT $1, id FROM roles WHERE name = $2`, user.ID, role); err != nil {
			t.Fatalf("granting the role: %v", err)
		}
	}

	return &user
}

func TestAnAdminLogsInAndReadsTheSession(t *testing.T) {
	client := tests.New(t)
	user := newUser(t, client, "admin@example.com", true, models.RoleAdmin)

	client.PostJSON("/api/auth/login", map[string]string{
		"email":    " Admin@Example.com ",
		"password": password,
	}).
		AssertOK().
		AssertJSON(map[string]any{
			"user":        map[string]string{"id": user.ID, "email": "admin@example.com"},
			"permissions": []string{models.PermissionAdminAccess},
		})

	client.GetJSON("/api/auth/me").
		AssertOK().
		AssertJSONPath("user.email", "admin@example.com")
}

func TestAWrongPasswordIsRejected(t *testing.T) {
	client := tests.New(t)
	newUser(t, client, "admin@example.com", true, models.RoleAdmin)

	client.PostJSON("/api/auth/login", map[string]string{
		"email":    "admin@example.com",
		"password": "wrong password",
	}).AssertStatus(401)

	client.GetJSON("/api/auth/me").AssertStatus(401)
}

func TestAnUnknownEmailIsRejected(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/auth/login", map[string]string{
		"email":    "nobody@example.com",
		"password": password,
	}).AssertStatus(401)
}

func TestAnInactiveAdminCannotLogIn(t *testing.T) {
	client := tests.New(t)
	newUser(t, client, "gone@example.com", false, models.RoleAdmin)

	client.PostJSON("/api/auth/login", map[string]string{
		"email":    "gone@example.com",
		"password": password,
	}).AssertStatus(401)
}

func TestAUserWithoutTheAdminPermissionGets403AndNoSession(t *testing.T) {
	client := tests.New(t)
	newUser(t, client, "member@example.com", true, "")

	client.PostJSON("/api/auth/login", map[string]string{
		"email":    "member@example.com",
		"password": password,
	}).AssertStatus(403)

	client.GetJSON("/api/auth/me").AssertStatus(401)
}

func TestLoginIsRateLimitedPerAccount(t *testing.T) {
	client := tests.New(t)

	attacker := client.WithIP("203.0.113.7")
	for range 20 {
		attacker.PostJSON("/api/auth/login", map[string]string{
			"email":    "nobody@example.com",
			"password": password,
		}).AssertStatus(401)
	}

	res := attacker.PostJSON("/api/auth/login", map[string]string{
		"email":    "nobody@example.com",
		"password": password,
	})
	res.AssertStatus(429)
	if res.Header.Get("Retry-After") == "" {
		t.Fatal("a 429 must carry Retry-After")
	}

	// Another account from the same address keeps its own budget.
	attacker.PostJSON("/api/auth/login", map[string]string{
		"email":    "other@example.com",
		"password": password,
	}).AssertStatus(401)

	// Another address does not reset the locked account.
	client.WithIP("198.51.100.9").PostJSON("/api/auth/login", map[string]string{
		"email":    "nobody@example.com",
		"password": password,
	}).AssertStatus(429)
}

func TestASuccessfulLoginClearsTheAttempts(t *testing.T) {
	client := tests.New(t)
	newUser(t, client, "admin@example.com", true, models.RoleAdmin)

	for range 19 {
		client.PostJSON("/api/auth/login", map[string]string{
			"email":    "admin@example.com",
			"password": "wrong password",
		}).AssertStatus(401)
	}

	client.PostJSON("/api/auth/login", map[string]string{
		"email":    "admin@example.com",
		"password": password,
	}).AssertOK()

	// The 20th failure before the success used up the old code's budget;
	// this request is only the first failure after the cleared count.
	client.PostJSON("/api/auth/login", map[string]string{
		"email":    "admin@example.com",
		"password": "wrong password",
	}).AssertStatus(401)
}

func TestLogoutWithoutASessionIsIdempotent(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/api/auth/logout", nil).AssertNoContent()
}

func TestTheAPIErrorContractIncludesACode(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/auth/me").AssertStatus(401).AssertJSON(map[string]string{
		"code":    "unauthorized",
		"message": "Unauthenticated.",
	})
	client.GetJSON("/api/v1/nope").AssertStatus(404).AssertJSON(map[string]string{
		"code":    "not_found",
		"message": "Not Found",
	})
}

func TestLogoutEndsTheSession(t *testing.T) {
	client := tests.New(t)
	newUser(t, client, "admin@example.com", true, models.RoleAdmin)

	client.PostJSON("/api/auth/login", map[string]string{
		"email":    "admin@example.com",
		"password": password,
	}).AssertOK()

	client.PostJSON("/api/auth/logout", nil).AssertNoContent()
	client.GetJSON("/api/auth/me").AssertStatus(401)
}

func TestTheBootstrapCommandCreatesTheFirstAdminOnce(t *testing.T) {
	t.Setenv("ADMIN_EMAIL", "admin@example.com")
	t.Setenv("ADMIN_PASSWORD", password)
	client := tests.New(t)

	client.Command("admin:bootstrap").AssertSuccessful().
		AssertOutputContains("Created the first admin")
	client.Command("admin:bootstrap").AssertSuccessful().
		AssertOutputContains("nothing to do")

	client.AssertDatabaseCount("users", 1)

	client.PostJSON("/api/auth/login", map[string]string{
		"email":    "admin@example.com",
		"password": password,
	}).AssertOK()
}

func TestTheBootstrapCommandRefusesAShortPassword(t *testing.T) {
	t.Setenv("ADMIN_EMAIL", "admin@example.com")
	t.Setenv("ADMIN_PASSWORD", "short")
	client := tests.New(t)

	client.Command("admin:bootstrap").AssertFailed().
		AssertErrorOutputContains("at least 12 characters")
	client.AssertDatabaseCount("users", 0)
}

func TestTheBootstrapCommandPromotesAnExistingAccount(t *testing.T) {
	t.Setenv("ADMIN_EMAIL", "admin@example.com")
	t.Setenv("ADMIN_PASSWORD", password)
	client := tests.New(t)
	newUser(t, client, "admin@example.com", false, "")

	client.Command("admin:bootstrap").AssertSuccessful().
		AssertOutputContains("Created the first admin")
	client.AssertDatabaseCount("users", 1)

	client.PostJSON("/api/auth/login", map[string]string{
		"email":    "admin@example.com",
		"password": password,
	}).AssertOK()
}
