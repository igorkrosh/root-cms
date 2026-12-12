package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createMediaTable stores uploaded images. A media row belongs to one site and
// names a file on the public disk; a page version refers to it by id.
func createMediaTable(ctx context.Context) error {
	if err := schema.Create(ctx, "media", func(table *schema.Blueprint) {
		table.UUID("id").Primary().Default(db.Raw("gen_random_uuid()"))
		table.ForeignUUID("site_id").References("sites", "id").CascadeOnDelete()
		table.Text("path")
		table.Text("name").Default("")
		table.Text("content_type")
		table.BigInteger("size")
		table.ForeignUUID("created_by").Nullable().References("users", "id").NullOnDelete()
		table.Enum("actor_kind", "human", "agent", "mcp")
		table.Timestamp("created_at").UseCurrent()

		table.Check("media_path_check", "length(path) > 0")
		table.Check("media_size_check", "size > 0")
		table.Unique("site_id", "path")
		table.Unique("id", "site_id")
		table.Index("site_id", "created_at")
	}); err != nil {
		return fmt.Errorf("creating media: %w", err)
	}

	statements := []string{
		`ALTER TABLE media ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE media FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY media_scope ON media
			USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid)`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return fmt.Errorf("applying media policies: %w", err)
		}
	}

	return nil
}
