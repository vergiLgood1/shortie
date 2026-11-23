package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/diyoanggara/shortie/api/internal/admin"
	"github.com/diyoanggara/shortie/api/internal/config"
	"github.com/diyoanggara/shortie/api/internal/db"
	"github.com/diyoanggara/shortie/api/internal/httpx"
	"github.com/diyoanggara/shortie/api/internal/links"
)

var version = "dev"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if len(os.Args) > 1 && os.Args[1] == "admin" {
		os.Exit(runAdmin(logger, os.Args[2:]))
	}

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config failed", "error", err)
		os.Exit(1)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpx.NewRouter(httpx.Deps{Version: version}),
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("listening", "addr", srv.Addr, "version", version)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown failed", "error", err)
	}
}

// runAdmin is the operator path. It reads DATABASE_URL directly instead of the
// full config so a takedown does not need IP_SALT or mail credentials.
func runAdmin(logger *slog.Logger, args []string) int {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		logger.Error("admin failed", "error", "DATABASE_URL is required")
		return 2
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := db.Open(ctx, url)
	if err != nil {
		logger.Error("admin failed", "error", err)
		return 1
	}
	defer pool.Close()

	q := db.New(pool)
	deps := admin.Deps{
		Queries: q,
		Links:   links.NewService(q, links.NewCache(1, time.Minute), nil),
		Out:     os.Stdout,
	}
	if err := admin.Run(ctx, args, deps); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
