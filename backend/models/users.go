package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Users finds accounts for authentication and leaves inactive ones out: an
// inactive user can neither sign in nor keep a session.
type Users struct {
	auth.ModelUsers[User]
}

// Find loads an active user by ID.
func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().WhereEq("is_active", true).Find(ctx, id)

	return auth.Found(&user, err)
}

// FindForLogin loads an active user by email.
func (Users) FindForLogin(ctx context.Context, email string) (*User, error) {
	user, err := model.Query[User]().WhereEq("is_active", true).WhereEq("email", email).First(ctx)

	return auth.Found(&user, err)
}

// Permissions reads the permission names of a user. The auth middleware calls
// it on every request, so a revoked permission takes effect immediately.
func Permissions(ctx context.Context, userID string) ([]string, error) {
	rows, err := db.From(ctx).QueryContext(ctx, `
		SELECT DISTINCT permissions.name
		FROM permissions
		JOIN role_permissions ON role_permissions.permission_id = permissions.id
		JOIN user_roles ON user_roles.role_id = role_permissions.role_id
		WHERE user_roles.user_id = $1
		ORDER BY permissions.name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	permissions := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		permissions = append(permissions, name)
	}

	return permissions, rows.Err()
}
