// Package site owns sites and their domains.
package site

import (
	"crypto/subtle"
	"errors"
	"strings"
)

// Errors returned by TLSPermission.Allow.
var (
	ErrBadSecret   = errors.New("wrong internal secret")
	ErrInvalidHost = errors.New("invalid host")
	ErrDenied      = errors.New("host not allowed")
)

// TLSPermission answers Caddy's on-demand TLS ask endpoint.
type TLSPermission struct {
	secret  string
	devOpen bool
}

// NewTLSPermission builds the permission check for the given build environment.
func NewTLSPermission(secret, buildEnv string) TLSPermission {
	return TLSPermission{secret: secret, devOpen: buildEnv == "dev"}
}

// Allow reports whether a certificate may be issued for domain.
//
// shortcut: dev allows any syntactically valid host, because certificates come
// from Caddy's internal CA and are not publicly trusted; prod denies every host
// until the site_domains lookup exists. Upgrade when the site schema lands.
func (p TLSPermission) Allow(secret, domain string) error {
	if subtle.ConstantTimeCompare([]byte(secret), []byte(p.secret)) != 1 {
		return ErrBadSecret
	}
	if _, ok := normalizeHost(domain); !ok {
		return ErrInvalidHost
	}
	if !p.devOpen {
		return ErrDenied
	}
	return nil
}

// normalizeHost accepts lowercase DNS names only; SNI may carry a trailing dot
// or mixed case, anything else is rejected.
func normalizeHost(host string) (string, bool) {
	host = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	if host == "" || len(host) > 253 {
		return "", false
	}
	for _, label := range strings.Split(host, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return "", false
		}
		for _, r := range label {
			switch {
			case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-':
			default:
				return "", false
			}
		}
	}
	return host, true
}
