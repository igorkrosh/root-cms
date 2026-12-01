package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"root-cms/internal/user"
)

type fakeUsers struct {
	found        user.User
	findErr      error
	findCalls    int
	lastEmail    string
	permissions  []string
	adminCount   int64
	created      *user.User
	createdRole  string
	createdEmail string
}

func (f *fakeUsers) FindByEmail(_ context.Context, email string) (user.User, error) {
	f.findCalls++
	f.lastEmail = email
	if f.findErr != nil {
		return user.User{}, f.findErr
	}

	return f.found, nil
}

func (f *fakeUsers) Permissions(_ context.Context, _ uuid.UUID) ([]string, error) {
	return f.permissions, nil
}

func (f *fakeUsers) ActiveAdminCount(_ context.Context) (int64, error) {
	return f.adminCount, nil
}

func (f *fakeUsers) CreateWithRole(
	_ context.Context,
	email, passwordHash, roleName string,
) (user.User, error) {
	f.createdEmail = email
	f.createdRole = roleName
	f.created = &user.User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: passwordHash,
		IsActive:     true,
	}

	return *f.created, nil
}

type fakeSessions struct {
	created    bool
	expiresAt  time.Time
	storedIP   string
	user       user.User
	authErr    error
	authCalls  int
	deleted    []byte
	deleteCall int
}

func (f *fakeSessions) Create(
	_ context.Context,
	_ uuid.UUID,
	_ []byte,
	expiresAt time.Time,
	ip, _ string,
) error {
	f.created = true
	f.expiresAt = expiresAt
	f.storedIP = ip

	return nil
}

func (f *fakeSessions) UserByTokenHash(_ context.Context, _ []byte) (user.User, error) {
	f.authCalls++
	if f.authErr != nil {
		return user.User{}, f.authErr
	}

	return f.user, nil
}

func (f *fakeSessions) Delete(_ context.Context, tokenHash []byte) error {
	f.deleteCall++
	f.deleted = tokenHash

	return nil
}

type fakeCounter struct {
	count int64
	hits  int
}

func (f *fakeCounter) Hit(_ context.Context, _ string, _ time.Duration) (int64, error) {
	f.hits++
	return f.count, nil
}

var testNow = time.Unix(1_700_000_000, 0)

func newTestService(
	t *testing.T,
	users UserRepository,
	sessions SessionRepository,
	counter Counter,
) *Service {
	t.Helper()

	svc, err := NewService(users, sessions, counter, Config{
		SessionTTL:    time.Hour,
		MaxAttempts:   5,
		AttemptWindow: time.Minute,
	})
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}
	svc.now = func() time.Time { return testNow }

	return svc
}

func TestLoginCreatesSession(t *testing.T) {
	hash, err := HashPassword("secret password")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	userID := uuid.New()
	users := &fakeUsers{
		found:       user.User{ID: userID, Email: "admin@example.com", PasswordHash: hash, IsActive: true},
		permissions: []string{PermissionAdminAccess},
	}
	sessions := &fakeSessions{}
	counter := &fakeCounter{count: 1}

	session, token, err := newTestService(t, users, sessions, counter).Login(
		context.Background(), " Admin@Example.com ", "secret password", "127.0.0.1", "test-agent",
	)
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}

	if token == "" {
		t.Fatal("Login() returned an empty token")
	}
	if session.User.ID != userID {
		t.Errorf("session user = %v, want %v", session.User.ID, userID)
	}
	if !session.HasPermission(PermissionAdminAccess) {
		t.Error("session does not hold admin:access")
	}
	if users.lastEmail != "admin@example.com" {
		t.Errorf("looked up %q, want the normalized email", users.lastEmail)
	}
	if !sessions.created {
		t.Fatal("Login() did not create a session")
	}
	if sessions.storedIP != "127.0.0.1" {
		t.Errorf("stored ip = %q, want 127.0.0.1", sessions.storedIP)
	}
	if want := testNow.Add(time.Hour); !sessions.expiresAt.Equal(want) {
		t.Errorf("expires at %v, want %v", sessions.expiresAt, want)
	}
}

func TestLoginRejectsWrongPassword(t *testing.T) {
	hash, err := HashPassword("secret password")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	users := &fakeUsers{
		found:       user.User{ID: uuid.New(), Email: "admin@example.com", PasswordHash: hash, IsActive: true},
		permissions: []string{PermissionAdminAccess},
	}
	sessions := &fakeSessions{}

	_, _, err = newTestService(t, users, sessions, &fakeCounter{count: 1}).Login(
		context.Background(), "admin@example.com", "wrong password", "127.0.0.1", "test-agent",
	)
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login() error = %v, want ErrInvalidCredentials", err)
	}
	if sessions.created {
		t.Fatal("Login() created a session for a wrong password")
	}
}

func TestLoginRejectsUnknownEmail(t *testing.T) {
	users := &fakeUsers{findErr: user.ErrNotFound}
	sessions := &fakeSessions{}

	_, _, err := newTestService(t, users, sessions, &fakeCounter{count: 1}).Login(
		context.Background(), "nobody@example.com", "secret password", "127.0.0.1", "test-agent",
	)
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login() error = %v, want ErrInvalidCredentials", err)
	}
	if sessions.created {
		t.Fatal("Login() created a session for an unknown email")
	}
}

func TestLoginRejectsInactiveUser(t *testing.T) {
	hash, err := HashPassword("secret password")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	users := &fakeUsers{
		found:       user.User{ID: uuid.New(), Email: "admin@example.com", PasswordHash: hash, IsActive: false},
		permissions: []string{PermissionAdminAccess},
	}

	_, _, err = newTestService(t, users, &fakeSessions{}, &fakeCounter{count: 1}).Login(
		context.Background(), "admin@example.com", "secret password", "127.0.0.1", "test-agent",
	)
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login() error = %v, want ErrInvalidCredentials", err)
	}
}

func TestLoginRejectsUserWithoutAdminAccess(t *testing.T) {
	hash, err := HashPassword("secret password")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	users := &fakeUsers{
		found:       user.User{ID: uuid.New(), Email: "editor@example.com", PasswordHash: hash, IsActive: true},
		permissions: []string{"content:write"},
	}
	sessions := &fakeSessions{}

	_, _, err = newTestService(t, users, sessions, &fakeCounter{count: 1}).Login(
		context.Background(), "editor@example.com", "secret password", "127.0.0.1", "test-agent",
	)
	if !errors.Is(err, ErrNoAccess) {
		t.Fatalf("Login() error = %v, want ErrNoAccess", err)
	}
	if sessions.created {
		t.Fatal("Login() created a session without admin:access")
	}
}

func TestLoginRejectsMissingFields(t *testing.T) {
	users := &fakeUsers{}
	counter := &fakeCounter{count: 1}

	_, _, err := newTestService(t, users, &fakeSessions{}, counter).Login(
		context.Background(), "", "secret password", "127.0.0.1", "test-agent",
	)
	if !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("Login() error = %v, want ErrInvalidRequest", err)
	}
	if counter.hits != 0 || users.findCalls != 0 {
		t.Fatal("Login() touched the database or the limiter for an empty email")
	}
}

func TestLoginIsRateLimited(t *testing.T) {
	users := &fakeUsers{}
	sessions := &fakeSessions{}

	_, _, err := newTestService(t, users, sessions, &fakeCounter{count: 6}).Login(
		context.Background(), "admin@example.com", "secret password", "127.0.0.1", "test-agent",
	)
	if !errors.Is(err, ErrRateLimited) {
		t.Fatalf("Login() error = %v, want ErrRateLimited", err)
	}
	if users.findCalls != 0 {
		t.Fatal("Login() reached the user repository while rate limited")
	}
}

func TestBootstrapCreatesTheFirstAdmin(t *testing.T) {
	users := &fakeUsers{adminCount: 0}
	svc := newTestService(t, users, &fakeSessions{}, &fakeCounter{})

	created, err := svc.Bootstrap(context.Background(), "Admin@Example.com", "correct horse battery")
	if err != nil {
		t.Fatalf("Bootstrap() error = %v", err)
	}
	if !created {
		t.Fatal("Bootstrap() did not create the admin")
	}
	if users.createdRole != RoleAdmin {
		t.Errorf("role = %q, want %q", users.createdRole, RoleAdmin)
	}
	if users.createdEmail != "admin@example.com" {
		t.Errorf("email = %q, want the normalized address", users.createdEmail)
	}

	ok, err := VerifyPassword(users.created.PasswordHash, "correct horse battery")
	if err != nil || !ok {
		t.Fatalf("stored password hash does not match: ok=%v err=%v", ok, err)
	}
}

func TestBootstrapSkipsWhenAnAdminExists(t *testing.T) {
	users := &fakeUsers{adminCount: 1}
	svc := newTestService(t, users, &fakeSessions{}, &fakeCounter{})

	created, err := svc.Bootstrap(context.Background(), "admin@example.com", "correct horse battery")
	if err != nil {
		t.Fatalf("Bootstrap() error = %v", err)
	}
	if created {
		t.Fatal("Bootstrap() created a second admin")
	}
	if users.created != nil {
		t.Fatal("Bootstrap() wrote a user while an admin exists")
	}
}

func TestAuthenticate(t *testing.T) {
	userID := uuid.New()
	users := &fakeUsers{permissions: []string{PermissionAdminAccess}}
	sessions := &fakeSessions{
		user: user.User{ID: userID, Email: "admin@example.com", IsActive: true},
	}
	svc := newTestService(t, users, sessions, &fakeCounter{})

	session, err := svc.Authenticate(context.Background(), "token")
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if session.User.ID != userID {
		t.Errorf("session user = %v, want %v", session.User.ID, userID)
	}
	if !session.HasPermission(PermissionAdminAccess) {
		t.Error("session does not hold admin:access")
	}
}

func TestAuthenticateRejectsEmptyAndUnknownTokens(t *testing.T) {
	svc := newTestService(t, &fakeUsers{}, &fakeSessions{}, &fakeCounter{})

	if _, err := svc.Authenticate(context.Background(), ""); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Authenticate(\"\") error = %v, want ErrUnauthorized", err)
	}

	sessions := &fakeSessions{authErr: ErrNoSession}
	svc = newTestService(t, &fakeUsers{}, sessions, &fakeCounter{})

	if _, err := svc.Authenticate(context.Background(), "token"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Authenticate(unknown) error = %v, want ErrUnauthorized", err)
	}
}

func TestLogoutDeletesTheSession(t *testing.T) {
	sessions := &fakeSessions{}
	svc := newTestService(t, &fakeUsers{}, sessions, &fakeCounter{})

	if err := svc.Logout(context.Background(), "token"); err != nil {
		t.Fatalf("Logout() error = %v", err)
	}
	if sessions.deleteCall != 1 {
		t.Fatalf("Delete() called %d times, want 1", sessions.deleteCall)
	}
	if string(sessions.deleted) != string(hashToken("token")) {
		t.Error("Logout() deleted a different hash")
	}

	if err := svc.Logout(context.Background(), ""); err != nil {
		t.Fatalf("Logout(\"\") error = %v", err)
	}
	if sessions.deleteCall != 1 {
		t.Error("Logout(\"\") reached the store")
	}
}
