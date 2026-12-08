// Package migrations lists the application's migrations.
package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_08_000000_create_auth_tables", Run: createAuthTables},
}
