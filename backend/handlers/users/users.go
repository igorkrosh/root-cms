// Package users implements the Users page of the admin panel and the user
// endpoints of api/openapi.yaml. One handler serves both faces: an Inertia
// visit gets props, an agent API request gets JSON.
package users

import (
	"errors"
	"net/http"
	"time"
	"uuid"

	"go.laravel.com/hash"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/igorkrosh/root-cms/backend/actions"
	"github.com/igorkrosh/root-cms/backend/models"
	"github.com/igorkrosh/root-cms/backend/support/api"
)

const panelPageSize = 20

// User is the API shape of an account.
type User struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserList is a page of accounts. The panel and the API share it.
type UserList struct {
	Items []User `json:"items"`
	Total int64  `json:"total"`
}

type newUser struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func (f *newUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(actions.MinUserPasswordLength), hash.Password),
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleAdmin, models.RoleUser)),
	)
}

type updateUser struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Role     string `json:"role"`
	IsActive *bool  `json:"is_active"`
}

func (f *updateUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleAdmin, models.RoleUser)),
		rule.Field(
			&f.Password,
			rule.When(f.Password != "", rule.Min(actions.MinUserPasswordLength)),
			hash.Password,
		),
		rule.Field(&f.IsActive, rule.Required),
	)
}

type pagination struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// Index lists accounts with their roles.
func Index(r *web.Request) *web.Response {
	params, err := r.Query[pagination]()
	if err != nil {
		return web.Fail(err)
	}

	if !api.Face(r) && (params.Limit <= 0 || params.Limit > panelPageSize) {
		params.Limit = panelPageSize
	}

	found, total, err := actions.ListUsers(r, params.Limit, params.Offset)
	if err != nil {
		return web.Fail(err)
	}

	list := UserList{Items: toUsers(found), Total: total}
	if api.Face(r) {
		return web.JSON(list)
	}

	head.Merge(r, head.Head{Title: "Users"})

	return inertia.Render("Users/Index", inertia.Props{
		"users":    list,
		"page":     pageNumber(params.Limit, params.Offset),
		"pageSize": params.Limit,
	})
}

// Store creates an account with its predefined role.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[newUser]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := actions.CreateUser(r, form.Email, form.Password, form.Role)
	if err != nil {
		return userError(r, err)
	}

	if api.Face(r) {
		return web.Created(toUser(user))
	}

	return web.Redirect("/users")
}

// Update changes an account's email, role, active state and optional password.
func Update(r *web.Request) *web.Response {
	id, err := uuid.Parse(r.PathValue("user"))
	if err != nil {
		return api.NotFound(r, "no such user")
	}

	form, err := r.Validate[updateUser]()
	if err != nil {
		return web.Fail(err)
	}

	actor := models.CurrentUser(r)
	if actor == nil {
		return api.Fail(http.StatusUnauthorized, "unauthorized", "no valid session")
	}

	user, err := actions.UpdateUser(r, actor.ID, id.String(), actions.UserUpdate{
		Email:    form.Email,
		Password: form.Password,
		Role:     form.Role,
		IsActive: *form.IsActive,
	})
	if err != nil {
		return userError(r, err)
	}

	if api.Face(r) {
		return web.JSON(toUser(user))
	}

	return web.Redirect("/users")
}

func userError(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, actions.ErrInvalidEmail):
		if api.Face(r) {
			return api.Fail(http.StatusBadRequest, "invalid_request", "the email is empty or too long")
		}
		return web.Invalid("email", "Enter a valid email address.")
	case errors.Is(err, actions.ErrInvalidPassword):
		if api.Face(r) {
			return api.Fail(http.StatusBadRequest, "invalid_request", "the password must be 12 to 72 characters")
		}
		return web.Invalid("password", "The password must be at least 12 characters and at most 72 bytes.")
	case errors.Is(err, actions.ErrInvalidRole):
		if api.Face(r) {
			return api.Fail(http.StatusBadRequest, "invalid_request", "the role must be admin or user")
		}
		return web.Invalid("role", "Choose Administrator or User.")
	case errors.Is(err, actions.ErrEmailTaken):
		if api.Face(r) {
			return api.Fail(http.StatusConflict, "email_taken", "this email already belongs to an account")
		}
		return web.Invalid("email", "This email already belongs to an account.")
	case errors.Is(err, actions.ErrLastAdmin):
		if api.Face(r) {
			return api.Fail(
				http.StatusConflict,
				"last_admin",
				"the last active administrator cannot be demoted or blocked",
			)
		}
		return web.Invalid("user", "At least one active administrator is required.")
	case errors.Is(err, actions.ErrSelfBlock):
		if api.Face(r) {
			return api.Fail(http.StatusConflict, "self_block", "you cannot block your own account")
		}
		return web.Invalid("user", "You cannot block your own account.")
	case errors.Is(err, actions.ErrUserNotFound):
		return api.NotFound(r, "no such user")
	}

	return web.Fail(err)
}

func pageNumber(limit, offset int) int {
	if limit <= 0 || offset < 0 {
		return 1
	}

	return offset/limit + 1
}

func toUser(user actions.User) User {
	return User{
		ID:        user.ID,
		Email:     user.Email,
		Role:      user.Role,
		IsActive:  user.IsActive,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func toUsers(users []actions.User) []User {
	out := make([]User, 0, len(users))
	for _, user := range users {
		out = append(out, toUser(user))
	}

	return out
}
