package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createFilesTable replaces the image-only media table with generic files. A
// file row belongs to one site and names a stored file on the public disk.
func createFilesTable(ctx context.Context) error {
	if _, err := db.Exec(ctx, `DROP TABLE IF EXISTS media CASCADE`); err != nil {
		return fmt.Errorf("dropping media: %w", err)
	}

	if err := schema.Create(ctx, "files", func(table *schema.Blueprint) {
		table.UUID("id").Primary().Default(db.Raw("gen_random_uuid()"))
		table.ForeignUUID("site_id").References("sites", "id").CascadeOnDelete()
		table.Text("path")
		table.Text("name").Default("")
		table.Text("content_type")
		table.BigInteger("size")
		table.ForeignUUID("created_by").Nullable().References("users", "id").NullOnDelete()
		table.Enum("actor_kind", "human", "agent", "mcp")
		table.Timestamp("created_at").UseCurrent()

		table.Check("files_path_check", "length(path) > 0")
		table.Check("files_size_check", "size > 0")
		table.Unique("site_id", "path")
		table.Unique("id", "site_id")
		table.Index("site_id", "created_at")
	}); err != nil {
		return fmt.Errorf("creating files: %w", err)
	}

	statements := []string{
		`ALTER TABLE files ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE files FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY files_scope ON files
			USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid)`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return fmt.Errorf("applying files policies: %w", err)
		}
	}

	return nil
}
