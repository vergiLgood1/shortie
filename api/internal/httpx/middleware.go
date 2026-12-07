package httpx

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net"
	"net/http"
	"net/url"

	"github.com/vergiLgood1/shortie/api/internal/auth"
	"github.com/vergiLgood1/shortie/api/internal/config"
)

type ctxKey int

const (
	ctxClientIP ctxKey = iota
	ctxClientKey
	ctxUser
	ctxRequestID
)

// ClientIP is the address the app trusts, taken from Cloudflare only when the
// request carried the shared origin secret.
func ClientIP(ctx context.Context) string {
	ip, _ := ctx.Value(ctxClientIP).(string)
	return ip
}

// ClientKey is a salted hash of the client IP, used as a rate limit key so raw
// addresses are never kept in memory longer than a request.
func ClientKey(ctx context.Context) string {
	key, _ := ctx.Value(ctxClientKey).(string)
	return key
}

func UserFrom(ctx context.Context) (auth.User, bool) {
	u, ok := ctx.Value(ctxUser).(auth.User)
	return u, ok
}

type middleware func(http.Handler) http.Handler

func RealIP(cfg config.Config) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if cfg.OriginSecret != "" {
				got := r.Header.Get("X-Origin-Secret")
				if subtle.ConstantTimeCompare([]byte(got), []byte(cfg.OriginSecret)) != 1 {
					http.Error(w, "forbidden", http.StatusForbidden)
					return
				}
			}

			ip := ""
			if cfg.OriginSecret != "" {
				// X-Client-IP is what the web app forwards. It cannot reuse
				// CF-Connecting-IP: Cloudflare treats that header arriving from a
				// non-Cloudflare client as a proxy loop and answers with error
				// 1000 "DNS points to prohibited IP" before the origin sees it.
				// CF-Connecting-IP stays as the fallback for a direct Cloudflare
				// hop.
				ip = r.Header.Get("X-Client-IP")
				if ip == "" {
					ip = r.Header.Get("CF-Connecting-IP")
				}
			}
			if ip == "" {
				host, _, err := net.SplitHostPort(r.RemoteAddr)
				if err != nil {
					host = r.RemoteAddr
				}
				ip = host
			}

			sum := sha256.Sum256([]byte(cfg.IPSalt + "|" + ip))
			key := hex.EncodeToString(sum[:16])

			ctx := context.WithValue(r.Context(), ctxClientIP, ip)
			ctx = context.WithValue(ctx, ctxClientKey, key)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireOrigin rejects state-changing requests that a browser marks as coming
// from another site. Non-browser clients send neither header and are allowed,
// because they are not subject to CSRF.
func RequireOrigin(cfg config.Config) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
				next.ServeHTTP(w, r)
				return
			}

			if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			if origin := r.Header.Get("Origin"); origin != "" && !sameOrigin(origin, cfg.BaseURL) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func sameOrigin(origin, baseURL string) bool {
	if baseURL == "" {
		return false
	}
	o, err := url.Parse(origin)
	if err != nil {
		return false
	}
	b, err := url.Parse(baseURL)
	if err != nil {
		return false
	}
	return o.Scheme == b.Scheme && o.Host == b.Host
}

// RequireUser loads the session cookie and puts the user in the request context.
func RequireUser(svc *auth.Service) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(auth.SessionCookieName)
			if err != nil {
				cookie, err = r.Cookie(auth.SecureSessionCookieName)
			}
			if err != nil {
				writeUnauthorized(w)
				return
			}
			user, err := svc.UserFromToken(r.Context(), cookie.Value)
			if err != nil {
				writeUnauthorized(w)
				return
			}
			ctx := context.WithValue(r.Context(), ctxUser, user)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"error":{"code":"unauthorized","message":"sign in required"}}`))
}
