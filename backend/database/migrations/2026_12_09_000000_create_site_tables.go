package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createSiteTables ports 0002_sites.sql from the previous backend: sites,
// their domains, the memberships that grant access, and the permissions the
// panel checks. Sites are workspace metadata and carry no site_id of their
// own; domains and memberships are RLS-scoped.
func createSiteTables(ctx context.Context) error {
	if err := schema.Create(ctx, "sites", func(table *schema.Blueprint) {
		table.UUID("id").Primary().Default(db.Raw("gen_random_uuid()"))
		table.Text("name")
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()
		table.Check("sites_name_check", "length(btrim(name)) > 0")
	}); err != nil {
		return fmt.Errorf("creating sites: %w", err)
	}

	if err := schema.Create(ctx, "site_domains", func(table *schema.Blueprint) {
		table.String("host").Primary()
		table.ForeignUUID("site_id").References("sites", "id").CascadeOnDelete()
		table.Timestamp("created_at").UseCurrent()
		table.Check("site_domains_host_check", "host = lower(host) AND length(host) > 0")
		table.Index("site_id")
	}); err != nil {
		return fmt.Errorf("creating site_domains: %w", err)
	}

	if err := schema.Create(ctx, "memberships", func(table *schema.Blueprint) {
		table.ForeignUUID("site_id").References("sites", "id").CascadeOnDelete()
		table.ForeignUUID("user_id").References("users", "id").CascadeOnDelete()
		table.Timestamp("created_at").UseCurrent()
		table.Primary("site_id", "user_id")
		table.Index("user_id")
	}); err != nil {
		return fmt.Errorf("creating memberships: %w", err)
	}

	if _, err := db.Exec(ctx, `
		INSERT INTO permissions (name) VALUES
		    ('site:manage'),
		    ('content:write'),
		    ('content:publish'),
		    ('media:manage'),
		    ('tokens:manage'),
		    ('users:manage')
		ON CONFLICT (name) DO NOTHING`); err != nil {
		return err
	}

	return applySitePolicies(ctx)
}

// applySitePolicies enables fail-closed RLS on the tables that are not
// workspace metadata. The app role is never the owner, so these policies apply
// to every runtime query.
func applySitePolicies(ctx context.Context) error {
	statements := []string{
		`ALTER TABLE site_domains ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE site_domains FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY site_domains_scope ON site_domains
			USING (
				site_id = nullif(current_setting('app.site_id', true), '')::uuid
				OR host = nullif(current_setting('app.host', true), '')
				OR current_setting('app.workspace', true) = 'on'
				OR site_id IN (
					SELECT m.site_id
					FROM memberships m
					WHERE m.user_id = nullif(current_setting('app.user_id', true), '')::uuid
				)
			)`,
		`ALTER TABLE memberships ENABLE ROW LEVEL SECURITY`,
		`ALTER TABLE memberships FORCE ROW LEVEL SECURITY`,
		`CREATE POLICY memberships_scope ON memberships
			USING (
				site_id = nullif(current_setting('app.site_id', true), '')::uuid
				OR user_id = nullif(current_setting('app.user_id', true), '')::uuid
				OR current_setting('app.workspace', true) = 'on'
			)`,
		`INSERT INTO role_permissions (role_id, permission_id)
		 SELECT r.id, p.id
		 FROM roles r
		 JOIN permissions p ON p.name IN (
		     'site:manage',
		     'content:write',
		     'content:publish',
		     'media:manage',
		     'tokens:manage',
		     'users:manage'
		 )
		 WHERE r.name = 'admin'
		 ON CONFLICT DO NOTHING`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return fmt.Errorf("applying site policies: %w", err)
		}
	}

	return nil
}
