package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"root-cms/internal/shared/sqlc"
	"root-cms/internal/user"
)

// ErrNoSession is returned when a token has no live session.
var ErrNoSession = errors.New("session not found")

// SessionStore persists sessions over sqlc.
type SessionStore struct {
	q *sqlc.Queries
}

// NewSessionStore binds the store to a querier.
func NewSessionStore(db sqlc.DBTX) *SessionStore {
	return &SessionStore{q: sqlc.New(db)}
}

// Create stores a session; only the hash of the token is written.
func (s *SessionStore) Create(
	ctx context.Context,
	userID uuid.UUID,
	tokenHash []byte,
	expiresAt time.Time,
	ip, userAgent string,
) error {
	err := s.q.CreateSession(ctx, sqlc.CreateSessionParams{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
		Ip:        ip,
		UserAgent: userAgent,
	})
	if err != nil {
		return fmt.Errorf("creating session: %w", err)
	}

	return nil
}

// UserByTokenHash returns the owner of a live session.
func (s *SessionStore) UserByTokenHash(ctx context.Context, tokenHash []byte) (user.User, error) {
	row, err := s.q.GetSessionUser(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return user.User{}, ErrNoSession
	}
	if err != nil {
		return user.User{}, fmt.Errorf("finding session: %w", err)
	}

	return user.User{
		ID:           row.ID,
		Email:        row.Email,
		PasswordHash: row.PasswordHash,
		IsActive:     row.IsActive,
	}, nil
}

// Delete removes the session of a token; an absent session is not an error.
func (s *SessionStore) Delete(ctx context.Context, tokenHash []byte) error {
	if err := s.q.DeleteSession(ctx, tokenHash); err != nil {
		return fmt.Errorf("deleting session: %w", err)
	}

	return nil
}
