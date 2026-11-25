// Package janitor deletes rows that already expired. It runs inside the web
// process because the free tier has no scheduler and one instance is a hard
// design invariant.
package janitor

import (
	"context"
	"log/slog"
	"time"
)

// Querier is the slice of sqlc the sweep needs.
type Querier interface {
	DeleteExpiredSessions(ctx context.Context) (int64, error)
	DeleteExpiredEmailTokens(ctx context.Context) (int64, error)
}

// Result reports how many rows each table lost.
type Result struct {
	Sessions int64
	Tokens   int64
}

// Sweep deletes expired sessions and expired or already used email tokens.
// Deletion is safe to repeat; a failure in one table does not stop the other.
func Sweep(ctx context.Context, q Querier) (Result, error) {
	var res Result
	sessions, errSessions := q.DeleteExpiredSessions(ctx)
	tokens, errTokens := q.DeleteExpiredEmailTokens(ctx)
	res.Sessions, res.Tokens = sessions, tokens
	if errSessions != nil {
		return res, errSessions
	}
	return res, errTokens
}

// Run sweeps once at boot and then every interval until ctx ends.
func Run(ctx context.Context, q Querier, logger *slog.Logger, interval time.Duration) {
	sweep := func() {
		res, err := Sweep(ctx, q)
		if err != nil {
			logger.Error("janitor sweep failed", "error", err)
			return
		}
		if res.Sessions > 0 || res.Tokens > 0 {
			logger.Info("janitor swept rows", "sessions", res.Sessions, "tokens", res.Tokens)
		}
	}

	sweep()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sweep()
		}
	}
}
