package site

import (
	"errors"
	"testing"
)

func TestTLSPermissionDevAllowsAnyValidHost(t *testing.T) {
	p := NewTLSPermission("s3cret", "dev")

	for _, host := range []string{"site-a.localhost", "Example.COM.", "a-b.example.test"} {
		if err := p.Allow("s3cret", host); err != nil {
			t.Errorf("Allow(%q) = %v, want nil", host, err)
		}
	}
}

func TestTLSPermissionProdDenies(t *testing.T) {
	p := NewTLSPermission("s3cret", "prod")

	if err := p.Allow("s3cret", "example.com"); !errors.Is(err, ErrDenied) {
		t.Errorf("Allow() = %v, want ErrDenied", err)
	}
}

func TestTLSPermissionRejectsBadSecret(t *testing.T) {
	p := NewTLSPermission("s3cret", "dev")

	for _, secret := range []string{"", "wrong", "s3cret "} {
		if err := p.Allow(secret, "site-a.localhost"); !errors.Is(err, ErrBadSecret) {
			t.Errorf("Allow(secret=%q) = %v, want ErrBadSecret", secret, err)
		}
	}
}

func TestTLSPermissionRejectsInvalidHost(t *testing.T) {
	p := NewTLSPermission("s3cret", "dev")

	for _, host := range []string{
		"",
		".example.com",
		"example..com",
		"exa mple.com",
		"example.com:443",
		"пример.рф",
		"-example.com",
		"example-.com",
	} {
		if err := p.Allow("s3cret", host); !errors.Is(err, ErrInvalidHost) {
			t.Errorf("Allow(domain=%q) = %v, want ErrInvalidHost", host, err)
		}
	}
}
