package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
)

const (
	SessionCookieName = "shortie_session"
	// SecureSessionCookieName is only used when the public origin is https.
	// The __Host- prefix forbids a Domain attribute and forces Path=/.
	SecureSessionCookieName = "__Host-" + SessionCookieName
)

const (
	SessionTTL = 30 * 24 * time.Hour
	// SessionIdleTTL ends a session that stopped being used. A stolen cookie
	// therefore stops working even before its absolute expiry.
	SessionIdleTTL     = 7 * 24 * time.Hour
	sessionTouchPeriod = time.Hour
)

var ErrInvalidSession = errors.New("auth: invalid session")

type SessionStore struct {
	q   *sqlcgen.Queries
	now func() time.Time
}

func NewSessionStore(q *sqlcgen.Queries, now func() time.Time) *SessionStore {
	return &SessionStore{q: q, now: now}
}

// Create returns the raw token once. Only its SHA-256 is stored, so a database
// leak does not hand over live sessions.
func (s *SessionStore) Create(ctx context.Context, userID int64, ipHash []byte) (string, time.Time, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", time.Time{}, fmt.Errorf("auth: read token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	sum := sha256.Sum256([]byte(token))
	expires := s.now().Add(SessionTTL)

	if _, err := s.q.CreateSession(ctx, sqlcgen.CreateSessionParams{
		UserID:    userID,
		TokenHash: sum[:],
		ExpiresAt: expires,
		IpHash:    ipHash,
	}); err != nil {
		return "", time.Time{}, fmt.Errorf("auth: create session: %w", err)
	}
	return token, expires, nil
}

func (s *SessionStore) UserID(ctx context.Context, token string) (int64, error) {
	if token == "" {
		return 0, ErrInvalidSession
	}
	sum := sha256.Sum256([]byte(token))
	row, err := s.q.GetSessionByTokenHash(ctx, sum[:])
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrInvalidSession
	}
	if err != nil {
		return 0, fmt.Errorf("auth: load session: %w", err)
	}
	now := s.now()
	if now.After(row.ExpiresAt) || now.Sub(row.LastSeenAt) > SessionIdleTTL {
		_ = s.q.DeleteSessionByTokenHash(ctx, sum[:])
		return 0, ErrInvalidSession
	}
	// Writing on every request would be wasteful; one touch per hour keeps the
	// sliding window accurate enough.
	if now.Sub(row.LastSeenAt) > sessionTouchPeriod {
		_ = s.q.TouchSession(ctx, sqlcgen.TouchSessionParams{SeenAt: now, ID: row.ID})
	}
	return row.UserID, nil
}

func (s *SessionStore) Delete(ctx context.Context, token string) error {
	sum := sha256.Sum256([]byte(token))
	if err := s.q.DeleteSessionByTokenHash(ctx, sum[:]); err != nil {
		return fmt.Errorf("auth: delete session: %w", err)
	}
	return nil
}

// DeleteOthers ends every session for the user except the one holding token.
func (s *SessionStore) DeleteOthers(ctx context.Context, userID int64, token string) error {
	sum := sha256.Sum256([]byte(token))
	if err := s.q.DeleteOtherSessionsForUser(ctx, sqlcgen.DeleteOtherSessionsForUserParams{
		UserID:   userID,
		KeepHash: sum[:],
	}); err != nil {
		return fmt.Errorf("auth: delete other sessions: %w", err)
	}
	return nil
}
