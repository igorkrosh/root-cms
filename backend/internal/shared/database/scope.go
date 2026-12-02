// Package database owns the Postgres connection pool and tenant scope.
package database

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Scope is the tenant context of one transaction. The zero value leaves every
// setting empty, which makes the RLS policies match nothing.
type Scope struct {
	SiteID    uuid.UUID
	UserID    uuid.UUID
	Host      string
	Workspace bool
}

// WithScope runs fn in a transaction with the scope applied. Settings are
// transaction-local, so a pooled connection never leaks them to the next user.
func WithScope(
	ctx context.Context,
	pool *pgxpool.Pool,
	scope Scope,
	fn func(pgx.Tx) error,
) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
			SELECT set_config('app.site_id', $1, true),
			       set_config('app.user_id', $2, true),
			       set_config('app.host', $3, true),
			       set_config('app.workspace', $4, true)`,
			idSetting(scope.SiteID),
			idSetting(scope.UserID),
			scope.Host,
			onOff(scope.Workspace),
		)
		if err != nil {
			return fmt.Errorf("setting tenant scope: %w", err)
		}

		return fn(tx)
	})
}

func idSetting(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}
	return id.String()
}

func onOff(enabled bool) string {
	if enabled {
		return "on"
	}
	return ""
}
