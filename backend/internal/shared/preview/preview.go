// Package preview signs short-lived links to unpublished page drafts and versions.
package preview

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ErrInvalidToken is returned for a malformed, tampered or expired token.
var ErrInvalidToken = errors.New("invalid preview token")

const tokenVersion = "v1"

// Claims are the parts of a preview link that the renderer needs. Exactly one
// of DraftID and VersionID is set.
type Claims struct {
	SiteID    uuid.UUID
	PageID    uuid.UUID
	DraftID   uuid.UUID
	VersionID uuid.UUID
	ExpiresAt time.Time
}

type wireClaims struct {
	SiteID    string `json:"sid"`
	PageID    string `json:"pid"`
	DraftID   string `json:"did"`
	VersionID string `json:"vid"`
	ExpiresAt int64  `json:"exp"`
}

// Signer creates and verifies preview tokens with one secret and TTL.
type Signer struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

// NewSigner binds the signer to the preview secret and link lifetime.
func NewSigner(secret string, ttl time.Duration) *Signer {
	return &Signer{
		secret: []byte(secret),
		ttl:    ttl,
		now:    time.Now,
	}
}

// Sign returns the token and the instant it expires.
func (s *Signer) Sign(siteID, pageID, draftID, versionID uuid.UUID) (string, time.Time) {
	expiresAt := s.now().Add(s.ttl).UTC()
	payload, err := json.Marshal(wireClaims{
		SiteID:    siteID.String(),
		PageID:    pageID.String(),
		DraftID:   draftID.String(),
		VersionID: versionID.String(),
		ExpiresAt: expiresAt.Unix(),
	})
	if err != nil {
		// The payload is a struct of strings and an integer; this cannot fail.
		panic(err)
	}

	encoded := base64.RawURLEncoding.EncodeToString(payload)
	return tokenVersion + "." + encoded + "." + s.sign(encoded), expiresAt
}

// Verify checks the signature, the format and the expiry.
func (s *Signer) Verify(token string) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 || parts[0] != tokenVersion {
		return Claims{}, ErrInvalidToken
	}

	expected := s.sign(parts[1])
	if !hmac.Equal([]byte(expected), []byte(parts[2])) {
		return Claims{}, ErrInvalidToken
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, ErrInvalidToken
	}

	var wire wireClaims
	if err := json.Unmarshal(payload, &wire); err != nil {
		return Claims{}, ErrInvalidToken
	}

	siteID, err := uuid.Parse(wire.SiteID)
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	pageID, err := uuid.Parse(wire.PageID)
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	draftID, err := uuid.Parse(wire.DraftID)
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	versionID, err := uuid.Parse(wire.VersionID)
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	if draftID == uuid.Nil && versionID == uuid.Nil {
		return Claims{}, ErrInvalidToken
	}

	expiresAt := time.Unix(wire.ExpiresAt, 0).UTC()
	if !expiresAt.After(s.now()) {
		return Claims{}, ErrInvalidToken
	}

	return Claims{
		SiteID:    siteID,
		PageID:    pageID,
		DraftID:   draftID,
		VersionID: versionID,
		ExpiresAt: expiresAt,
	}, nil
}

func (s *Signer) sign(encoded string) string {
	mac := hmac.New(sha256.New, s.secret)
	_, _ = mac.Write([]byte(encoded))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
