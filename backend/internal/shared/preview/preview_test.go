package preview

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func newTestSigner(now time.Time) *Signer {
	signer := NewSigner("0123456789abcdef0123456789abcdef", 15*time.Minute)
	signer.now = func() time.Time { return now }
	return signer
}

func TestSignAndVerify(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	signer := newTestSigner(now)
	siteID, pageID, draftID := uuid.New(), uuid.New(), uuid.New()

	token, expiresAt := signer.Sign(siteID, pageID, draftID, uuid.Nil)
	if !expiresAt.Equal(now.Add(15 * time.Minute)) {
		t.Errorf("expiresAt = %s, want %s", expiresAt, now.Add(15*time.Minute))
	}

	claims, err := signer.Verify(token)
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if claims.SiteID != siteID || claims.PageID != pageID || claims.DraftID != draftID {
		t.Errorf("claims = %+v", claims)
	}
	if claims.VersionID != uuid.Nil {
		t.Errorf("version = %s, want nil", claims.VersionID)
	}
	if !claims.ExpiresAt.Equal(expiresAt) {
		t.Errorf("claims expiry = %s, want %s", claims.ExpiresAt, expiresAt)
	}
}

func TestVerifyRejectsExpiredToken(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	signer := newTestSigner(now)
	token, expiresAt := signer.Sign(uuid.New(), uuid.New(), uuid.New(), uuid.Nil)

	later := expiresAt // exactly at expiry counts as expired
	signer.now = func() time.Time { return later }

	if _, err := signer.Verify(token); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("Verify() error = %v, want ErrInvalidToken", err)
	}
}

func TestVerifyRejectsTampering(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	signer := newTestSigner(now)
	token, _ := signer.Sign(uuid.New(), uuid.New(), uuid.New(), uuid.Nil)

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("token = %q", token)
	}

	payload := parts[1]
	payload = flipFirst(payload) + payload[1:]
	signature := parts[2]
	signature = flipFirst(signature) + signature[1:]

	if _, err := signer.Verify(parts[0] + "." + payload + "." + parts[2]); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("payload tampering = %v, want ErrInvalidToken", err)
	}
	if _, err := signer.Verify(parts[0] + "." + parts[1] + "." + signature); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("signature tampering = %v, want ErrInvalidToken", err)
	}
}

func flipFirst(value string) string {
	if value[0] == 'A' {
		return "B"
	}
	return "A"
}

func TestVerifyRejectsWrongSecret(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	signer := newTestSigner(now)
	token, _ := signer.Sign(uuid.New(), uuid.New(), uuid.New(), uuid.Nil)

	other := newTestSigner(now)
	other.secret = []byte("another-secret-another-secret-1234")

	if _, err := other.Verify(token); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("Verify() error = %v, want ErrInvalidToken", err)
	}
}

func TestVerifyRejectsMalformedTokens(t *testing.T) {
	signer := newTestSigner(time.Now())

	for _, token := range []string{"", "v1", "v1.a", "v2.a.b", "v1.not-base64.not-base64"} {
		if _, err := signer.Verify(token); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("Verify(%q) = %v, want ErrInvalidToken", token, err)
		}
	}
}
