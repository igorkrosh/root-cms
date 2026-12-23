package migrations

import (
	"context"

	"go.laravel.com/db"
)

// seedPreviewSetting adds the editable preview.ttl setting. The code falls back
// to the same 15-minute default when the row is missing or its value is invalid.
func seedPreviewSetting(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		INSERT INTO settings (name, key, value, category)
		VALUES ('Preview link lifetime', 'preview.ttl', '15m', 'Preview')
		ON CONFLICT (key) DO NOTHING`)

	return err
}
