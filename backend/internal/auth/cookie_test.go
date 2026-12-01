package auth

import (
	"strings"
	"testing"
	"time"
)

func TestCookieAttributes(t *testing.T) {
	header := Cookie("token-value", 7*24*time.Hour)

	for _, want := range []string{
		"cms_session=token-value",
		"Path=/",
		"HttpOnly",
		"Secure",
		"SameSite=Lax",
		"Max-Age=604800",
	} {
		if !strings.Contains(header, want) {
			t.Errorf("Cookie() = %q, want it to contain %q", header, want)
		}
	}
}

func TestClearCookieRemovesSession(t *testing.T) {
	header := ClearCookie()

	for _, want := range []string{"cms_session=", "Max-Age=0", "HttpOnly", "SameSite=Lax"} {
		if !strings.Contains(header, want) {
			t.Errorf("ClearCookie() = %q, want it to contain %q", header, want)
		}
	}
}

func TestTokenIsRandomAndHashed(t *testing.T) {
	first, firstHash, err := newToken()
	if err != nil {
		t.Fatalf("newToken() error = %v", err)
	}
	second, _, err := newToken()
	if err != nil {
		t.Fatalf("newToken() error = %v", err)
	}

	if first == second {
		t.Fatal("two session tokens are equal")
	}
	if string(firstHash) == first {
		t.Fatal("the stored hash equals the raw token")
	}
	if string(hashToken(first)) != string(firstHash) {
		t.Fatal("hashToken() is not deterministic")
	}
	if len(firstHash) != 32 {
		t.Fatalf("token hash length = %d, want 32", len(firstHash))
	}
}
