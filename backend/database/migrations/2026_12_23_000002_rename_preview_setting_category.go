package migrations

import (
	"context"

	"go.laravel.com/db"
)

// renamePreviewSettingCategory gives the seeded preview.ttl setting a clearer
// category label without overwriting a category an editor already changed.
func renamePreviewSettingCategory(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		UPDATE settings
		SET category = 'Page previews', updated_at = now()
		WHERE key = 'preview.ttl' AND category = 'Preview'`)

	return err
}
