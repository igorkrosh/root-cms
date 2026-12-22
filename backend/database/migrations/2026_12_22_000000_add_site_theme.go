package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/schema"
)

// addSiteTheme selects the installed theme a site renders through. Themes are
// code, so the column stores only a name and defaults to the built-in theme.
func addSiteTheme(ctx context.Context) error {
	if err := schema.Alter(ctx, "sites", func(table *schema.Blueprint) {
		table.Text("theme").Default("default")
		table.Check("sites_theme_check", "theme ~ '^[a-z][a-z0-9-]{0,63}$'")
	}); err != nil {
		return fmt.Errorf("adding the site theme: %w", err)
	}

	return nil
}
