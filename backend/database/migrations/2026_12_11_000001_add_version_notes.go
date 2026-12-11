package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// addVersionNotes adds a comment to page versions and a name and comment to
// page type versions. Existing type versions get a readable number; comments
// start empty.
func addVersionNotes(ctx context.Context) error {
	if err := schema.Alter(ctx, "page_versions", func(table *schema.Blueprint) {
		table.Text("comment").Default("")
		table.Check("page_versions_comment_check", "length(comment) <= 2000")
	}); err != nil {
		return fmt.Errorf("adding page version comments: %w", err)
	}

	if err := schema.Alter(ctx, "page_type_versions", func(table *schema.Blueprint) {
		table.Text("name").Default("")
		table.Text("comment").Default("")
		table.Check("page_type_versions_name_check", "length(name) <= 500")
		table.Check("page_type_versions_comment_check", "length(comment) <= 2000")
	}); err != nil {
		return fmt.Errorf("adding page type version notes: %w", err)
	}

	if _, err := db.Exec(ctx, `
		WITH numbered AS (
			SELECT id, row_number() OVER (PARTITION BY type_id ORDER BY created_at, id) AS position
			FROM page_type_versions
		)
		UPDATE page_type_versions v
		SET name = 'Version ' || numbered.position
		FROM numbered
		WHERE v.id = numbered.id`); err != nil {
		return fmt.Errorf("naming the existing type versions: %w", err)
	}

	return nil
}
