package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addPageTypeVersions versions the layout and text variables of a page type.
// Every type gets one initial version and points its active_version_id at it;
// a page may pin one version of its type instead of following the active one.
func addPageTypeVersions(ctx context.Context) error {
	if err := schema.Create(ctx, "page_type_versions", func(table *schema.Blueprint) {
		table.UUID("id").Primary().Default(db.Raw("gen_random_uuid()"))
		table.UUID("site_id")
		table.UUID("type_id")
		table.Text("layout").Default("base")
		table.JSONB("variables").Default("[]")
		table.BigInteger("revision").Default(1)
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Check("page_type_versions_layout_check", "length(btrim(layout)) > 0")
		table.Check("page_type_versions_variables_check", "jsonb_typeof(variables) = 'array'")
		table.Check("page_type_versions_revision_check", "revision > 0")
		table.Foreign("type_id", "site_id").References("page_types", "id", "site_id").CascadeOnDelete()
		table.Unique("id", "site_id")
		table.Unique("id", "type_id", "site_id")
		table.Index("type_id", "updated_at")
	}); err != nil {
		return fmt.Errorf("creating page type versions: %w", err)
	}

	if _, err := db.Exec(ctx, `
		INSERT INTO page_type_versions (site_id, type_id, layout, variables)
		SELECT site_id, id, layout, variables FROM page_types`); err != nil {
		return fmt.Errorf("backfilling page type versions: %w", err)
	}

	if err := schema.Alter(ctx, "page_types", func(table *schema.Blueprint) {
		table.UUID("active_version_id").Nullable()
		table.Index("active_version_id", "site_id")
	}); err != nil {
		return fmt.Errorf("adding the active type version: %w", err)
	}

	if _, err := db.Exec(ctx, `
		UPDATE page_types t
		SET active_version_id = v.id
		FROM page_type_versions v
		WHERE v.type_id = t.id AND v.site_id = t.site_id`); err != nil {
		return fmt.Errorf("selecting the active type versions: %w", err)
	}

	if _, err := db.Exec(ctx, `
		ALTER TABLE page_types
			ALTER COLUMN active_version_id SET NOT NULL,
			ADD CONSTRAINT page_types_active_version_foreign
				FOREIGN KEY (active_version_id, site_id)
				REFERENCES page_type_versions (id, site_id)
				DEFERRABLE INITIALLY DEFERRED`); err != nil {
		return fmt.Errorf("requiring the active type version: %w", err)
	}

	if err := schema.Alter(ctx, "page_types", func(table *schema.Blueprint) {
		table.DropColumn("layout", "variables")
	}); err != nil {
		return fmt.Errorf("removing the inline type structure: %w", err)
	}

	if err := schema.Alter(ctx, "pages", func(table *schema.Blueprint) {
		table.UUID("type_version_id").Nullable()
		table.Foreign("type_version_id", "type_id", "site_id").
			Name("pages_type_version_foreign").
			References("page_type_versions", "id", "type_id", "site_id")
		table.Index("type_version_id")
	}); err != nil {
		return fmt.Errorf("adding the page type version reference: %w", err)
	}

	statements := []string{
		`ALTER TABLE page_type_versions ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE page_type_versions FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY page_type_versions_scope ON page_type_versions
			USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid)`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return fmt.Errorf("applying page type version policies: %w", err)
		}
	}

	return nil
}
