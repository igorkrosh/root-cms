package commands

import (
	"context"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"github.com/igorkrosh/root-cms/backend/models"
)

// BootstrapAdmin creates the first admin from ADMIN_EMAIL and ADMIN_PASSWORD
// while no active admin:access user exists, as the previous backend did at
// startup. Running it again does nothing.
type BootstrapAdmin struct{}

// Name is the command name.
func (*BootstrapAdmin) Name() string { return "admin:bootstrap" }

// Description is the one-line help text.
func (*BootstrapAdmin) Description() string {
	return "Create the first admin from ADMIN_EMAIL and ADMIN_PASSWORD"
}

// Run creates the first admin; it is idempotent. The user, the role grant and
// the password all commit together, and an existing account with that email is
// promoted instead of failing on the unique index.
func (*BootstrapAdmin) Run(ctx context.Context, c *console.Console) error {
	email := strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL")))
	password := os.Getenv("ADMIN_PASSWORD")
	if email == "" || password == "" {
		c.Line("ADMIN_EMAIL and ADMIN_PASSWORD are not set; no admin created.")

		return nil
	}
	if utf8.RuneCountInString(password) < 12 {
		return fmt.Errorf("ADMIN_PASSWORD must be at least 12 characters")
	}

	created := false
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var count int64
		err := db.From(ctx).QueryRowContext(ctx, `
			SELECT count(*)
			FROM users
			JOIN user_roles ON user_roles.user_id = users.id
			JOIN role_permissions ON role_permissions.role_id = user_roles.role_id
			JOIN permissions ON permissions.id = role_permissions.permission_id
			WHERE users.is_active AND permissions.name = $1`, models.PermissionAdminAccess).Scan(&count)
		if err != nil {
			return err
		}
		if count > 0 {
			return nil
		}

		hashed, err := hash.Make(ctx, password)
		if err != nil {
			return err
		}

		user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
		switch {
		case db.IsNotFound(err):
			user = models.User{Email: email, Password: hashed, IsActive: true}
			if err := model.Create(ctx, &user); err != nil {
				return err
			}
		case err != nil:
			return err
		default:
			if err := model.Update(ctx, &user, db.Values{"password": hashed, "is_active": true}); err != nil {
				return err
			}
		}

		var roleID string
		err = db.From(ctx).QueryRowContext(ctx, `SELECT id FROM roles WHERE name = $1`, models.RoleAdmin).Scan(&roleID)
		if err != nil {
			return fmt.Errorf("the %q role is missing: %w", models.RoleAdmin, err)
		}
		if _, err := db.Exec(ctx, `
			INSERT INTO user_roles (user_id, role_id)
			VALUES ($1, $2)
			ON CONFLICT DO NOTHING`, user.ID, roleID); err != nil {
			return err
		}

		created = true

		return nil
	})
	if err != nil {
		return err
	}
	if !created {
		c.Line("An active admin already exists; nothing to do.")

		return nil
	}

	c.Linef("Created the first admin %s.", email)

	return nil
}
