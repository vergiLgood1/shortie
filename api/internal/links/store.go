package links

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"
)

// Store resolves a slug to a live link. Disabled and deleted links are misses.
type Store interface {
	Lookup(ctx context.Context, slug string) (Link, error)
}

type DBStore struct {
	q *sqlcgen.Queries
}

func NewDBStore(q *sqlcgen.Queries) *DBStore {
	return &DBStore{q: q}
}

func (s *DBStore) Lookup(ctx context.Context, slug string) (Link, error) {
	row, err := s.q.GetLinkBySlug(ctx, slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return Link{}, ErrNotFound
	}
	if err != nil {
		return Link{}, fmt.Errorf("lookup link: %w", err)
	}
	if row.DisabledAt != nil {
		return Link{}, ErrNotFound
	}
	return Link{ID: row.ID, Slug: row.Slug, Destination: row.Destination}, nil
}
