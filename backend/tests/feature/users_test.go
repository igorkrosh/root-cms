package feature_test

import (
	"net/url"
	"testing"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/tests"
)

func TestUsersRequireTheUsersManagePermission(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	target := newUser(t, client, "target@example.com", true, models.RoleUser)
	member := newMember(t, client, "member@example.com")
	regular := newUser(t, client, "user@example.com", true, models.RoleUser)

	client.Get("/users").AssertRedirect("/login")
	client.GetJSON("/api/v1/users").AssertStatus(401)

	client = client.ActingAs(member)
	client.Get("/users").AssertStatus(403)
	client.GetJSON("/api/v1/users").AssertStatus(403)
	client.PostJSON("/api/v1/users", map[string]any{
		"email":    "new@example.com",
		"password": password,
		"role":     models.RoleUser,
	}).AssertStatus(403)
	client.PatchJSON("/api/v1/users/"+target.ID, map[string]any{
		"email":     target.Email,
		"role":      models.RoleUser,
		"is_active": false,
	}).AssertStatus(403)

	client = client.ActingAs(regular)
	client.Get("/users").AssertStatus(403)
	client.GetJSON("/api/v1/users").AssertStatus(403)

	client = client.ActingAs(admin)
	client.Get("/users").AssertOK().AssertInertia("Users/Index")
}

func TestAPublicUserCannotSignInToThePanel(t *testing.T) {
	client := tests.New(t)
	newUser(t, client, "public@example.com", true, models.RoleUser)

	client.PostJSON("/api/auth/login", map[string]string{
		"email":    "public@example.com",
		"password": password,
	}).AssertStatus(403).
		AssertJSONPath("code", "no_access")
}

func TestAnAdminListsAndCreatesUsers(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)

	client.Get("/users").
		AssertOK().
		AssertInertia("Users/Index").
		AssertProp("users.total", 1).
		AssertProp("users.items.0.email", "admin@example.com").
		AssertProp("users.items.0.role", models.RoleAdmin).
		AssertProp("users.items.0.is_active", true)

	client.GetJSON("/api/v1/users").
		AssertOK().
		AssertJSONPath("total", 1).
		AssertJSONPath("items.0.email", "admin@example.com").
		AssertJSONPath("items.0.role", models.RoleAdmin)

	client.PostJSON("/api/v1/users", map[string]any{
		"email":    "Public@Example.com",
		"password": password,
		"role":     models.RoleUser,
	}).AssertStatus(201).
		AssertJSONPath("email", "public@example.com").
		AssertJSONPath("role", models.RoleUser).
		AssertJSONPath("is_active", true)

	public := userByEmail(t, client, "public@example.com")
	if !hash.Check(password, public.Password) {
		t.Error("the stored password does not match the submitted one")
	}
	if role := userRole(t, client, public.ID); role != models.RoleUser {
		t.Errorf("public user role = %q, want %q", role, models.RoleUser)
	}

	client.From("/users").Post("/users", url.Values{
		"email":    {"Second@Example.com"},
		"password": {password},
		"role":     {models.RoleAdmin},
	}).AssertRedirect("/users")

	second := userByEmail(t, client, "second@example.com")
	if role := userRole(t, client, second.ID); role != models.RoleAdmin {
		t.Errorf("second user role = %q, want %q", role, models.RoleAdmin)
	}

	client.GetJSON("/api/v1/users").
		AssertOK().
		AssertJSONPath("total", 3).
		AssertJSONFragment(map[string]any{
			"id":        public.ID,
			"email":     "public@example.com",
			"role":      models.RoleUser,
			"is_active": true,
		}).
		AssertJSONFragment(map[string]any{
			"id":        second.ID,
			"email":     "second@example.com",
			"role":      models.RoleAdmin,
			"is_active": true,
		})
}

func TestUserInputIsValidated(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)

	client.From("/users").Post("/users", url.Values{
		"email":    {"admin@example.com"},
		"password": {password},
		"role":     {models.RoleUser},
	}).AssertRedirectBackWithErrors("email")

	client.From("/users").Post("/users", url.Values{
		"email":    {"short@example.com"},
		"password": {"too short"},
		"role":     {models.RoleUser},
	}).AssertRedirectBackWithErrors("password")

	client.From("/users").Post("/users", url.Values{
		"email":    {"role@example.com"},
		"password": {password},
		"role":     {"owner"},
	}).AssertRedirectBackWithErrors("role")

	client.PostJSON("/api/v1/users", map[string]any{
		"email":    "admin@example.com",
		"password": password,
		"role":     models.RoleUser,
	}).AssertStatus(409).
		AssertJSONPath("code", "email_taken")

	client.PostJSON("/api/v1/users", map[string]any{
		"email":    "invalid@example.com",
		"password": "too short",
		"role":     models.RoleUser,
	}).AssertStatus(422)

	client.PostJSON("/api/v1/users", map[string]any{
		"email":    "invalid@example.com",
		"password": password,
		"role":     "owner",
	}).AssertStatus(422)

	second := newUser(t, client, "second@example.com", true, models.RoleUser)
	client.PatchJSON("/api/v1/users/"+second.ID, map[string]any{
		"email":     "admin@example.com",
		"role":      models.RoleUser,
		"is_active": true,
	}).AssertStatus(409).
		AssertJSONPath("code", "email_taken")

	client.PatchJSON("/api/v1/users/"+uuid.NewV7().String(), map[string]any{
		"email":     "gone@example.com",
		"role":      models.RoleUser,
		"is_active": true,
	}).AssertStatus(404).
		AssertJSONPath("code", "not_found")
}

func TestAnAdminEditsAUser(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	target := newUser(t, client, "target@example.com", true, models.RoleUser)
	client = client.ActingAs(admin)

	original := userByEmail(t, client, "target@example.com")
	insertSession(t, client, original.ID, "session-one")

	newPassword := "a different strong password"
	client.Patch("/users/"+target.ID, url.Values{
		"email":     {"renamed@example.com"},
		"password":  {newPassword},
		"role":      {models.RoleAdmin},
		"is_active": {"false"},
	}).AssertRedirect("/users")

	updated := userByEmail(t, client, "renamed@example.com")
	if updated.IsActive {
		t.Error("the user is still active after being blocked")
	}
	if updated.Password == original.Password || !hash.Check(newPassword, updated.Password) {
		t.Error("the password was not replaced")
	}
	if role := userRole(t, client, updated.ID); role != models.RoleAdmin {
		t.Errorf("updated role = %q, want %q", role, models.RoleAdmin)
	}
	if count := userRoleCount(t, client, updated.ID); count != 1 {
		t.Errorf("user has %d role rows, want 1", count)
	}
	if count := sessionCount(t, client, updated.ID); count != 0 {
		t.Errorf("user has %d sessions after the password change, want 0", count)
	}

	keptHash := updated.Password
	client.Patch("/users/"+target.ID, url.Values{
		"email":     {"renamed@example.com"},
		"password":  {""},
		"role":      {models.RoleUser},
		"is_active": {"true"},
	}).AssertRedirect("/users")

	restored := userByEmail(t, client, "renamed@example.com")
	if !restored.IsActive {
		t.Error("the user is still blocked")
	}
	if restored.Password != keptHash {
		t.Error("an empty password field changed the stored password")
	}
	if role := userRole(t, client, restored.ID); role != models.RoleUser {
		t.Errorf("restored role = %q, want %q", role, models.RoleUser)
	}

	client.PatchJSON("/api/v1/users/"+target.ID, map[string]any{
		"email":     "api@example.com",
		"password":  "",
		"role":      models.RoleAdmin,
		"is_active": true,
	}).AssertOK().
		AssertJSONPath("email", "api@example.com").
		AssertJSONPath("role", models.RoleAdmin).
		AssertJSONPath("is_active", true)

	if count := userRoleCount(t, client, target.ID); count != 1 {
		t.Errorf("user has %d role rows, want 1", count)
	}
}

func TestTheLastAdminAndOwnAccountAreProtected(t *testing.T) {
	client := tests.New(t)
	admin := newUser(t, client, "admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(admin)

	client.PatchJSON("/api/v1/users/"+admin.ID, map[string]any{
		"email":     admin.Email,
		"role":      models.RoleUser,
		"is_active": true,
	}).AssertStatus(409).
		AssertJSONPath("code", "last_admin")

	client.PatchJSON("/api/v1/users/"+admin.ID, map[string]any{
		"email":     admin.Email,
		"role":      models.RoleAdmin,
		"is_active": false,
	}).AssertStatus(409).
		AssertJSONPath("code", "self_block")

	stillAdmin := userByEmail(t, client, "admin@example.com")
	if role := userRole(t, client, stillAdmin.ID); role != models.RoleAdmin {
		t.Errorf("admin role = %q after a rejected demotion, want %q", role, models.RoleAdmin)
	}
	if !stillAdmin.IsActive {
		t.Error("the admin was blocked by a rejected edit")
	}

	second := newUser(t, client, "second-admin@example.com", true, models.RoleAdmin)
	client = client.ActingAs(second)
	client.PatchJSON("/api/v1/users/"+admin.ID, map[string]any{
		"email":     admin.Email,
		"role":      models.RoleAdmin,
		"is_active": false,
	}).AssertOK().
		AssertJSONPath("is_active", false)

	blocked := userByEmail(t, client, "admin@example.com")
	if blocked.IsActive {
		t.Error("the first admin is still active")
	}
}

func userByEmail(t *testing.T, client *laraveltest.Client, email string) models.User {
	t.Helper()

	user, err := model.Query[models.User]().WhereEq("email", email).First(client.Context())
	if err != nil {
		t.Fatalf("finding the user %q: %v", email, err)
	}

	return user
}

func userRole(t *testing.T, client *laraveltest.Client, userID string) string {
	t.Helper()

	role, err := db.SelectOne[string](client.Context(), `
		SELECT r.name
		FROM user_roles ur
		JOIN roles r ON r.id = ur.role_id
		WHERE ur.user_id = ?`, userID)
	if err != nil {
		t.Fatalf("reading the role of user %s: %v", userID, err)
	}

	return role
}

func userRoleCount(t *testing.T, client *laraveltest.Client, userID string) int64 {
	t.Helper()

	count, err := db.SelectOne[int64](client.Context(),
		`SELECT count(*) FROM user_roles WHERE user_id = ?`, userID)
	if err != nil {
		t.Fatalf("counting the roles of user %s: %v", userID, err)
	}

	return count
}

func insertSession(t *testing.T, client *laraveltest.Client, userID, id string) {
	t.Helper()

	if _, err := db.Exec(client.Context(), `
		INSERT INTO sessions (id, user_id, payload, last_activity)
		VALUES (?, ?, 'payload', now())`, id, userID); err != nil {
		t.Fatalf("inserting a session: %v", err)
	}
}

func sessionCount(t *testing.T, client *laraveltest.Client, userID string) int64 {
	t.Helper()

	count, err := db.SelectOne[int64](client.Context(),
		`SELECT count(*) FROM sessions WHERE user_id = ?`, userID)
	if err != nil {
		t.Fatalf("counting sessions of user %s: %v", userID, err)
	}

	return count
}
