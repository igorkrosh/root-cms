package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

// The permissions the admin panel checks. They are rows in `permissions` and
// are read on every request, so a revoked permission takes effect immediately.
const (
	PermissionAdminAccess    = "admin:access"
	PermissionSiteManage     = "site:manage"
	PermissionContentWrite   = "content:write"
	PermissionContentPublish = "content:publish"
	PermissionTypesManage    = "types:manage"
	PermissionUsersManage    = "users:manage"
	PermissionSettingsManage = "settings:manage"
)

// RoleAdmin is the role that holds every admin permission.
const RoleAdmin = "admin"

// RoleUser is the public-site account role. It has no admin permissions.
const RoleUser = "user"

// User is a platform account; the auth.Session middleware loads it from the
// session on every request. The Auth* methods below keep the framework from
// reading the fields by name.
type User struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	Password      string    `json:"-"`
	RememberToken *string   `json:"-"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// AuthIdentifier is the stable text the session stores to find the user again.
func (u User) AuthIdentifier() string {
	return u.ID
}

// AuthPassword is the hash a login is verified against.
func (u User) AuthPassword() string {
	return u.Password
}

// AuthRememberToken is the "remember me" token, empty when the user has none.
func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

// CurrentUser returns the authenticated user of the request, or nil.
func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
