# Account, Settings, and Get Help Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the `/dashboard/settings` placeholder with three real pages — Account (identity actions), Settings (appearance and default range), Get Help (static answers and a real contact) — backed by three new authenticated endpoints.

**Architecture:** Three JSON endpoints live in `internal/server` (the pattern `/api/auth/me` already uses) and call new `auth.Service` methods; no migration, because cascade deletes already exist. The web pages are server components that call the BFF, with client islands only for forms, toggles, and dialogs. The saved default range travels in a cookie so server components can read it during render.

**Tech Stack:** Go 1.2x, pgx/v5, sqlc 1.28.0, Next.js App Router, React 19, Base UI, Tailwind v4, recharts (untouched here).

**Spec:** `docs/superpowers/specs/2026-12-01-account-settings-help-design.md`

## Global Constraints

- Password policy is 12–256 characters, identical to signup (`auth.validPassword`).
- UI copy is English. Conversation language does not affect code or copy.
- `DESIGN.md`: one accent (`--primary`), controls 12px radius, cards 16px radius + 1px ring, no shadows, `tabular-nums` on every number, danger colour only for destruction, confirmation before a destructive action.
- No new npm or Go dependencies.
- No migration. Reuse `UpdatePasswordHash` and `DeleteSessionsForUser`; they already exist in `email_tokens.sql`.
- Regenerate sqlc with `go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.28.0 generate` from `api/`. Do not hand-edit `internal/db/sqlcgen`.
- Go tests: `TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test -race ./...` from `api/`.
- Web checks: `bun run typecheck && bun run lint && bun run build` from `web/`.
- Every browser-reachable API path must be added to `web/lib/upstream.ts` `literalPaths`; otherwise the BFF answers 404.
- Do not touch `app/[slug]/route.ts` or add a dynamic segment under `app/(app)/dashboard`.

## Review Focus

- **Delete account with the wrong password** must leave the user, links, and sessions untouched, and answer 401 without revealing whether the account exists.
- **Change password while a reset link is outstanding**: the link must stop working, and a verification token must still work.
- **Change password must keep this session.** If the presenting session dies, the user is thrown to `/login` after a successful change.
- **`?range=garbage` on any range page** falls back to the saved cookie, then to `7d`; it must never pass an invalid value to the API.
- **An unverified user on `/dashboard/account`** must see one resend control, not two (banner plus card).

---

### Task 1: Add the three queries and regenerate sqlc

**Files:**
- Modify: `api/internal/db/queries/users.sql`
- Modify: `api/internal/db/queries/sessions.sql`
- Modify: `api/internal/db/queries/email_tokens.sql`
- Generated: `api/internal/db/sqlcgen/*` (do not edit by hand)

**Interfaces:**
- Produces: `q.DeleteUser(ctx, id int64) error`, `q.DeleteOtherSessionsForUser(ctx, sqlcgen.DeleteOtherSessionsForUserParams) error`, `q.DeleteUnusedEmailTokensForUser(ctx, sqlcgen.DeleteUnusedEmailTokensForUserParams) error`.

- [ ] **Step 1: Append the queries**

To `users.sql`:

```sql
-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;
```

To `sessions.sql`:

```sql
-- name: DeleteOtherSessionsForUser :exec
DELETE FROM sessions
WHERE user_id = sqlc.arg(user_id) AND token_hash <> sqlc.arg(keep_hash);
```

To `email_tokens.sql`:

```sql
-- name: DeleteUnusedEmailTokensForUser :exec
DELETE FROM email_tokens
WHERE user_id = sqlc.arg(user_id)
  AND kind = sqlc.arg(kind)
  AND used_at IS NULL;
```

- [ ] **Step 2: Regenerate**

Run from `api/`: `go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.28.0 generate`
Expected: no output, and `internal/db/sqlcgen/querier.go` now lists the three methods.

- [ ] **Step 3: Compile**

Run from `api/`: `go build ./...`
Expected: no output.

- [ ] **Step 4: Commit**

```bash
git add api/internal/db/queries api/internal/db/sqlcgen
git commit -m "feat(api): add account-deletion and session-pruning queries"
```

---

### Task 2: ChangePassword in the auth service

**Files:**
- Modify: `api/internal/auth/service.go`
- Test: `api/internal/auth/service_test.go`

**Interfaces:**
- Consumes: `s.q.GetUserByID`, `s.q.UpdatePasswordHash`, `s.q.DeleteOtherSessionsForUser`, `s.q.DeleteUnusedEmailTokensForUser`, `s.q.CreateEmailToken` (for the token test), `HashPassword`, `VerifyPassword`.
- Produces: `var ErrInvalidPassword = errors.New("auth: invalid password")` and `func (s *Service) ChangePassword(ctx context.Context, userID int64, currentToken, current, next string) error`, returning `ErrInvalidPassword` for a wrong current password and `ErrInvalidInput` for a policy violation or an unchanged password.

- [ ] **Step 1: Write the failing tests**

Append to `api/internal/auth/service_test.go` (package `auth_test`). Use `dbtest.Setup(t)` and `auth.NewService(q, time.Now)` exactly as the existing tests do. Add `"github.com/vergiLgood1/shortie/api/internal/db/sqlcgen"` to the imports; the file already imports `errors`, `testing`, `time`, and `auth`.

```go
func TestChangePasswordRejectsWrongCurrent(t *testing.T) {
	ctx := context.Background()
	_, q := dbtest.Setup(t)
	svc := auth.NewService(q, time.Now)
	user, token, err := svc.Signup(ctx, "wrong-current@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}

	if err := svc.ChangePassword(ctx, user.ID, token, "not-the-password", "rahasia123456"); !errors.Is(err, auth.ErrInvalidPassword) {
		t.Fatalf("ChangePassword() error = %v, want ErrInvalidPassword", err)
	}
}

func TestChangePasswordRejectsShortOrRepeatedPassword(t *testing.T) {
	ctx := context.Background()
	_, q := dbtest.Setup(t)
	svc := auth.NewService(q, time.Now)
	user, token, err := svc.Signup(ctx, "policy@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}

	if err := svc.ChangePassword(ctx, user.ID, token, "rahasia12345", "short"); !errors.Is(err, auth.ErrInvalidInput) {
		t.Fatalf("short password error = %v, want ErrInvalidInput", err)
	}
	if err := svc.ChangePassword(ctx, user.ID, token, "rahasia12345", "rahasia12345"); !errors.Is(err, auth.ErrInvalidInput) {
		t.Fatalf("repeated password error = %v, want ErrInvalidInput", err)
	}
}

func TestChangePasswordKeepsThisSessionAndDropsOthers(t *testing.T) {
	ctx := context.Background()
	_, q := dbtest.Setup(t)
	svc := auth.NewService(q, time.Now)
	user, current, err := svc.Signup(ctx, "keep@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	_, other, err := svc.Login(ctx, "keep@shortie.test", "rahasia12345", nil)
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}

	if err := svc.ChangePassword(ctx, user.ID, current, "rahasia12345", "rahasia123456"); err != nil {
		t.Fatalf("ChangePassword() error = %v", err)
	}
	if _, err := svc.UserFromToken(ctx, current); err != nil {
		t.Fatalf("current session after change = %v, want valid", err)
	}
	if _, err := svc.UserFromToken(ctx, other); err == nil {
		t.Fatal("other session survived the password change")
	}
	if _, err := svc.Login(ctx, "keep@shortie.test", "rahasia123456", nil); err != nil {
		t.Fatalf("Login() with the new password = %v", err)
	}
	if _, err := svc.Login(ctx, "keep@shortie.test", "rahasia12345", nil); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("Login() with the old password = %v, want ErrInvalidCredentials", err)
	}
}

func TestChangePasswordDropsUnusedResetTokens(t *testing.T) {
	ctx := context.Background()
	pool, q := dbtest.Setup(t)
	svc := auth.NewService(q, time.Now)
	user, token, err := svc.Signup(ctx, "reset-token@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}

	if _, err := q.CreateEmailToken(ctx, sqlcgen.CreateEmailTokenParams{
		UserID:    user.ID,
		Kind:      "reset",
		TokenHash: make([]byte, 32),
		ExpiresAt: time.Now().Add(time.Hour),
	}); err != nil {
		t.Fatalf("CreateEmailToken() error = %v", err)
	}

	if err := svc.ChangePassword(ctx, user.ID, token, "rahasia12345", "rahasia123456"); err != nil {
		t.Fatalf("ChangePassword() error = %v", err)
	}

	var remaining int
	if err := pool.QueryRow(ctx,
		"SELECT count(*) FROM email_tokens WHERE user_id = $1 AND kind = 'reset' AND used_at IS NULL",
		user.ID,
	).Scan(&remaining); err != nil {
		t.Fatalf("count reset tokens: %v", err)
	}
	if remaining != 0 {
		t.Fatalf("unused reset tokens after change = %d, want 0", remaining)
	}
}
```

- [ ] **Step 2: Run the tests to see them fail**

Run: `TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/auth -run 'TestChangePassword' -v`
Expected: build failure — `svc.ChangePassword undefined` and `auth.ErrInvalidPassword undefined`.

- [ ] **Step 3: Implement**

In `api/internal/auth/service.go`, add the sentinel to the existing `var (...)` block:

```go
ErrInvalidPassword = errors.New("auth: invalid password")
```

Add below `Logout`:

```go
// ChangePassword verifies the current password, writes a new hash, keeps the
// session that asked for the change, and ends every other one. It also drops
// unused reset tokens: a link minted before the change must not set a new
// password afterwards.
func (s *Service) ChangePassword(ctx context.Context, userID int64, currentToken, current, next string) error
```

Body rules: load the user with `s.q.GetUserByID`; `pgx.ErrNoRows` → `ErrInvalidPassword`; `VerifyPassword(row.PasswordHash, current)` false → `ErrInvalidPassword`; `!validPassword(next)` → `ErrInvalidInput`; `next == current` → `ErrInvalidInput`; `HashPassword(next)`; `s.q.UpdatePasswordHash`; `s.sessions.DeleteOthers(ctx, userID, currentToken)`; `s.q.DeleteUnusedEmailTokensForUser` with kind `tokenKindReset`.

Add to `api/internal/auth/session.go`:

```go
// DeleteOthers ends every session for the user except the one holding token.
func (s *SessionStore) DeleteOthers(ctx context.Context, userID int64, token string) error
```

It hashes `token` with SHA-256 and calls `s.q.DeleteOtherSessionsForUser` with `{UserID: userID, KeepHash: sum[:]}`.

- [ ] **Step 4: Run the tests to see them pass**

Run: `TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/auth -run 'TestChangePassword' -v`
Expected: PASS, four tests.

- [ ] **Step 5: Commit**

```bash
git add api/internal/auth/service.go api/internal/auth/session.go api/internal/auth/service_test.go
git commit -m "feat(auth): let a signed-in user change the password"
```

---

### Task 3: LogoutAll and DeleteAccount in the auth service

**Files:**
- Modify: `api/internal/auth/service.go`
- Test: `api/internal/auth/service_test.go`

**Interfaces:**
- Consumes: Task 1's `q.DeleteSessionsForUser` (existing) and `q.DeleteUser`; Task 2's `ErrInvalidPassword`.
- Produces: `func (s *Service) LogoutAll(ctx context.Context, userID int64) error` and `func (s *Service) DeleteAccount(ctx context.Context, userID int64, password string) error`.

- [ ] **Step 1: Write the failing tests**

```go
func TestLogoutAllEndsEverySessionOfThatUserOnly(t *testing.T) {
	ctx := context.Background()
	_, q := dbtest.Setup(t)
	svc := auth.NewService(q, time.Now)
	user, first, err := svc.Signup(ctx, "all-one@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	_, second, err := svc.Login(ctx, "all-one@shortie.test", "rahasia12345", nil)
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	_, bystander, err := svc.Signup(ctx, "all-two@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}

	if err := svc.LogoutAll(ctx, user.ID); err != nil {
		t.Fatalf("LogoutAll() error = %v", err)
	}
	for name, token := range map[string]string{"first": first, "second": second} {
		if _, err := svc.UserFromToken(ctx, token); err == nil {
			t.Fatalf("%s session survived LogoutAll", name)
		}
	}
	if _, err := svc.UserFromToken(ctx, bystander); err != nil {
		t.Fatalf("other user's session = %v, want valid", err)
	}
}

func TestDeleteAccountRequiresPasswordAndCascades(t *testing.T) {
	ctx := context.Background()
	pool, q := dbtest.Setup(t)
	svc := auth.NewService(q, time.Now)
	user, token, err := svc.Signup(ctx, "delete@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	if _, err := q.InsertLink(ctx, sqlcgen.InsertLinkParams{
		UserID:      user.ID,
		Slug:        "delete-me",
		Destination: "https://example.com",
	}); err != nil {
		t.Fatalf("InsertLink() error = %v", err)
	}

	if err := svc.DeleteAccount(ctx, user.ID, "wrong-password"); !errors.Is(err, auth.ErrInvalidPassword) {
		t.Fatalf("wrong password error = %v, want ErrInvalidPassword", err)
	}
	if _, err := svc.UserFromToken(ctx, token); err != nil {
		t.Fatalf("session after a rejected delete = %v, want valid", err)
	}

	if err := svc.DeleteAccount(ctx, user.ID, "rahasia12345"); err != nil {
		t.Fatalf("DeleteAccount() error = %v", err)
	}
	var users, links, sessions int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM users WHERE id = $1", user.ID).Scan(&users); err != nil {
		t.Fatalf("count users: %v", err)
	}
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM links WHERE user_id = $1", user.ID).Scan(&links); err != nil {
		t.Fatalf("count links: %v", err)
	}
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM sessions WHERE user_id = $1", user.ID).Scan(&sessions); err != nil {
		t.Fatalf("count sessions: %v", err)
	}
	if users != 0 || links != 0 || sessions != 0 {
		t.Fatalf("after delete: users=%d links=%d sessions=%d, want 0/0/0", users, links, sessions)
	}
}
```

- [ ] **Step 2: Run to see them fail**

Run: `TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/auth -run 'TestLogoutAll|TestDeleteAccount' -v`
Expected: build failure — `svc.LogoutAll undefined`, `svc.DeleteAccount undefined`.

- [ ] **Step 3: Implement**

```go
// LogoutAll ends every session the user has, on every device.
func (s *Service) LogoutAll(ctx context.Context, userID int64) error

// DeleteAccount removes the user. Links, sessions, and click rows follow
// through ON DELETE CASCADE.
func (s *Service) DeleteAccount(ctx context.Context, userID int64, password string) error
```

`LogoutAll` calls `s.q.DeleteSessionsForUser`. `DeleteAccount` loads the user (`pgx.ErrNoRows` → `ErrInvalidPassword`), verifies the password, returns `ErrInvalidPassword` on mismatch, then `s.q.DeleteUser`.

- [ ] **Step 4: Run to see them pass**

Run: `TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/auth -v`
Expected: PASS, every `TestChangePassword*`, `TestLogoutAll*`, `TestDeleteAccount*`, plus the pre-existing tests.

- [ ] **Step 5: Commit**

```bash
git add api/internal/auth/service.go api/internal/auth/service_test.go
git commit -m "feat(auth): add sign-out-everywhere and account deletion"
```

---

### Task 4: The three HTTP endpoints

**Files:**
- Create: `api/internal/server/account.go`
- Modify: `api/internal/server/server.go:63-106`
- Modify: `api/internal/auth/handler.go:114-138` (extract the cookie clearer)
- Test: `api/internal/server/account_test.go`

**Interfaces:**
- Consumes: Task 2's `ChangePassword`, Task 3's `LogoutAll` / `DeleteAccount`, `ErrInvalidPassword`, `httpx.RequireUser`, `httpx.UserFrom`.
- Produces: `POST /api/auth/password`, `POST /api/auth/logout-all`, `DELETE /api/auth/account`; and `func ClearSessionCookies(w http.ResponseWriter, secure bool)` exported from `auth`.

- [ ] **Step 1: Write the failing tests**

Create `api/internal/server/account_test.go`, package `server_test`. Reuse `newRouter`, `do`, and `signupCookie` from `server_test.go`. Add a local helper that logs in and returns a second cookie:

```go
func loginCookie(t *testing.T, h http.Handler, email, password string) *http.Cookie {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := do(t, h, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login %s = %d: %s", email, rec.Code, rec.Body)
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			return c
		}
	}
	t.Fatalf("login %s set no session cookie", email)
	return nil
}
```

Tests, each one named for the behaviour:

```go
func TestAccountRoutesRequireSession(t *testing.T)          // all three paths → 401 with no cookie
func TestChangePasswordEndpoint(t *testing.T)               // 204; wrong current → 401 invalid_password; short → 400 invalid_input; empty body 204 not required
func TestLogoutAllEndpointClearsCookieAndEndsSession(t *testing.T) // 204, two Set-Cookie headers with Max-Age<0, /api/auth/me with the old cookie → 401
func TestDeleteAccountEndpoint(t *testing.T)                // wrong password → 401 and /me still 200; correct → 204, then /me → 401
```

Request shapes:

```go
req := httptest.NewRequest(http.MethodPost, "/api/auth/password", strings.NewReader(`{"current_password":"rahasia12345","new_password":"rahasia123456"}`))
req.Header.Set("Content-Type", "application/json")
req.AddCookie(signupCookie(t, h, "pw-endpoint@shortie.test"))
```

For the response-code assertions, read `rec.Code` and, where the body matters, decode `map[string]any` and compare `body["error"].(map[string]any)["code"]`.

- [ ] **Step 2: Run to see them fail**

Run: `TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/server -run 'TestAccount|TestChangePasswordEndpoint|TestLogoutAllEndpoint|TestDeleteAccountEndpoint' -v`
Expected: 404 or 405, because the routes do not exist.

- [ ] **Step 3: Implement**

`api/internal/auth/handler.go`: move the two-cookie clearing loop out of `logout` into

```go
// ClearSessionCookies removes both cookie names, so a cookie written in the
// other mode cannot survive.
func ClearSessionCookies(w http.ResponseWriter, secure bool)
```

and have `logout` call it.

`api/internal/server/account.go`:

```go
func sessionToken(r *http.Request) string // returns the raw cookie value or ""
func handleChangePassword(svc *auth.Service) http.HandlerFunc
func handleLogoutAll(svc *auth.Service) http.HandlerFunc
func handleDeleteAccount(svc *auth.Service, secure bool) http.HandlerFunc
```

Bodies: get the user with `httpx.UserFrom(r.Context())` (401 if absent); decode a struct with `json.NewDecoder` capped by `http.MaxBytesReader(w, r.Body, 1<<20)`; map errors to

| Service error | Status | Code | Message |
|---|---|---|---|
| `ErrInvalidInput` | 400 | `invalid_input` | `password must be 12-256 characters, and different from the current one` |
| `ErrInvalidPassword` | 401 | `invalid_password` | `that password is not correct` |
| anything else | 500 | `internal` | `could not update the account` |

Success writes `w.WriteHeader(http.StatusNoContent)`. `deleteAccount` and `logoutAll` call `auth.ClearSessionCookies(w, secure)` before the 204.

`api/internal/server/server.go`, next to the existing limiters:

```go
passwordLimit := httpx.NewLimiter(5, time.Hour)
logoutAllLimit := httpx.NewLimiter(10, time.Hour)
deleteAccountLimit := httpx.NewLimiter(3, time.Hour)
secure := strings.HasPrefix(d.Config.BaseURL, "https://")
```

Mount before the generic `/api/auth/` line:

```go
mux.Handle("POST /api/auth/password", httpx.RequireUser(d.Auth)(passwordLimit.Handler(handleChangePassword(d.Auth))))
mux.Handle("POST /api/auth/logout-all", httpx.RequireUser(d.Auth)(logoutAllLimit.Handler(handleLogoutAll(d.Auth))))
mux.Handle("DELETE /api/auth/account", httpx.RequireUser(d.Auth)(deleteAccountLimit.Handler(handleDeleteAccount(d.Auth, secure))))
```

- [ ] **Step 4: Run to see them pass**

Run: `TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test -race ./internal/server ./internal/auth`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add api/internal/server api/internal/auth/handler.go
git commit -m "feat(api): serve password change, sign-out-all, and account deletion"
```

---

### Task 5: One range resolver for the three range pages

**Files:**
- Modify: `web/lib/ranges.ts`
- Create: `web/lib/ranges.server.ts`
- Modify: `web/app/(app)/dashboard/page.tsx:11-22`
- Modify: `web/app/(app)/dashboard/link-health/page.tsx:9-22`
- Modify: `web/app/(app)/dashboard/analytics/page.tsx:34-136`
- Modify: `web/components/chart-area-interactive.tsx:74-84`

**Interfaces:**
- Consumes: the `shortie_range` cookie later written by Task 6.
- Produces: from `web/lib/ranges.ts` — `export const RANGE_COOKIE = "shortie_range"`, `export const DEFAULT_RANGE = "7d"`, `export type Range = "7d" | "30d" | "90d"`, `export function parseRange(raw: string | undefined): Range`, `export function isRange(value: string | undefined): value is Range`, and the existing `rangeLabel`. From `web/lib/ranges.server.ts` — `export async function resolveRange(raw: string | undefined): Promise<Range>`.

- [ ] **Step 1: Extend `lib/ranges.ts`**

Keep `rangeLabel` exactly as it is. Add:

```ts
export const RANGE_COOKIE = "shortie_range"
export const DEFAULT_RANGE = "7d"
export type Range = "7d" | "30d" | "90d"

export function isRange(value: string | undefined): value is Range {
  return value === "7d" || value === "30d" || value === "90d"
}

// An unknown or missing value falls back to the default, so a hand-edited URL
// or a stale cookie cannot send an invalid range to the API.
export function parseRange(raw: string | undefined): Range {
  return isRange(raw) ? raw : DEFAULT_RANGE
}
```

- [ ] **Step 2: Add the server resolver**

Create `web/lib/ranges.server.ts`:

```ts
import "server-only"

import { cookies } from "next/headers"

import { RANGE_COOKIE, parseRange, type Range } from "./ranges"

// The URL wins for one visit; otherwise the saved default. The cookie is read
// here rather than in the browser because these pages render on the server.
export async function resolveRange(raw: string | undefined): Promise<Range> {
  if (raw) return parseRange(raw)
  const stored = (await cookies()).get(RANGE_COOKIE)?.value
  return parseRange(stored)
}
```

- [ ] **Step 3: Replace the three private `parseRange` copies**

In each of the three pages, delete the local `function parseRange`, import `resolveRange` from `@/lib/ranges.server`, and replace `const range = parseRange(raw)` with `const range = await resolveRange(raw)`. Delete the now-unused `OverviewRange` import if the file no longer uses it.

`lib/api-server.ts` keeps exporting `OverviewRange`; add one line where it is defined so the two names cannot drift:

```ts
import type { Range } from "./ranges"
export type OverviewRange = Range
```

- [ ] **Step 4: Remove the mobile force-reset**

In `components/chart-area-interactive.tsx`, delete the effect that pushes `/dashboard?range=7d` when `isMobile` first turns true (around lines 74–84), and the `wasMobile` ref if nothing else uses it. Leave the normal range-change handler untouched.

- [ ] **Step 5: Check**

Run from `web/`: `bun run typecheck && bun run lint`
Expected: no output from tsc, no eslint errors.

- [ ] **Step 6: Verify in the browser**

Set the cookie by hand and confirm the pages obey it:

Run: open `http://localhost:3000/dashboard`, then in DevTools console `document.cookie = "shortie_range=30d; path=/"` and reload.
Expected: the Dashboard range control reads "Last 30 days", and the chart renders 30 buckets. `?range=7d` in the URL overrides it. `?range=garbage` falls back to the cookie.

- [ ] **Step 7: Commit**

```bash
git add web/lib/ranges.ts web/lib/ranges.server.ts web/lib/api-server.ts web/app/\(app\)/dashboard web/components/chart-area-interactive.tsx
git commit -m "refactor(web): read the saved default range on every range page"
```

---

### Task 6: The Settings page

**Files:**
- Modify: `web/app/(app)/dashboard/settings/page.tsx`
- Create: `web/app/(app)/dashboard/settings/settings-form.tsx`

**Interfaces:**
- Consumes: `RANGE_COOKIE`, `parseRange`, `rangeLabel`, `Range` from `@/lib/ranges`; `useTheme` from `next-themes`; `ToggleGroup` / `ToggleGroupItem` / `Select` from `@/components/ui`.
- Produces: `export function SettingsForm()` — the whole preference surface; the page just wraps it.

- [ ] **Step 1: Write the client form**

`settings-form.tsx` starts with `"use client"`. Three cards.

Card 1, "Appearance": a `ToggleGroup` with values `light`, `dark`, `system`. Read `useTheme()`; track `mounted` in an effect so the selected value renders only after mount (`resolvedTheme` is unknown during SSR). Change calls `setTheme(next)`.

Card 2, "Default range": a `ToggleGroup` bound to state seeded from `parseRange(document.cookie)` inside the mount effect. On change:

```ts
document.cookie = `${RANGE_COOKIE}=${next}; path=/; max-age=31536000; samesite=lax`
```

and show `toast.success("Default range saved")`. The caption reads: "Used by the dashboard, analytics, and link health when the URL has no range."

Card 3, "Keyboard": a two-row definition list — `D` toggles light and dark, `⌘K` / `Ctrl+K` opens the search palette. Static text, no control.

Copy is English. Use `tabular-nums` only where a number appears; none here.

- [ ] **Step 2: Replace the placeholder page**

`page.tsx` becomes a server component: `requireSession()`, `export const metadata = { title: "Settings" }`, then

```tsx
<div className="flex max-w-2xl flex-col gap-4 px-4 lg:px-6">
  <SettingsForm />
</div>
```

- [ ] **Step 3: Check**

Run from `web/`: `bun run typecheck && bun run lint && bun run build`
Expected: build lists `/dashboard/settings` as a static page (`○` or `ƒ` per existing pattern) with no errors.

- [ ] **Step 4: Verify in the browser**

Expected: choosing Dark flips the theme and it survives a reload; choosing "Last 3 months" then opening `/dashboard` (no `range` in the URL) shows the 90-day window; the theme hotkey still works.

- [ ] **Step 5: Commit**

```bash
git add "web/app/(app)/dashboard/settings"
git commit -m "feat(web): add the settings page for theme and default range"
```

---

### Task 7: The Get Help page

**Files:**
- Create: `web/app/(app)/dashboard/get-help/page.tsx`
- Modify: `web/components/app-sidebar.tsx:46-64`

**Interfaces:**
- Consumes: `requireSession`; `rangeLabel` is not used here.
- Produces: route `/dashboard/get-help`, linked from the sidebar.

- [ ] **Step 1: Write the page**

Server component, `export const metadata = { title: "Get Help" }`, `await requireSession()`. Sections in this order:

1. Three "Start here" cards in a `grid gap-4 md:grid-cols-3`, each a `Card` with `CardTitle`, one sentence, and a `Button variant="outline"` linking to `/dashboard`, `/dashboard/analytics`, `/dashboard/link-health`.
2. "Questions": seven `<details>` rows separated by `border-b border-border/60`, each `<summary className="cursor-pointer py-3 text-sm font-medium">` and a `text-muted-foreground text-sm` answer. The seven, verbatim in meaning:
   - Why can't I create a link? → the email must be verified first; the banner at the top of every dashboard page resends the confirmation.
   - What counts as a human click? → a redirect is recorded per link; user agents classified as bots are counted separately and left out of the totals.
   - Why do the chart days not match a calendar range? → the window starts at UTC midnight, so every bucket is a whole day and the series sums to the total.
   - Why is a domain blocked? → the Safety page lists blocked domains and reasons; subdomains are blocked too; links already created keep working.
   - Can I change a link's slug? → no; only the destination, title, and enabled state can change.
   - Why did my link stop working? → it was disabled, deleted, or never created. Disabled links return 404 to visitors.
   - How much history can I see? → one report per link, 7 days, 30 days, or 3 months, with bots counted beside human clicks.
3. "Limits": a `dl` grid, two columns: destination must be `http`/`https` and at most 2048 characters; slug 3–32 characters of `a-z`, `0-9`, dash, underscore; title at most 200; password at least 12; 50 links per page; rate limits of 3 sign-ups, 10 sign-ins, 5 password resets, and 5 abuse reports per window.
4. "Still stuck": two rows. First is an anchor `href="mailto:support@itsdiyo.my.id"` labelled with the address, captioned "Report a problem, ask about an account, or suggest a change." Second is a `Link` to `/report`, captioned "Report a link that abuses Shortie. No account needed."

- [ ] **Step 2: Fix the dead sidebar link**

In `components/app-sidebar.tsx`, change

```ts
{ title: "Get Help", url: "#", icon: <CircleHelpIcon /> },
```

to `url: "/dashboard/get-help"`.

- [ ] **Step 3: Check**

Run from `web/`: `bun run typecheck && bun run lint && bun run build`

- [ ] **Step 4: Verify in the browser**

Expected: the sidebar item navigates; every card and row link resolves (no 404); `mailto:` points at `support@itsdiyo.my.id`; Tab reaches each `<summary>`, Enter opens it; 390px shows one column.

- [ ] **Step 5: Commit**

```bash
git add "web/app/(app)/dashboard/get-help" web/components/app-sidebar.tsx
git commit -m "feat(web): add the get help page and fix the dead sidebar link"
```

---

### Task 8: The Account page

**Files:**
- Create: `web/app/(app)/dashboard/account/page.tsx`
- Create: `web/app/(app)/dashboard/account/account-forms.tsx`
- Create: `web/components/resend-verification.tsx`
- Modify: `web/components/unverified-banner.tsx`
- Modify: `web/components/nav-user.tsx:96-100`
- Modify: `web/lib/api-client.ts`
- Modify: `web/lib/upstream.ts:12-28`

**Interfaces:**
- Consumes: Task 4's endpoints; `readError`; `requireSession`; `toast`.
- Produces: `changePassword({ currentPassword, newPassword }): Promise<void>`, `logoutAll(): Promise<void>`, `deleteAccount(password: string): Promise<void>` in `lib/api-client.ts`; `ResendVerificationButton`; `ChangePasswordForm`, `SignOutAllButton`, `DeleteAccountDialog`.

- [ ] **Step 1: Add the client calls and the allowlist entries**

In `lib/api-client.ts`:

```ts
export async function changePassword(input: { currentPassword: string; newPassword: string }): Promise<void> {
  const res = await fetch("/api/auth/password", {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({ current_password: input.currentPassword, new_password: input.newPassword }),
  })
  await throwIfNotOk(res)
}

export async function logoutAll(): Promise<void> {
  const res = await fetch("/api/auth/logout-all", { method: "POST" })
  await throwIfNotOk(res)
}

export async function deleteAccount(password: string): Promise<void> {
  const res = await fetch("/api/auth/account", {
    method: "DELETE",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({ password }),
  })
  await throwIfNotOk(res)
}
```

In `lib/upstream.ts`, add to `literalPaths`: `"/api/auth/password"`, `"/api/auth/logout-all"`, `"/api/auth/account"`.

- [ ] **Step 2: Extract the resend control**

Create `components/resend-verification.tsx` with `"use client"`, moving the fetch/state/button code out of `unverified-banner.tsx` unchanged. Export `ResendVerificationButton`. Rewrite `unverified-banner.tsx` to keep its layout and copy and render that component. Add a `usePathname()` guard:

```ts
const pathname = usePathname()
if (pathname === "/dashboard/account") return null
```

- [ ] **Step 3: Write the forms**

`account-forms.tsx` (`"use client"`) exports three components plus imports `ResendVerificationButton` where the page needs it.

`ChangePasswordForm`: three `Input type="password"` fields (current, new, confirm) with `Label htmlFor`, client-side checks (new ≥ 12, new !== current, confirm === new) that set field errors with `role="alert"`, then `changePassword`. Success → `toast.success("Password changed. Other devices are signed out.")` and reset the form; `ApiClientError` with code `invalid_password` → error under the current field; others → form-level error.

`SignOutAllButton`: `Button variant="outline"`; on click `logoutAll()`, then `router.replace("/login")` and `router.refresh()`; errors via `toast.error`.

`DeleteAccountDialog`: a `Dialog` whose trigger is `Button variant="destructive"`. Inside: a warning line, `Input` for the account email (must match exactly before the delete button enables), `Input type="password"`, and a footer with `Cancel` plus a destructive `Delete account`. On success `router.replace("/login?account=deleted")` and `router.refresh()`.

- [ ] **Step 4: Write the page**

Server component, `metadata = { title: "Account" }`, `requireSession()`. Render:

```tsx
<div className="flex max-w-2xl flex-col gap-4 px-4 lg:px-6">
  <Card>…email, <Badge>{user.email_verified ? "Verified" : "Email not verified"}</Badge>, and ResendVerificationButton when unverified…</Card>
  <ChangePasswordForm />
  <SignOutAllButton />
  <Card>…danger copy…<DeleteAccountDialog email={user.email} /></Card>
</div>
```

Danger card copy: "Deleting the account removes every link and every click with it. This cannot be undone." The card stays neutral; only the button uses the destructive variant.

- [ ] **Step 5: Point the user menu at it**

In `components/nav-user.tsx`, change the Account menu item's `href` to `/dashboard/account`.

- [ ] **Step 6: Add the deleted-account line to the login page**

In `web/app/(auth)/login/page.tsx`, widen `searchParams` to `{ next?: string; account?: string }` and render, when `account === "deleted"`, a `text-muted-foreground text-sm` line above the form: "Your account was deleted."

- [ ] **Step 7: Check**

Run from `web/`: `bun run typecheck && bun run lint && bun run build`

- [ ] **Step 8: Verify in the browser**

With the API on `:8080` and the dev server on `:3000`, signed in as `demo@shortie.test`:

Expected: Account shows Verified and no resend button; a wrong current password shows the field error; a correct change shows the toast and the session survives; Sign out all devices lands on `/login` and Back does not restore the dashboard; the delete dialog keeps the button disabled until the typed email matches; after deletion `/login` shows "Your account was deleted." Re-seed with `shortie seed` afterwards.

- [ ] **Step 9: Commit**

```bash
git add "web/app/(app)/dashboard/account" "web/app/(auth)/login/page.tsx" web/components/resend-verification.tsx web/components/unverified-banner.tsx web/components/nav-user.tsx web/lib/api-client.ts web/lib/upstream.ts
git commit -m "feat(web): add the account page for password, sessions, and deletion"
```

---

### Task 9: Whole-branch verification

**Files:** none (verification only).

- [ ] **Step 1: Go**

Run from `api/`:
`gofmt -l . ; go vet ./... ; $(go env GOPATH)/bin/staticcheck ./...`
Expected: no output from any of the three.

Run: `TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test -race ./...`
Expected: every package `ok`.

- [ ] **Step 2: Web**

Run from `web/`: `bun run typecheck && bun run lint && bun run build`
Expected: no errors; `/dashboard/account`, `/dashboard/settings`, `/dashboard/get-help` appear in the route list.

- [ ] **Step 3: Browser sweep at 390px and 1440px**

| Page | Check |
|---|---|
| `/dashboard/get-help` | every link resolves, FAQ opens by keyboard, no horizontal scroll |
| `/dashboard/settings` | theme persists after reload, default range applies to all three range pages, URL range wins |
| `/dashboard/account` | one resend control, password errors inline, sign-out-all and delete both leave no session behind |

- [ ] **Step 4: Update the ledger**

Append what shipped, what was skipped, and the verification output to `.superpowers/sdd/2026-12-01-account-settings-help/progress.md` (local, gitignored).
