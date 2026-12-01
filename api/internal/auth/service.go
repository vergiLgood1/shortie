package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
)

var (
	ErrEmailTaken         = errors.New("auth: email already registered")
	ErrInvalidCredentials = errors.New("auth: invalid email or password")
	ErrInvalidInput       = errors.New("auth: invalid input")
	ErrInvalidPassword    = errors.New("auth: invalid password")
	ErrTooManyAttempts    = errors.New("auth: too many failed sign-in attempts")
)

type User struct {
	ID            int64
	Email         string
	EmailVerified bool
}

type Service struct {
	q        *sqlcgen.Queries
	sessions *SessionStore
	guard    *loginGuard
	now      func() time.Time
}

func NewService(q *sqlcgen.Queries, now func() time.Time) *Service {
	return &Service{q: q, sessions: NewSessionStore(q, now), guard: newLoginGuard(now), now: now}
}

func (s *Service) Signup(ctx context.Context, email, password string) (User, string, error) {
	email = normalizeEmail(email)
	if !validEmail(email) || !validPassword(password) {
		return User{}, "", ErrInvalidInput
	}

	hash, err := HashPassword(password)
	if err != nil {
		return User{}, "", err
	}

	row, err := s.q.CreateUser(ctx, sqlcgen.CreateUserParams{Email: email, PasswordHash: hash})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return User{}, "", ErrEmailTaken
		}
		return User{}, "", fmt.Errorf("auth: create user: %w", err)
	}

	token, _, err := s.sessions.Create(ctx, row.ID, nil)
	if err != nil {
		return User{}, "", err
	}
	return toUser(row), token, nil
}

func (s *Service) Login(ctx context.Context, email, password string, ipHash []byte) (User, string, error) {
	email = normalizeEmail(email)
	if s.guard.blocked(email) {
		return User{}, "", ErrTooManyAttempts
	}

	row, err := s.q.GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		verifyDummy(password)
		s.guard.fail(email)
		return User{}, "", ErrInvalidCredentials
	}
	if err != nil {
		return User{}, "", fmt.Errorf("auth: load user: %w", err)
	}
	if !VerifyPassword(row.PasswordHash, password) {
		s.guard.fail(email)
		return User{}, "", ErrInvalidCredentials
	}
	s.guard.reset(email)

	token, _, err := s.sessions.Create(ctx, row.ID, ipHash)
	if err != nil {
		return User{}, "", err
	}
	return toUser(row), token, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	return s.sessions.Delete(ctx, token)
}

// ChangePassword verifies the current password, writes a new hash, keeps the
// session that asked for the change, and ends every other one. It also drops
// unused reset tokens: a link minted before the change must not set a new
// password afterwards.
func (s *Service) ChangePassword(ctx context.Context, userID int64, currentToken, current, next string) error {
	row, err := s.q.GetUserByID(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidPassword
	}
	if err != nil {
		return fmt.Errorf("auth: load user: %w", err)
	}
	if !VerifyPassword(row.PasswordHash, current) {
		return ErrInvalidPassword
	}
	if !validPassword(next) || next == current {
		return ErrInvalidInput
	}

	hash, err := HashPassword(next)
	if err != nil {
		return err
	}
	// Prune first, write last: if a prune fails the password stays unchanged
	// and the caller gets an error, rather than a new password with the old
	// sessions and reset links still live.
	if err := s.sessions.DeleteOthers(ctx, userID, currentToken); err != nil {
		return err
	}
	if err := s.q.DeleteUnusedEmailTokensForUser(ctx, sqlcgen.DeleteUnusedEmailTokensForUserParams{
		UserID: userID,
		Kind:   tokenKindReset,
	}); err != nil {
		return fmt.Errorf("auth: drop reset tokens: %w", err)
	}
	if err := s.q.UpdatePasswordHash(ctx, sqlcgen.UpdatePasswordHashParams{ID: userID, PasswordHash: hash}); err != nil {
		return fmt.Errorf("auth: update password: %w", err)
	}
	return nil
}

// LogoutAll ends every session the user has, on every device.
func (s *Service) LogoutAll(ctx context.Context, userID int64) error {
	if err := s.q.DeleteSessionsForUser(ctx, userID); err != nil {
		return fmt.Errorf("auth: delete sessions: %w", err)
	}
	return nil
}

// DeleteAccount removes the user. Links, sessions, and click rows follow
// through ON DELETE CASCADE.
func (s *Service) DeleteAccount(ctx context.Context, userID int64, password string) error {
	row, err := s.q.GetUserByID(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidPassword
	}
	if err != nil {
		return fmt.Errorf("auth: load user: %w", err)
	}
	if !VerifyPassword(row.PasswordHash, password) {
		return ErrInvalidPassword
	}
	if err := s.q.DeleteUser(ctx, userID); err != nil {
		return fmt.Errorf("auth: delete user: %w", err)
	}
	return nil
}

func (s *Service) UserFromToken(ctx context.Context, token string) (User, error) {
	userID, err := s.sessions.UserID(ctx, token)
	if err != nil {
		return User{}, err
	}
	row, err := s.q.GetUserByID(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrInvalidSession
	}
	if err != nil {
		return User{}, fmt.Errorf("auth: load user: %w", err)
	}
	return toUser(row), nil
}

func toUser(row sqlcgen.User) User {
	return User{
		ID:            row.ID,
		Email:         row.Email,
		EmailVerified: row.EmailVerifiedAt != nil,
	}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validEmail(email string) bool {
	at := strings.IndexByte(email, '@')
	return at > 0 && at < len(email)-1 && len(email) <= 254
}

func validPassword(password string) bool {
	return len(password) >= 12 && len(password) <= 256
}
