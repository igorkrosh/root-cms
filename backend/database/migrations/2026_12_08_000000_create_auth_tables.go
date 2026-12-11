package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createAuthTables ports 0001_auth.sql from the previous backend. These are
// platform tables: not site-scoped, so no RLS. Who may enter the admin panel is
// decided by permissions.
func createAuthTables(ctx context.Context) error {
	if err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.UUID("id").Primary().Default(db.Raw("gen_random_uuid()"))
		table.String("email").Unique()
		table.String("password")
		table.String("remember_token").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.UUID("id").Primary().Default(db.Raw("gen_random_uuid()"))
		table.String("name").Unique()
		table.String("description").Default("")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.UUID("id").Primary().Default(db.Raw("gen_random_uuid()"))
		table.String("name").Unique()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "role_permissions", func(table *schema.Blueprint) {
		table.ForeignUUID("role_id").References("roles", "id").CascadeOnDelete()
		table.ForeignUUID("permission_id").References("permissions", "id").CascadeOnDelete()
		table.Primary("role_id", "permission_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "user_roles", func(table *schema.Blueprint) {
		table.ForeignUUID("user_id").References("users", "id").CascadeOnDelete()
		table.ForeignUUID("role_id").References("roles", "id").CascadeOnDelete()
		table.Primary("user_id", "role_id")
	}); err != nil {
		return err
	}

	// The framework's database session driver owns this table; user IDs are
	// UUIDs, so user_id is one too.
	if err := schema.Create(ctx, "sessions", func(table *schema.Blueprint) {
		table.String("id").Primary()
		table.UUID("user_id").Nullable().Index()
		table.String("ip_address").Length(45).Nullable()
		table.Text("user_agent").Nullable()
		table.LongText("payload")
		table.Timestamp("last_activity").Index()
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `INSERT INTO permissions (name) VALUES ('admin:access')`); err != nil {
		return err
	}
	if _, err := db.Exec(ctx, `INSERT INTO roles (name, description) VALUES ('admin', 'Full access to the admin panel')`); err != nil {
		return err
	}
	_, err := db.Exec(ctx, `
		INSERT INTO role_permissions (role_id, permission_id)
		SELECT roles.id, permissions.id
		FROM roles, permissions
		WHERE roles.name = 'admin' AND permissions.name = 'admin:access'`)

	return err
}
