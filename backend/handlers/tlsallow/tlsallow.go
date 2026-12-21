// Package tlsallow answers Caddy's on-demand TLS ask: a certificate may be
// issued only for a host that belongs to a site.
package tlsallow

import (
	"context"
	"crypto/subtle"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"github.com/igorkrosh/root-cms/backend/actions"
	"github.com/igorkrosh/root-cms/backend/services"
	"github.com/igorkrosh/root-cms/backend/support/api"
	"github.com/igorkrosh/root-cms/backend/support/tenant"
)

// Show allows a certificate only for a host in site_domains. Caddy treats any
// 2xx as allow and everything else as deny, so a missing secret, an invalid
// host or a failed lookup all fail closed.
func Show(r *web.Request) *web.Response {
	secret := services.From(r).InternalAPISecret
	given := r.URL.Query().Get("secret")
	if secret == "" || subtle.ConstantTimeCompare([]byte(given), []byte(secret)) != 1 {
		return api.Fail(http.StatusForbidden, "forbidden", "invalid internal secret")
	}

	host, ok := actions.NormalizeHost(r.URL.Query().Get("domain"))
	if !ok {
		return api.Fail(http.StatusBadRequest, "invalid_request", "the domain is not a valid DNS name")
	}

	allowed, err := tenant.Value(r, tenant.Scope{Host: host}, func(ctx context.Context) (bool, error) {
		var found int
		err := db.SelectOneInto(ctx, &found, `SELECT 1 FROM site_domains WHERE host = ?`, host)
		if db.IsNotFound(err) {
			return false, nil
		}
		if err != nil {
			return false, err
		}

		return true, nil
	})
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return api.Fail(http.StatusForbidden, "forbidden", "the domain belongs to no site")
	}

	return web.NoContent()
}
