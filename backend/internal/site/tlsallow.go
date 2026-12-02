package site

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
)

// Errors returned by TLSPermission.Allow.
var (
	ErrBadSecret = errors.New("wrong internal secret")
	ErrDenied    = errors.New("host not allowed")
)

// HostChecker answers whether a host belongs to a site.
type HostChecker interface {
	ByHost(ctx context.Context, host string) (Site, error)
}

// TLSPermission answers Caddy's on-demand TLS ask endpoint.
type TLSPermission struct {
	secret string
	hosts  HostChecker
}

// NewTLSPermission builds the permission check on top of the site lookup.
func NewTLSPermission(secret string, hosts HostChecker) TLSPermission {
	return TLSPermission{secret: secret, hosts: hosts}
}

// Allow reports whether a certificate may be issued for domain. Only hosts that
// exist in site_domains are allowed; a failed lookup fails closed.
func (p TLSPermission) Allow(ctx context.Context, secret, domain string) error {
	if subtle.ConstantTimeCompare([]byte(secret), []byte(p.secret)) != 1 {
		return ErrBadSecret
	}

	host, ok := normalizeHost(domain)
	if !ok {
		return ErrInvalidHost
	}

	if _, err := p.hosts.ByHost(ctx, host); err != nil {
		if errors.Is(err, ErrNotFound) {
			return ErrDenied
		}
		return fmt.Errorf("checking site host: %w", err)
	}

	return nil
}
