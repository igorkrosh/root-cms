package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createSiteVariables stores the site-wide variables and their current values.
// One row per site; definitions reuse the page-type variable shape and values
// are validated against it.
func createSiteVariables(ctx context.Context) error {
	if err := schema.Create(ctx, "site_variables", func(table *schema.Blueprint) {
		table.ForeignUUID("site_id").Primary().References("sites", "id").CascadeOnDelete()
		table.JSONB("variables").Default("[]")
		table.JSONB("values").Default("{}")
		table.BigInteger("revision").Default(1)
		table.ForeignUUID("updated_by").Nullable().References("users", "id").NullOnDelete()
		table.Enum("actor_kind", "human", "agent", "mcp")
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Check("site_variables_variables_check", "jsonb_typeof(variables) = 'array'")
		table.Check("site_variables_values_check", "jsonb_typeof(values) = 'object'")
		table.Check("site_variables_revision_check", "revision > 0")
	}); err != nil {
		return fmt.Errorf("creating site variables: %w", err)
	}

	statements := []string{
		`ALTER TABLE site_variables ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE site_variables FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY site_variables_scope ON site_variables
			USING (site_id = nullif(current_setting('app.site_id', true), '')::uuid)`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return fmt.Errorf("applying site variables policies: %w", err)
		}
	}

	return nil
}
