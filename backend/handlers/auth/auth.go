// Package auth implements the admin session endpoints of api/openapi.yaml:
// login, logout and the current session. The session itself, the cookie and
// the password hashing belong to the framework's auth; this package adds the
// admin rules (a permission gate, the error contract and the rate limit).
package auth

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	goauth "go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/models"
)

// loginLimit is the attempt budget of one client address, as on main.
var loginLimit = rate.Per(20, 15*time.Minute)

// dummyInit computes one bcrypt hash on the first login, so a missing email
// costs the same comparison as a wrong password.
var (
	dummyOnce sync.Once
	dummyHash string
)

func dummy(ctx context.Context) string {
	dummyOnce.Do(func() {
		dummyHash, _ = hash.Make(ctx, "dummy password for constant login timing")
	})

	return dummyHash
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type userBody struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

type sessionBody struct {
	User        userBody `json:"user"`
	Permissions []string `json:"permissions"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func fail(status int, code, message string) *web.Response {
	return web.JSON(errorBody{Code: code, Message: message}).WithStatus(status)
}

func session(user *models.User, permissions []string) *web.Response {
	return web.JSON(sessionBody{
		User:        userBody{ID: user.ID, Email: user.Email},
		Permissions: permissions,
	}).WithHeader("Cache-Control", "no-store")
}

// Login verifies the credentials and starts an admin session. Only a user with
// admin:access receives one; everyone else gets 403 and no session.
func Login(r *web.Request) *web.Response {
	var body loginRequest
	if err := r.JSONInto(&body); err != nil {
		return fail(http.StatusBadRequest, "invalid_request", "missing request body")
	}

	email := strings.ToLower(strings.TrimSpace(body.Email))
	if email == "" || body.Password == "" {
		return fail(http.StatusBadRequest, "invalid_request", "email and password are required")
	}

	// Count the attempt before looking at credentials, so a flood is stopped
	// before any hashing, as on main.
	if _, err := rate.Attempt(r, "auth:login:"+r.IP(), loginLimit); err != nil {
		var tooMany *rate.TooManyAttemptsError
		if errors.As(err, &tooMany) {
			res := fail(http.StatusTooManyRequests, "too_many_attempts", "too many attempts, try again later")
			for key, values := range tooMany.Header() {
				if key == "Retry-After" {
					res.WithHeader(key, values[0])
				}
			}

			return res
		}

		return web.Fail(err)
	}

	users := models.Users{}
	user, err := users.FindForLogin(r, email)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		hash.Check(body.Password, dummy(r))

		return fail(http.StatusUnauthorized, "invalid_credentials", "wrong email or password")
	}
	if !hash.Check(body.Password, user.Password) {
		return fail(http.StatusUnauthorized, "invalid_credentials", "wrong email or password")
	}

	permissions, err := models.Permissions(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(permissions, models.PermissionAdminAccess) {
		return fail(http.StatusForbidden, "no_access", "this account cannot enter the admin panel")
	}

	if err := goauth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}

	return session(user, permissions)
}

// Logout ends the session; an absent session is not an error.
func Logout(r *web.Request) *web.Response {
	if err := goauth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// Me answers the current session. Permissions are read from the database on
// every request, so the panel follows a revoked permission without a re-login.
func Me(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return fail(http.StatusUnauthorized, "unauthorized", "no valid session")
	}

	permissions, err := models.Permissions(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return session(user, permissions)
}

// RequirePermission allows the request only when the session holds the named
// permission. It answers 401 without a session and 403 without the permission.
func RequirePermission(name string) web.Middleware {
	return requirePermission{name: name}
}

type requirePermission struct {
	name string
}

func (m requirePermission) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return fail(http.StatusUnauthorized, "unauthorized", "no valid session")
	}

	permissions, err := models.Permissions(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(permissions, m.name) {
		return fail(http.StatusForbidden, "forbidden", "the session lacks "+m.name)
	}

	return next(r)
}
