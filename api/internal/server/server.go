// Package server assembles every route and middleware into one handler. It
// lives outside httpx because the feature packages import httpx for the user
// context, and httpx must not import them back.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/vergiLgood1/shortie/api/internal/abuse"
	"github.com/vergiLgood1/shortie/api/internal/analytics"
	"github.com/vergiLgood1/shortie/api/internal/auth"
	"github.com/vergiLgood1/shortie/api/internal/config"
	"github.com/vergiLgood1/shortie/api/internal/httpx"
	"github.com/vergiLgood1/shortie/api/internal/links"
	"github.com/vergiLgood1/shortie/api/internal/redirect"
)

// Deps is everything the router needs. main builds it once at boot.
type Deps struct {
	Version     string
	Config      config.Config
	Logger      *slog.Logger
	Auth        *auth.Service
	Links       *links.Service
	Stats       *analytics.StatsService
	Overview    *analytics.OverviewService
	LinkHealth  *analytics.LinkHealthService
	Recorder    *analytics.Recorder
	EmailFlows  *auth.EmailFlows
	Abuse       *abuse.Service
	Cache       *links.Cache
	RedirectURL links.Store
}

// NewRouter wires routes and middleware.
func NewRouter(d Deps) http.Handler {
	mux := http.NewServeMux()

	// EmailFlows is optional so a deployment without a mail provider still
	// runs. Without it signup works and the email routes are simply absent.
	authOpts := []auth.Option{auth.WithEmailFlows(d.EmailFlows)}
	if d.EmailFlows != nil {
		authOpts = append(authOpts, auth.WithSignupVerification(func(ctx context.Context, userID int64) {
			if err := d.EmailFlows.SendVerification(ctx, userID); err != nil {
				d.Logger.Error("verification email failed", "error", err, "user_id", userID)
			}
		}))
	}
	authHandler := auth.NewHandler(d.Auth, d.Config, authOpts...)

	linksHandler := httpx.RequireUser(d.Auth)(links.NewHandler(d.Links, d.Config.BaseURL))
	statsHandler := httpx.RequireUser(d.Auth)(analytics.NewHandler(d.Stats, d.Links))
	overviewHandler := httpx.RequireUser(d.Auth)(analytics.NewOverviewHandler(d.Overview, d.Links))
	abuseHandler := abuse.NewHandler(d.Abuse)

	signupLimit := httpx.NewLimiter(3, time.Minute)
	loginLimit := httpx.NewLimiter(10, time.Minute)
	resetLimit := httpx.NewLimiter(5, time.Hour)
	reportLimit := httpx.NewLimiter(5, time.Hour)
	resendLimit := httpx.NewLimiter(3, time.Hour)

	// Paths carry no version segment on purpose. There is one client, the
	// dashboard, and it ships from the same repo, so a version prefix would only
	// add a second name for every route.
	mux.Handle("/api/auth/signup", signupLimit.Handler(authHandler))
	mux.Handle("/api/auth/login", loginLimit.Handler(authHandler))
	mux.Handle("/api/auth/password/reset", resetLimit.Handler(authHandler))
	mux.Handle("/api/auth/password/reset/confirm", resetLimit.Handler(authHandler))
	mux.Handle("/api/auth/", authHandler)

	mux.Handle("GET /api/auth/me", httpx.RequireUser(d.Auth)(http.HandlerFunc(me)))

	passwordLimit := httpx.NewLimiter(5, time.Hour)
	logoutAllLimit := httpx.NewLimiter(10, time.Hour)
	deleteAccountLimit := httpx.NewLimiter(3, time.Hour)
	secureCookie := strings.HasPrefix(d.Config.BaseURL, "https://")
	mux.Handle("POST /api/auth/password", httpx.RequireUser(d.Auth)(passwordLimit.Handler(handleChangePassword(d.Auth))))
	mux.Handle("POST /api/auth/logout-all", httpx.RequireUser(d.Auth)(logoutAllLimit.Handler(handleLogoutAll(d.Auth, secureCookie))))
	mux.Handle("DELETE /api/auth/account", httpx.RequireUser(d.Auth)(deleteAccountLimit.Handler(handleDeleteAccount(d.Auth, secureCookie))))
	// RequireUser sits outside the limiter so an anonymous caller cannot burn a
	// signed-in user's quota.
	if d.EmailFlows != nil {
		mux.Handle("POST /api/auth/verify/resend", httpx.RequireUser(d.Auth)(resendLimit.Handler(http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				user, ok := httpx.UserFrom(r.Context())
				if !ok {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				if err := d.EmailFlows.SendVerification(r.Context(), user.ID); err != nil {
					if errors.Is(err, auth.ErrEmailThrottled) {
						w.Header().Set("Retry-After", "3600")
						w.Header().Set("Content-Type", "application/json")
						w.WriteHeader(http.StatusTooManyRequests)
						_, _ = w.Write([]byte(`{"error":{"code":"rate_limited","message":"too many emails for this address, try again later"}}`))
						return
					}
					d.Logger.Error("resend verification failed", "error", err, "user_id", user.ID)
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusInternalServerError)
					_, _ = w.Write([]byte(`{"error":{"code":"internal","message":"could not send the email"}}`))
					return
				}
				w.WriteHeader(http.StatusNoContent)
			}),
		)))
	}
	mux.Handle("GET /api/links/{id}/stats", statsHandler)
	mux.Handle("GET /api/overview", overviewHandler)
	mux.Handle("GET /api/link-health", httpx.RequireUser(d.Auth)(analytics.NewLinkHealthHandler(d.LinkHealth, time.Now)))
	mux.Handle("GET /api/blocked-domains", httpx.RequireUser(d.Auth)(abuse.NewDomainsHandler(d.Abuse)))
	mux.Handle("/api/links", linksHandler)
	mux.Handle("/api/links/", linksHandler)

	mux.Handle("POST /api/report", reportLimit.Handler(abuseHandler))
	mux.Handle("GET /report", abuseHandler)

	redirectHandler := redirect.New(d.RedirectURL, d.Cache, func(linkID int64, r *http.Request) {
		country := r.Header.Get("CF-IPCountry")
		if country == "XX" {
			country = ""
		}
		device, isBot := classify(r.UserAgent())
		d.Recorder.Record(analytics.Event{
			LinkID:       linkID,
			At:           time.Now().UTC(),
			ReferrerHost: referrerHost(r.Referer()),
			Country:      country,
			DeviceClass:  device,
			IsBot:        isBot,
		})
	})
	mux.Handle("GET /{slug}", redirectHandler)

	// RealIP sits outside AccessLog so the log line carries the hashed client
	// key; RequireOrigin sits inside it so blocked requests are still logged.
	app := httpx.RequestID(
		httpx.RealIP(d.Config)(
			httpx.AccessLog(d.Logger)(
				httpx.RequireOrigin(d.Config)(mux),
			),
		),
	)

	// Health sits outside the guarded chain: the platform health check reaches
	// the origin directly and cannot carry the Cloudflare secret.
	root := http.NewServeMux()
	root.Handle("GET /health", httpx.HealthHandler())
	root.Handle("/", app)
	return httpx.SecurityHeaders(d.Config.BaseURL)(root)
}

// me reports who the session belongs to. The dashboard reads email_verified
// from here to decide whether to show the reminder banner.
func me(w http.ResponseWriter, r *http.Request) {
	user, ok := httpx.UserFrom(r.Context())
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"code":"unauthorized","message":"sign in required"}}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"user": auth.UserPayload(user)})
}

func referrerHost(raw string) string {
	if raw == "" {
		return ""
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.ToLower(parsed.Hostname())
}

// classify buckets a user agent coarsely. Anything that announces itself as an
// automated client is kept out of the human totals.
func classify(ua string) (device string, isBot bool) {
	l := strings.ToLower(ua)
	if l == "" {
		return "unknown", false
	}
	for _, marker := range []string{"bot", "crawler", "spider", "curl/", "wget", "python-requests", "headlesschrome", "go-http-client"} {
		if strings.Contains(l, marker) {
			return "bot", true
		}
	}
	switch {
	case strings.Contains(l, "ipad"), strings.Contains(l, "tablet"):
		return "tablet", false
	case strings.Contains(l, "android"), strings.Contains(l, "iphone"), strings.Contains(l, "mobile"):
		return "mobile", false
	default:
		return "desktop", false
	}
}
