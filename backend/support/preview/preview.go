// Package preview signs and verifies stateless bearer tokens for unpublished
// page versions. A token names one site, page and version and expires after a
// fixed time; rotating the secret invalidates every issued token.
package preview

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"uuid"
)

const tokenVersion = "v1"

var (
	// ErrInvalid means the token is malformed or its signature does not match.
	ErrInvalid = errors.New("invalid preview token")
	// ErrExpired means the token's expiry has passed.
	ErrExpired = errors.New("preview token expired")
)

// Claims is the signed payload of a preview token.
type Claims struct {
	SiteID    uuid.UUID `json:"site_id"`
	PageID    uuid.UUID `json:"page_id"`
	VersionID uuid.UUID `json:"version_id"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Sign returns a v1 preview token for the claims.
func Sign(secret string, claims Claims) (string, error) {
	if secret == "" {
		return "", ErrInvalid
	}

	payload, err := json.Marshal(claims)
	if err != nil {
		return "", ErrInvalid
	}

	encoded := base64.RawURLEncoding.EncodeToString(payload)
	signed := tokenVersion + "." + encoded
	signature := sign(secret, signed)

	return signed + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

// Verify checks the signature and expiry of a preview token at now.
func Verify(secret, token string, now time.Time) (Claims, error) {
	if secret == "" {
		return Claims{}, ErrInvalid
	}

	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] != tokenVersion {
		return Claims{}, ErrInvalid
	}

	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return Claims{}, ErrInvalid
	}

	expected := sign(secret, parts[0]+"."+parts[1])
	if !hmac.Equal(signature, expected) {
		return Claims{}, ErrInvalid
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, ErrInvalid
	}

	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return Claims{}, ErrInvalid
	}
	if claims.SiteID == uuid.Nil() || claims.PageID == uuid.Nil() || claims.VersionID == uuid.Nil() {
		return Claims{}, ErrInvalid
	}
	if !now.Before(claims.ExpiresAt) {
		return Claims{}, ErrExpired
	}

	return claims, nil
}

func sign(secret, message string) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(message))

	return mac.Sum(nil)
}
