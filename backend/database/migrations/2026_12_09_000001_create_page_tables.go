package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createPageTables ports the page identity and its mutable versions from
// 0005_mutable_versions.sql and 0006_rename_version_message.sql. Blocks,
// content variables and template bindings are deliberately absent: the panel
// no longer stores them, and they arrive with their own system.
func createPageTables(ctx context.Context) error {
	if err := schema.Create(ctx, "pages", func(table *schema.Blueprint) {
		table.UUID("id").Primary().Default(db.Raw("gen_random_uuid()"))
		table.ForeignUUID("site_id").References("sites", "id").CascadeOnDelete()
		table.Text("path")
		table.Enum("status", "draft", "published", "hidden").Default("draft")
		table.ForeignUUID("created_by").Nullable().References("users", "id").NullOnDelete()
		table.UUID("published_version_id").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Check("pages_path_check", "length(path) > 0 AND left(path, 1) = '/'")
		table.Check("pages_published_check", "(status = 'draft') = (published_version_id IS NULL)")
		table.Unique("site_id", "path")
		table.Unique("id", "site_id")
	}); err != nil {
		return fmt.Errorf("creating pages: %w", err)
	}

	if err := schema.Create(ctx, "page_versions", func(table *schema.Blueprint) {
		table.UUID("id").Primary().Default(db.Raw("gen_random_uuid()"))
		table.UUID("site_id")
		table.UUID("page_id")
		table.Text("title")
		table.JSONB("seo").Default("{}")
		table.ForeignUUID("author_id").Nullable().References("users", "id").NullOnDelete()
		table.Enum("actor_kind", "human", "agent", "mcp")
		table.Text("name").Default("")
		table.UUID("forked_from_version_id").Nullable()
		table.BigInteger("revision").Default(1)
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Check("page_versions_title_check", "length(btrim(title)) > 0")
		table.Check("page_versions_revision_check", "revision > 0")
		table.Foreign("page_id", "site_id").References("pages", "id", "site_id").CascadeOnDelete()
		table.Index("page_id", "updated_at")
		table.Index("forked_from_version_id")
	}); err != nil {
		return fmt.Errorf("creating page_versions: %w", err)
	}

	// The self-reference is added after the table, so the primary key it
	// targets exists by then.
	if err := schema.Alter(ctx, "page_versions", func(table *schema.Blueprint) {
		table.Foreign("forked_from_version_id").References("page_versions", "id").NullOnDelete()
	}); err != nil {
		return fmt.Errorf("adding the fork reference: %w", err)
	}

	statements := []string{
		`ALTER TABLE pages ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE pages FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY pages_scope ON pages
			USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid)`,
		`ALTER TABLE page_versions ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE page_versions FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY page_versions_scope ON page_versions
			USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid)`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return fmt.Errorf("applying page policies: %w", err)
		}
	}

	return nil
}
