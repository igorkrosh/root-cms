package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createPageTypes adds the site-scoped page types, the type a page pins, and
// the text variables a version fills. It also registers the permission that
// guards type management.
func createPageTypes(ctx context.Context) error {
	if err := schema.Create(ctx, "page_types", func(table *schema.Blueprint) {
		table.UUID("id").Primary().Default(db.Raw("gen_random_uuid()"))
		table.ForeignUUID("site_id").References("sites", "id").CascadeOnDelete()
		table.String("name")
		table.Text("layout").Default("base")
		table.JSONB("variables").Default("[]")
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Check("page_types_name_check", "length(btrim(name)) > 0")
		table.Check("page_types_layout_check", "length(btrim(layout)) > 0")
		table.Check("page_types_variables_check", "jsonb_typeof(variables) = 'array'")
		table.Unique("site_id", "name")
		table.Unique("id", "site_id")
	}); err != nil {
		return fmt.Errorf("creating page types: %w", err)
	}

	if err := schema.Alter(ctx, "pages", func(table *schema.Blueprint) {
		table.ForeignUUID("type_id").Nullable()
		table.Foreign("type_id", "site_id").References("page_types", "id", "site_id")
	}); err != nil {
		return fmt.Errorf("adding the page type reference: %w", err)
	}

	if err := schema.Alter(ctx, "page_versions", func(table *schema.Blueprint) {
		table.JSONB("variables").Default("{}")
		table.Check("page_versions_variables_check", "jsonb_typeof(variables) = 'object'")
	}); err != nil {
		return fmt.Errorf("adding version variables: %w", err)
	}

	if _, err := db.Exec(ctx,
		`INSERT INTO permissions (name) VALUES ('types:manage') ON CONFLICT (name) DO NOTHING`); err != nil {
		return fmt.Errorf("creating the types permission: %w", err)
	}

	if _, err := db.Exec(ctx, `
		INSERT INTO role_permissions (role_id, permission_id)
		SELECT r.id, p.id
		FROM roles r, permissions p
		WHERE r.name = 'admin' AND p.name = 'types:manage'
		ON CONFLICT DO NOTHING`); err != nil {
		return fmt.Errorf("granting types:manage to admins: %w", err)
	}

	statements := []string{
		`ALTER TABLE page_types ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE page_types FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY page_types_scope ON page_types
			USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid)`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return fmt.Errorf("applying page type policies: %w", err)
		}
	}

	return nil
}
