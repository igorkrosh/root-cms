package commands

import (
	"context"
	"os"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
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

// Run creates the first admin; it is idempotent.
func (*BootstrapAdmin) Run(ctx context.Context, c *console.Console) error {
	email := strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL")))
	password := os.Getenv("ADMIN_PASSWORD")
	if email == "" || password == "" {
		c.Line("ADMIN_EMAIL and ADMIN_PASSWORD are not set; no admin created.")

		return nil
	}

	var count int64
	err := db.From(ctx).QueryRowContext(ctx, `
		SELECT count(*)
		FROM users
		JOIN user_roles ON user_roles.user_id = users.id
		JOIN role_permissions ON role_permissions.role_id = user_roles.role_id
		JOIN permissions ON permissions.id = role_permissions.permission_id
		WHERE users.is_active AND permissions.name = 'admin:access'`).Scan(&count)
	if err != nil {
		return err
	}
	if count > 0 {
		c.Line("An active admin already exists; nothing to do.")

		return nil
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	user := models.User{Email: email, Password: hashed, IsActive: true}
	if err := model.Create(ctx, &user); err != nil {
		return err
	}

	_, err = db.Exec(ctx, `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id FROM roles WHERE name = 'admin'`, user.ID)
	if err != nil {
		return err
	}

	c.Linef("Created the first admin %s.", email)

	return nil
}
