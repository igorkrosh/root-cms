package preview_test

import (
	"errors"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/igorkrosh/root-cms/backend/support/preview"
)

func TestATokenRoundTripsUntilItExpires(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	claims := preview.Claims{
		SiteID:    uuid.NewV7(),
		PageID:    uuid.NewV7(),
		VersionID: uuid.NewV7(),
		ExpiresAt: now.Add(15 * time.Minute),
	}

	token, err := preview.Sign("secret-one", claims)
	if err != nil {
		t.Fatalf("signing: %v", err)
	}
	if !strings.HasPrefix(token, "v1.") || len(strings.Split(token, ".")) != 3 {
		t.Fatalf("token = %q, want v1.<payload>.<signature>", token)
	}

	got, err := preview.Verify("secret-one", token, now)
	if err != nil {
		t.Fatalf("verifying: %v", err)
	}
	if got.SiteID != claims.SiteID || got.PageID != claims.PageID || got.VersionID != claims.VersionID {
		t.Fatalf("claims = %+v, want %+v", got, claims)
	}

	if _, err := preview.Verify("secret-one", token, claims.ExpiresAt); !errors.Is(err, preview.ErrExpired) {
		t.Fatalf("verify at expiry = %v, want ErrExpired", err)
	}
}

func TestTamperedTokensAreRejected(t *testing.T) {
	claims := preview.Claims{
		SiteID:    uuid.NewV7(),
		PageID:    uuid.NewV7(),
		VersionID: uuid.NewV7(),
		ExpiresAt: time.Now().Add(time.Hour),
	}
	token, err := preview.Sign("secret-one", claims)
	if err != nil {
		t.Fatalf("signing: %v", err)
	}
	parts := strings.Split(token, ".")

	if _, err := preview.Verify("secret-two", token, time.Now()); !errors.Is(err, preview.ErrInvalid) {
		t.Fatalf("wrong secret = %v, want ErrInvalid", err)
	}
	if _, err := preview.Verify("secret-one", parts[0]+"."+parts[1]+".AAAA", time.Now()); !errors.Is(err, preview.ErrInvalid) {
		t.Fatalf("tampered signature = %v, want ErrInvalid", err)
	}
	if _, err := preview.Verify("secret-one", parts[0]+".AAAA."+parts[2], time.Now()); !errors.Is(err, preview.ErrInvalid) {
		t.Fatalf("tampered payload = %v, want ErrInvalid", err)
	}
	for _, malformed := range []string{"", "v1", "v1.only", "v2." + parts[1] + "." + parts[2], "junk"} {
		if _, err := preview.Verify("secret-one", malformed, time.Now()); !errors.Is(err, preview.ErrInvalid) {
			t.Fatalf("verify %q = %v, want ErrInvalid", malformed, err)
		}
	}
	if _, err := preview.Sign("", claims); !errors.Is(err, preview.ErrInvalid) {
		t.Fatalf("empty secret sign = %v, want ErrInvalid", err)
	}
	if _, err := preview.Verify("", token, time.Now()); !errors.Is(err, preview.ErrInvalid) {
		t.Fatalf("empty secret verify = %v, want ErrInvalid", err)
	}
}
