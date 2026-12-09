// Package migrations lists the application's migrations.
package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_08_000000_create_auth_tables", Run: createAuthTables},
	{Name: "2026_12_09_000000_create_site_tables", Run: createSiteTables},
	{Name: "2026_12_09_000001_create_page_tables", Run: createPageTables},
	{Name: "2026_12_09_000002_create_page_types", Run: createPageTypes},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
}
