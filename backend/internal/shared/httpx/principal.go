// Package httpx holds HTTP plumbing shared by features.
package httpx

import (
	"context"
	"slices"

	"github.com/google/uuid"
)

// Principal is the authenticated identity of a request. Features read it from
// the context, so they never import the auth feature.
type Principal struct {
	UserID      uuid.UUID
	Permissions []string
}

// HasPermission reports whether the principal holds the permission.
func (p Principal) HasPermission(name string) bool {
	return slices.Contains(p.Permissions, name)
}

type principalKey struct{}

// WithPrincipal stores the principal in the context.
func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, principal)
}

// PrincipalFromContext returns the principal stored by the session middleware.
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(principalKey{}).(Principal)
	return principal, ok
}
