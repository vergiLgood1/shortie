package main

import (
	"context"
	"errors"
	"flag"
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
	"github.com/vergiLgood1/shortie/api/internal/seed"
	"github.com/vergiLgood1/shortie/api/internal/server"
)

var version = "dev"

const redirectCacheTTL = time.Minute

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if len(os.Args) > 1 && os.Args[1] == "admin" {
		os.Exit(runAdmin(logger, os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "seed" {
		os.Exit(runSeed(logger, os.Args[2:]))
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
		if err := db.Migrate(ctx, cfg.MigrateURL()); err != nil {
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

// migrateURL prefers DATABASE_URL_DIRECT, the non-pooled endpoint Neon asks for
// when a client runs schema changes. Local and plain Postgres setups leave it
// unset and keep using DATABASE_URL.
func migrateURL(fallback string) string {
	if direct := os.Getenv("DATABASE_URL_DIRECT"); direct != "" {
		return direct
	}
	return fallback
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

// runSeed writes the demo fixture. It reads DATABASE_URL directly, migrates
// first because a seed can run before the API has ever booted, and refuses a
// non-loopback database unless SEED_ALLOW_REMOTE=1.
func runSeed(logger *slog.Logger, args []string) int {
	fs := flag.NewFlagSet("seed", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	email := fs.String("email", seed.DefaultEmail, "email address for the demo account")
	password := fs.String("password", "", "password for the demo account (or set SEED_PASSWORD)")
	reset := fs.Bool("reset", false, "delete the demo user before seeding")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		logger.Error("seed failed", "error", "DATABASE_URL is required")
		return 2
	}

	loopback, err := seed.CheckDatabaseURL(url, os.Getenv("SEED_ALLOW_REMOTE") == "1")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	pass := *password
	if pass == "" {
		pass = os.Getenv("SEED_PASSWORD")
	}
	if pass == "" {
		if !loopback {
			fmt.Fprintln(os.Stderr, "seed: SEED_PASSWORD is required for a non-loopback database")
			return 1
		}
		pass = seed.DefaultPassword
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	pool, err := db.Open(ctx, url)
	if err != nil {
		logger.Error("seed failed", "error", err)
		return 1
	}
	defer pool.Close()

	if err := db.Migrate(ctx, migrateURL(url)); err != nil {
		logger.Error("seed failed", "error", err)
		return 1
	}

	sum, err := seed.Run(ctx, seed.Deps{Pool: pool, Out: os.Stdout}, seed.Options{
		Email:    *email,
		Password: pass,
		Reset:    *reset,
	})
	if err != nil {
		logger.Error("seed failed", "error", err)
		return 1
	}
	logger.Info("seeded", "email", sum.Email, "links", sum.Links, "human_clicks", sum.HumanClicks)
	return 0
}
