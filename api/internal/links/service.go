package links

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
)

var (
	ErrSlugTaken     = errors.New("links: slug already taken")
	ErrInvalidURL    = errors.New("links: destination must be a public http or https url")
	ErrReservedSlug  = errors.New("links: slug is reserved")
	ErrInvalidSlug   = errors.New("links: slug must be 3-32 characters of a-z, 0-9, dash or underscore")
	ErrSlugExhausted = errors.New("links: could not allocate a free slug")
	ErrTitleTooLong  = errors.New("links: title must be 200 characters or fewer")
)

const (
	maxDestinationLen = 2048
	maxTitleLen       = 200
	maxSlugAttempts   = 5
	slugAlphabet      = "abcdefghijklmnopqrstuvwxyz0123456789"
	slugLength        = 7
)

var slugPattern = regexp.MustCompile(`^[a-z0-9_-]{3,32}$`)

type CreateInput struct {
	Destination string
	CustomSlug  string
	Title       string
}

type UpdateInput struct {
	Destination *string
	Title       *string
	Disabled    *bool
}

// HostBlocker is satisfied by the abuse blocklist in a later task.
type HostBlocker interface {
	Blocked(ctx context.Context, host string) (bool, error)
}

type noopBlocker struct{}

func (noopBlocker) Blocked(context.Context, string) (bool, error) { return false, nil }

type Service struct {
	q             *sqlcgen.Queries
	cache         *Cache
	blocker       HostBlocker
	SlugGenerator func() (string, error)
}

func NewService(q *sqlcgen.Queries, cache *Cache, blocker HostBlocker) *Service {
	if blocker == nil {
		blocker = noopBlocker{}
	}
	return &Service{q: q, cache: cache, blocker: blocker, SlugGenerator: RandomSlug}
}

func (s *Service) Create(ctx context.Context, userID int64, in CreateInput) (Link, error) {
	destination, err := s.validateDestination(ctx, in.Destination)
	if err != nil {
		return Link{}, err
	}
	title := strings.TrimSpace(in.Title)
	if len(title) > maxTitleLen {
		return Link{}, ErrTitleTooLong
	}

	if in.CustomSlug != "" {
		slug := strings.ToLower(strings.TrimSpace(in.CustomSlug))
		if IsReserved(slug) {
			return Link{}, ErrReservedSlug
		}
		if !slugPattern.MatchString(slug) {
			return Link{}, ErrInvalidSlug
		}
		return s.insert(ctx, userID, slug, destination, title)
	}

	for attempt := 0; attempt < maxSlugAttempts; attempt++ {
		slug, err := s.SlugGenerator()
		if err != nil {
			return Link{}, fmt.Errorf("links: generate slug: %w", err)
		}
		link, err := s.insert(ctx, userID, slug, destination, title)
		if err == nil {
			return link, nil
		}
		if !errors.Is(err, ErrSlugTaken) {
			return Link{}, err
		}
	}
	return Link{}, ErrSlugExhausted
}

func (s *Service) insert(ctx context.Context, userID int64, slug, destination, title string) (Link, error) {
	var titleArg *string
	if title != "" {
		titleArg = &title
	}
	row, err := s.q.InsertLink(ctx, sqlcgen.InsertLinkParams{
		UserID:      userID,
		Slug:        slug,
		Destination: destination,
		Title:       titleArg,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Link{}, ErrSlugTaken
		}
		return Link{}, fmt.Errorf("links: insert: %w", err)
	}
	return toLink(row), nil
}

func (s *Service) List(ctx context.Context, userID int64, afterCreated *time.Time, afterID *int64, q string, limit int32) ([]Link, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	search := strings.TrimSpace(q)
	var searchArg *string
	if search != "" {
		searchArg = &search
	}

	rows, err := s.q.ListLinksByUser(ctx, sqlcgen.ListLinksByUserParams{
		UserID:       userID,
		AfterCreated: afterCreated,
		AfterID:      afterID,
		Q:            searchArg,
		RowLimit:     limit,
	})
	if err != nil {
		return nil, fmt.Errorf("links: list: %w", err)
	}

	out := make([]Link, 0, len(rows))
	for _, row := range rows {
		out = append(out, toLink(row))
	}
	return out, nil
}

func (s *Service) Update(ctx context.Context, userID, id int64, in UpdateInput) (Link, error) {
	var destination *string
	if in.Destination != nil {
		validated, err := s.validateDestination(ctx, *in.Destination)
		if err != nil {
			return Link{}, err
		}
		destination = &validated
	}
	var title *string
	if in.Title != nil {
		trimmed := strings.TrimSpace(*in.Title)
		if len(trimmed) > maxTitleLen {
			return Link{}, ErrTitleTooLong
		}
		title = &trimmed
	}

	row, err := s.q.UpdateLink(ctx, sqlcgen.UpdateLinkParams{
		ID:          id,
		UserID:      userID,
		Destination: destination,
		Title:       title,
		Disabled:    in.Disabled,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Link{}, ErrNotFound
	}
	if err != nil {
		return Link{}, fmt.Errorf("links: update: %w", err)
	}
	if s.cache != nil {
		s.cache.Delete(row.Slug)
	}
	return toLink(row), nil
}

func (s *Service) Delete(ctx context.Context, userID, id int64) error {
	row, err := s.q.GetLinkByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("links: load: %w", err)
	}
	if row.UserID != userID {
		return ErrNotFound
	}

	deleted, err := s.q.DeleteLink(ctx, sqlcgen.DeleteLinkParams{ID: id, UserID: userID})
	if err != nil {
		return fmt.Errorf("links: delete: %w", err)
	}
	if deleted == 0 {
		return ErrNotFound
	}
	if s.cache != nil {
		s.cache.Delete(row.Slug)
	}
	return nil
}

// Get returns one link owned by userID, or ErrNotFound. Missing and
// not-yours are the same error so the endpoint cannot be used to probe which
// ids exist.
func (s *Service) Get(ctx context.Context, userID, id int64) (Link, error) {
	row, err := s.q.GetLinkByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Link{}, ErrNotFound
	}
	if err != nil {
		return Link{}, fmt.Errorf("links: load: %w", err)
	}
	if row.UserID != userID {
		return Link{}, ErrNotFound
	}
	return toLink(row), nil
}

// OwnerOf returns the user that owns a link, or ErrNotFound.
func (s *Service) OwnerOf(ctx context.Context, id int64) (int64, error) {
	row, err := s.q.GetLinkByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("links: owner: %w", err)
	}
	return row.UserID, nil
}

func (s *Service) Disable(ctx context.Context, slug string) error {
	trimmed := strings.ToLower(strings.TrimSpace(slug))
	_, err := s.q.DisableLinkBySlug(ctx, trimmed)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("links: disable: %w", err)
	}
	if s.cache != nil {
		s.cache.Delete(trimmed)
	}
	return nil
}

func (s *Service) validateDestination(ctx context.Context, raw string) (string, error) {
	destination := strings.TrimSpace(raw)
	if destination == "" || len(destination) > maxDestinationLen {
		return "", ErrInvalidURL
	}
	parsed, err := url.Parse(destination)
	if err != nil || parsed.Host == "" {
		return "", ErrInvalidURL
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", ErrInvalidURL
	}
	blocked, err := s.blocker.Blocked(ctx, strings.ToLower(parsed.Hostname()))
	if err != nil {
		return "", fmt.Errorf("links: blocklist check: %w", err)
	}
	if blocked {
		return "", ErrInvalidURL
	}
	return destination, nil
}

func toLink(row sqlcgen.Link) Link {
	title := ""
	if row.Title != nil {
		title = *row.Title
	}
	return Link{
		ID:          row.ID,
		UserID:      row.UserID,
		Slug:        row.Slug,
		Destination: row.Destination,
		Title:       title,
		ClickCount:  row.ClickCount,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
		Disabled:    row.DisabledAt != nil,
	}
}

// RandomSlug returns a 7 character base36 slug. The alphabet is lowercase
// because the redirect handler lowercases the path segment, and a mixed-case
// slug would never match itself.
func RandomSlug() (string, error) {
	buf := make([]byte, slugLength)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	out := make([]byte, slugLength)
	for i, b := range buf {
		out[i] = slugAlphabet[int(b)%len(slugAlphabet)]
	}
	return string(out), nil
}
