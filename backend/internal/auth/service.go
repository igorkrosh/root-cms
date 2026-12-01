package auth

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"root-cms/internal/user"
)

// PermissionAdminAccess is the permission required to enter the admin panel.
const PermissionAdminAccess = "admin:access"

// RoleAdmin is the role that holds every admin permission.
const RoleAdmin = "admin"

var (
	// ErrInvalidRequest means email or password is missing.
	ErrInvalidRequest = errors.New("invalid credentials payload")
	// ErrInvalidCredentials means the email/password pair does not match.
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrNoAccess means the account cannot enter the admin panel.
	ErrNoAccess = errors.New("no access to the admin panel")
	// ErrUnauthorized means there is no live session.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrRateLimited means too many attempts from one address.
	ErrRateLimited = errors.New("too many attempts")
)

// Session is an authenticated user with permissions read from the database.
type Session struct {
	User        user.User
	Permissions []string
}

// HasPermission reports whether the session holds the permission.
func (s Session) HasPermission(name string) bool {
	return slices.Contains(s.Permissions, name)
}

// Config tunes sessions and login throttling.
type Config struct {
	SessionTTL    time.Duration
	MaxAttempts   int64
	AttemptWindow time.Duration
}

func (c Config) withDefaults() Config {
	if c.SessionTTL <= 0 {
		c.SessionTTL = 7 * 24 * time.Hour
	}
	if c.MaxAttempts <= 0 {
		c.MaxAttempts = 20
	}
	if c.AttemptWindow <= 0 {
		c.AttemptWindow = 15 * time.Minute
	}

	return c
}

// UserRepository is what auth needs from the user feature.
type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (user.User, error)
	Permissions(ctx context.Context, userID uuid.UUID) ([]string, error)
	ActiveAdminCount(ctx context.Context) (int64, error)
	CreateWithRole(
		ctx context.Context,
		email, passwordHash, roleName string,
	) (user.User, error)
}

// SessionRepository persists sessions; only token hashes reach it.
type SessionRepository interface {
	Create(
		ctx context.Context,
		userID uuid.UUID,
		tokenHash []byte,
		expiresAt time.Time,
		ip, userAgent string,
	) error
	UserByTokenHash(ctx context.Context, tokenHash []byte) (user.User, error)
	Delete(ctx context.Context, tokenHash []byte) error
}

// Counter is the Redis counter behind login throttling.
type Counter interface {
	Hit(ctx context.Context, key string, window time.Duration) (int64, error)
}

// Service is the authentication domain: credentials, sessions and bootstrap.
type Service struct {
	users     UserRepository
	sessions  SessionRepository
	counter   Counter
	cfg       Config
	now       func() time.Time
	dummyHash string
}

// NewService wires the authentication service.
func NewService(
	users UserRepository,
	sessions SessionRepository,
	counter Counter,
	cfg Config,
) (*Service, error) {
	dummyHash, err := HashPassword("dummy password for constant login timing")
	if err != nil {
		return nil, fmt.Errorf("preparing dummy password hash: %w", err)
	}

	return &Service{
		users:     users,
		sessions:  sessions,
		counter:   counter,
		cfg:       cfg.withDefaults(),
		now:       time.Now,
		dummyHash: dummyHash,
	}, nil
}

// Login verifies the credentials and starts a session for a panel admin.
func (s *Service) Login(
	ctx context.Context,
	email, password, ip, userAgent string,
) (Session, string, error) {
	email = normalizeEmail(email)
	if email == "" || password == "" {
		return Session{}, "", ErrInvalidRequest
	}

	attempts, err := s.counter.Hit(ctx, "auth:login:"+ip, s.cfg.AttemptWindow)
	if err != nil {
		return Session{}, "", fmt.Errorf("counting login attempts: %w", err)
	}
	if attempts > s.cfg.MaxAttempts {
		return Session{}, "", ErrRateLimited
	}

	u, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, user.ErrNotFound) {
		// Same work as a real check: a missing email must not answer faster.
		_, _ = VerifyPassword(s.dummyHash, password)
		return Session{}, "", ErrInvalidCredentials
	}
	if err != nil {
		return Session{}, "", err
	}

	ok, err := VerifyPassword(u.PasswordHash, password)
	if err != nil {
		return Session{}, "", fmt.Errorf("verifying password: %w", err)
	}
	if !ok || !u.IsActive {
		return Session{}, "", ErrInvalidCredentials
	}

	permissions, err := s.users.Permissions(ctx, u.ID)
	if err != nil {
		return Session{}, "", err
	}
	if !slices.Contains(permissions, PermissionAdminAccess) {
		return Session{}, "", ErrNoAccess
	}

	raw, hash, err := newToken()
	if err != nil {
		return Session{}, "", err
	}
	expiresAt := s.now().Add(s.cfg.SessionTTL)
	if err := s.sessions.Create(ctx, u.ID, hash, expiresAt, ip, userAgent); err != nil {
		return Session{}, "", err
	}

	return Session{User: u, Permissions: permissions}, raw, nil
}

// Authenticate resolves a cookie value to a session.
func (s *Service) Authenticate(ctx context.Context, rawToken string) (Session, error) {
	if rawToken == "" {
		return Session{}, ErrUnauthorized
	}

	u, err := s.sessions.UserByTokenHash(ctx, hashToken(rawToken))
	if errors.Is(err, ErrNoSession) {
		return Session{}, ErrUnauthorized
	}
	if err != nil {
		return Session{}, err
	}

	permissions, err := s.users.Permissions(ctx, u.ID)
	if err != nil {
		return Session{}, err
	}

	return Session{User: u, Permissions: permissions}, nil
}

// Logout ends a session; an absent session is not an error.
func (s *Service) Logout(ctx context.Context, rawToken string) error {
	if rawToken == "" {
		return nil
	}

	return s.sessions.Delete(ctx, hashToken(rawToken))
}

// Bootstrap creates the first admin from env while no admin exists.
func (s *Service) Bootstrap(ctx context.Context, email, password string) (bool, error) {
	count, err := s.users.ActiveAdminCount(ctx)
	if err != nil {
		return false, err
	}
	if count > 0 {
		return false, nil
	}

	hash, err := HashPassword(password)
	if err != nil {
		return false, err
	}

	if _, err := s.users.CreateWithRole(ctx, normalizeEmail(email), hash, RoleAdmin); err != nil {
		return false, err
	}

	return true, nil
}

// SessionTTL is the lifetime of a session and its cookie.
func (s *Service) SessionTTL() time.Duration {
	return s.cfg.SessionTTL
}

// RetryAfter is how long a throttled address has to wait.
func (s *Service) RetryAfter() time.Duration {
	return s.cfg.AttemptWindow
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
