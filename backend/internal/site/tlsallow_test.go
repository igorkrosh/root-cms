package site

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type fakeHosts map[string]Site

func (f fakeHosts) ByHost(_ context.Context, host string) (Site, error) {
	if found, ok := f[host]; ok {
		return found, nil
	}
	return Site{}, ErrNotFound
}

func TestTLSPermissionAllowsKnownHost(t *testing.T) {
	p := NewTLSPermission("s3cret", fakeHosts{
		"site-a.localhost": {ID: uuid.New(), Name: "Site A"},
	})

	for _, host := range []string{"site-a.localhost", "SITE-A.LocalHost.", "site-a.localhost:443"} {
		t.Run(host, func(t *testing.T) {
			if err := p.Allow(context.Background(), "s3cret", host); err != nil {
				t.Errorf("Allow(%q) = %v, want nil", host, err)
			}
		})
	}
}

func TestTLSPermissionDeniesUnknownHost(t *testing.T) {
	p := NewTLSPermission("s3cret", fakeHosts{})

	if err := p.Allow(context.Background(), "s3cret", "example.com"); !errors.Is(err, ErrDenied) {
		t.Errorf("Allow() = %v, want ErrDenied", err)
	}
}

func TestTLSPermissionRejectsBadSecret(t *testing.T) {
	p := NewTLSPermission("s3cret", fakeHosts{"site-a.localhost": {}})

	for _, secret := range []string{"", "wrong", "s3cret "} {
		if err := p.Allow(context.Background(), secret, "site-a.localhost"); !errors.Is(err, ErrBadSecret) {
			t.Errorf("Allow(secret=%q) = %v, want ErrBadSecret", secret, err)
		}
	}
}

func TestTLSPermissionRejectsInvalidHost(t *testing.T) {
	p := NewTLSPermission("s3cret", fakeHosts{})

	for _, host := range []string{
		"",
		".example.com",
		"example..com",
		"exa mple.com",
		"пример.рф",
		"-example.com",
		"example-.com",
	} {
		if err := p.Allow(context.Background(), "s3cret", host); !errors.Is(err, ErrInvalidHost) {
			t.Errorf("Allow(domain=%q) = %v, want ErrInvalidHost", host, err)
		}
	}
}
