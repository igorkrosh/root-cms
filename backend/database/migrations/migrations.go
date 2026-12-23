// Package migrations lists the application's migrations.
package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_08_000000_create_auth_tables", Run: createAuthTables},
	{Name: "2026_12_09_000000_create_site_tables", Run: createSiteTables},
	{Name: "2026_12_09_000001_create_page_tables", Run: createPageTables},
	{Name: "2026_12_09_000002_create_page_types", Run: createPageTypes},
	{Name: "2026_12_11_000000_add_page_type_versions", Run: addPageTypeVersions},
	{Name: "2026_12_11_000001_add_version_notes", Run: addVersionNotes},
	{Name: "2026_12_12_000000_create_media_table", Run: createMediaTable},
	{Name: "2026_12_13_000000_create_files_table", Run: createFilesTable},
	{Name: "2026_12_14_000000_create_site_variables", Run: createSiteVariables},
	{Name: "2026_12_19_000000_add_user_role", Run: addUserRole},
	{Name: "2026_12_22_000000_add_site_theme", Run: addSiteTheme},
	{Name: "2026_12_23_000000_create_settings_table", Run: createSettingsTable},
	{Name: "2026_12_23_000001_seed_preview_setting", Run: seedPreviewSetting},
	{Name: "2026_12_23_000002_rename_preview_setting_category", Run: renamePreviewSettingCategory},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
}
