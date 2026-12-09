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
)

// RoleAdmin is the role that holds every admin permission.
const RoleAdmin = "admin"

// User is a platform account; the auth.Session middleware loads it from the
// session on every request. The field names Password and RememberToken are
// read by the framework's auth, so they stay.
type User struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	Password      string    `json:"-"`
	RememberToken *string   `json:"-"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// CurrentUser returns the authenticated user of the request, or nil.
func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
