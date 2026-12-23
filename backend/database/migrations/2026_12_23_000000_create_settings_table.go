package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createSettingsTable stores workspace-wide settings and grants the
// settings:manage permission to the admin role. Settings are platform data,
// not site content, so the table has no site_id or RLS policy.
func createSettingsTable(ctx context.Context) error {
	if err := schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.UUID("id").Primary().Default(db.Raw("gen_random_uuid()"))
		table.String("name").Length(255)
		table.String("key").Length(100).Unique()
		table.Text("value").Default("")
		table.String("category").Length(255)
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()
		table.Check("settings_name_check", "length(btrim(name)) > 0")
		table.Check("settings_key_check", "length(btrim(key)) > 0")
		table.Check("settings_category_check", "length(btrim(category)) > 0")
	}); err != nil {
		return fmt.Errorf("creating settings: %w", err)
	}

	if _, err := db.Exec(ctx, `
		INSERT INTO permissions (name) VALUES ('settings:manage')
		ON CONFLICT (name) DO NOTHING`); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `
		INSERT INTO role_permissions (role_id, permission_id)
		SELECT r.id, p.id
		FROM roles r
		JOIN permissions p ON p.name = 'settings:manage'
		WHERE r.name = 'admin'
		ON CONFLICT DO NOTHING`)

	return err
}
