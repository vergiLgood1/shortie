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

	"github.com/vergiLgood1/shortie/api/internal/abuse"
	"github.com/vergiLgood1/shortie/api/internal/admin"
	"github.com/vergiLgood1/shortie/api/internal/analytics"
	"github.com/vergiLgood1/shortie/api/internal/auth"
	"github.com/vergiLgood1/shortie/api/internal/config"
	"github.com/vergiLgood1/shortie/api/internal/db"
	"github.com/vergiLgood1/shortie/api/internal/janitor"
	"github.com/vergiLgood1/shortie/api/internal/links"
	"github.com/vergiLgood1/shortie/api/internal/mailer"
	"github.com/vergiLgood1/shortie/api/internal/server"
)

var version = "dev"

const redirectCacheTTL = time.Minute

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

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("database failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if cfg.MigrateOnStart {
		if err := db.Migrate(ctx, pool); err != nil {
			logger.Error("migration failed", "error", err)
			os.Exit(1)
		}
		logger.Info("migrations applied")
	}

	q := db.New(pool)

	cache := links.NewCache(4096, redirectCacheTTL)
	blocklist := abuse.NewBlocklist(q, 5*time.Minute)
	if err := blocklist.Refresh(ctx); err != nil {
		// An empty blocklist serves every host; log loudly and keep serving.
		logger.Error("blocklist load failed", "error", err)
	}

	recorder := analytics.NewRecorder(4096)
	go recorder.Run(ctx, pool, logger)
	go janitor.Run(ctx, q, logger, time.Hour)

	var sender mailer.Mailer = mailer.NewLog(logger)
	if cfg.ResendAPIKey != "" && cfg.FromEmail != "" {
		sender = mailer.NewResend(cfg.ResendAPIKey, cfg.FromEmail)
	}

	authSvc := auth.NewService(q, time.Now)
	handler := server.NewRouter(server.Deps{
		Version:     version,
		Config:      cfg,
		Logger:      logger,
		Auth:        authSvc,
		Links:       links.NewService(q, cache, blocklist),
		Stats:       analytics.NewStatsService(q),
		Overview:    analytics.NewOverviewService(q),
		LinkHealth:  analytics.NewLinkHealthService(q),
		Recorder:    recorder,
		EmailFlows:  auth.NewEmailFlows(q, sender, cfg.BaseURL, time.Now),
		Abuse:       abuse.NewService(q),
		Cache:       cache,
		RedirectURL: links.NewDBStore(q),
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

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
	select {
	case <-recorder.Done():
	case <-time.After(6 * time.Second):
		logger.Error("recorder did not finish flushing clicks")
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
