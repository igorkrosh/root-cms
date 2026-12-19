package migrations

import (
	"context"

	"go.laravel.com/db"
)

// addUserRole seeds the public-site role. It carries no admin permissions:
// public accounts are for the site itself, not for the admin panel.
func addUserRole(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		INSERT INTO roles (name, description)
		VALUES ('user', 'Public site account')
		ON CONFLICT (name) DO NOTHING`)

	return err
}
