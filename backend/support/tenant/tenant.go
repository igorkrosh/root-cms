// Package tenant runs a request's database work in a transaction that carries
// the Postgres RLS scope. Settings are transaction-local, so a pooled
// connection never leaks them to the next user.
package tenant

import (
	"context"
	"fmt"
	"uuid"

	"go.laravel.com/db"
)

// Scope is the tenant context of one transaction. The zero value leaves every
// setting empty, which makes the RLS policies match nothing.
type Scope struct {
	SiteID    uuid.UUID
	UserID    string
	Host      string
	Workspace bool
}

// Run runs fn in a transaction with the scope applied.
func Run(ctx context.Context, scope Scope, fn func(context.Context) error) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := apply(ctx, scope); err != nil {
			return err
		}

		return fn(ctx)
	})
}

// Value runs fn in a transaction with the scope applied and returns its value.
func Value[T any](ctx context.Context, scope Scope, fn func(context.Context) (T, error)) (T, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (T, error) {
		if err := apply(ctx, scope); err != nil {
			var zero T

			return zero, err
		}

		return fn(ctx)
	})
}

func apply(ctx context.Context, scope Scope) error {
	_, err := db.Exec(ctx, `
		SELECT set_config('app.site_id', $1, true),
		       set_config('app.user_id', $2, true),
		       set_config('app.host', $3, true),
		       set_config('app.workspace', $4, true)`,
		idSetting(scope.SiteID),
		scope.UserID,
		scope.Host,
		onOff(scope.Workspace),
	)
	if err != nil {
		return fmt.Errorf("setting tenant scope: %w", err)
	}

	return nil
}

func idSetting(id uuid.UUID) string {
	if id == uuid.Nil() {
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
