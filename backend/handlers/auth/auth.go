// Package auth implements the admin session endpoints of api/openapi.yaml and
// the Inertia pages that use them: login, logout, the dashboard and the
// current session. The session, the cookie and the password hashing belong to
// the framework's auth; this package adds the admin rules (a permission gate,
// the error contract and the rate limit).
//
// One handler serves both faces: /api routes and clients that ask for JSON get
// the JSON contract, the panel gets Inertia (a redirect or validation errors).
// Inertia asks for JSON too, so the X-Inertia header, not the Accept header,
// separates the panel from the agent API.
package auth

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	goauth "go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"github.com/igorkrosh/root-cms/backend/models"
)

// loginLimit is the attempt budget of one account, whatever address it comes
// from. A successful login clears it.
var loginLimit = rate.Per(20, 15*time.Minute)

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

// failure describes a rejected login in both faces: the status and code for
// JSON, the message for the form.
type failure struct {
	status     int
	code       string
	message    string
	retryAfter string
}

// authenticate checks the credentials and the admin permission, leaving the
// session untouched. It reports a rejection through failure and keeps storage
// errors separate.
func authenticate(r *web.Request) (*models.User, []string, *failure, error) {
	email, password := credentials(r)
	if email == "" || password == "" {
		return nil, nil, &failure{
			status:  http.StatusBadRequest,
			code:    "invalid_request",
			message: "email and password are required",
		}, nil
	}

	// Count the attempt before looking at credentials, so a flood is stopped
	// before any hashing. The key is the account, not the address: otherwise an
	// attacker with many addresses guesses forever. A successful login clears
	// the count, so normal sign-ins never use up the budget.
	key := "auth:login:" + email
	if _, err := rate.Attempt(r, key, loginLimit); err != nil {
		var tooMany *rate.TooManyAttemptsError
		if errors.As(err, &tooMany) {
			return nil, nil, &failure{
				status:     http.StatusTooManyRequests,
				code:       "too_many_attempts",
				message:    "too many attempts, try again later",
				retryAfter: tooMany.Header().Get("Retry-After"),
			}, nil
		}

		return nil, nil, nil, err
	}

	// Validate checks the password, keeps unknown emails as slow as wrong
	// passwords, and rehashes a bcrypt hash whose cost is stale.
	user, err := goauth.Validate[models.User](r, email, password)
	if err != nil {
		return nil, nil, nil, err
	}
	if user == nil {
		return nil, nil, &failure{
			status:  http.StatusUnauthorized,
			code:    "invalid_credentials",
			message: "wrong email or password",
		}, nil
	}

	permissions, err := models.Permissions(r, user.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	if !slices.Contains(permissions, models.PermissionAdminAccess) {
		return nil, nil, &failure{
			status:  http.StatusForbidden,
			code:    "no_access",
			message: "this account cannot enter the admin panel",
		}, nil
	}

	if err := rate.Clear(r, key); err != nil {
		return nil, nil, nil, err
	}

	return user, permissions, nil, nil
}

// jsonFace reports whether the request belongs to the API face. Inertia visits
// accept application/json and would otherwise look like API clients; they carry
// X-Inertia, which the framework itself checks for the same reason.
func jsonFace(r *web.Request) bool {
	return r.ExpectsJSON() && r.Header.Get("X-Inertia") == ""
}

// credentials reads the login form from a JSON body or a form post. The panel
// posts JSON through Inertia, so the body's content type, not the face, picks
// the parser.
func credentials(r *web.Request) (string, string) {
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		var body loginRequest
		if err := r.JSONInto(&body); err != nil {
			return "", ""
		}

		return strings.ToLower(strings.TrimSpace(body.Email)), body.Password
	}

	return strings.ToLower(strings.TrimSpace(r.PostFormValue("email"))), r.PostFormValue("password")
}

// Login verifies the credentials and starts an admin session. Only a user with
// admin:access receives one; everyone else gets 403 and no session.
func Login(r *web.Request) *web.Response {
	user, permissions, rejected, err := authenticate(r)
	if err != nil {
		return web.Fail(err)
	}
	if rejected != nil {
		if jsonFace(r) {
			res := fail(rejected.status, rejected.code, rejected.message)
			if rejected.retryAfter != "" {
				res.WithHeader("Retry-After", rejected.retryAfter)
			}

			return res
		}

		return web.Invalid("email", rejected.message)
	}

	if err := goauth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}

	if jsonFace(r) {
		return session(user, permissions)
	}

	return goauth.RedirectIntended("/")
}

// Logout ends the session; an absent session is not an error.
func Logout(r *web.Request) *web.Response {
	if err := goauth.Logout(r); err != nil {
		return web.Fail(err)
	}

	if jsonFace(r) {
		return web.NoContent()
	}

	return web.Redirect("/login")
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

// ShowLogin renders the sign-in page; authenticated users never reach it.
func ShowLogin(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login", inertia.Props{})
}

// Dashboard renders the panel's landing page, the first authenticated page.
func Dashboard(r *web.Request) *web.Response {
	return inertia.Render("Dashboard", inertia.Props{})
}

// Profile renders the account placeholder; the menu links to it today and the
// settings arrive later.
func Profile(r *web.Request) *web.Response {
	return inertia.Render("Profile", inertia.Props{})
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
		if jsonFace(r) {
			return fail(http.StatusUnauthorized, "unauthorized", "no valid session")
		}

		return web.Fail(goauth.ErrUnauthenticated)
	}

	permissions, err := models.Permissions(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(permissions, m.name) {
		if jsonFace(r) {
			return fail(http.StatusForbidden, "forbidden", "the session lacks "+m.name)
		}

		return web.Fail(&web.Error{Status: http.StatusForbidden, Message: "the session lacks " + m.name})
	}

	return next(r)
}
