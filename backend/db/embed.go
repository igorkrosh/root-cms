// Package db embeds the schema migrations: the image is self-contained and
// applies them at startup.
package db

import "embed"

// Migrations is the goose migration set, applied by internal/shared/migrate.
//
//go:embed migrations/*.sql
var Migrations embed.FS
