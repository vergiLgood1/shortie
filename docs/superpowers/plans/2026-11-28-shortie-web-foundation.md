# Shortie web foundation, auth, and links: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Connect the Next.js dashboard to the Go API with a same-origin BFF, then ship login, signup, password reset, email verification, link CRUD, and a real dashboard.

**Architecture:** Browser calls `/api/*` on the Next origin. `app/api/[...path]/route.ts` forwards to Go with an allowlist, injecting `X-Origin-Secret` and the real client IP. Server Components call Go directly with the session cookie. Go gains three capabilities the UI needs: `GET /api/links/{id}`, `GET /api/overview`, and email links that point at Next pages.

**Tech Stack:** Go 1.27.4, stdlib `net/http`, pgx/v5, sqlc v1.28.0, goose. Next 16.4.6 App Router, React 19.3.1, Tailwind v4, shadcn/ui, recharts, bun.

**Spec:** `docs/superpowers/specs/2026-11-28-shortie-web-foundation-design.md`

## Global Constraints

- API paths carry no version segment: `/api/auth/*`, `/api/links`, `/api/overview`, `/api/report`.
- Error body is always `{"error":{"code":"...","message":"..."}}`. The UI renders `message`, never invents its own text for a known code.
- Go: no new dependencies. `sqlc generate` runs as `go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.28.0 generate`.
- Integration tests need `TEST_DATABASE_URL=postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable`.
- Session cookie is `HttpOnly`, `SameSite=Lax`, `Secure` on https, `__Host-` prefixed on https. The BFF copies `Set-Cookie` verbatim and never rebuilds it.
- Zod is used only for `?next=`, cookies this app writes, and the BFF path allowlist. Form fields use HTML attributes plus Go's error codes.
- UI copy is English. One accent `--primary`. Radius 8 nav / 12 control / 16 card / pill badge. Cards use a 1px ring, never a shadow. `tabular-nums` on every number.
- No placeholder metrics, no fake testimonials, no nav item without a real destination.
- Web commands run in `web/`: `bun run build`, `bun run lint`, `bun run typecheck`.
- The web repo has no unit-test runner and this plan does not add one. Web verification is typecheck, build, and the explicit `curl` or browser assertions written into each task.

## Review Focus

1. **A path that collides with a real route.** `/login`, `/dashboard`, `/api/x`, `/favicon.ico` must reach Next, never `app/[slug]/route.ts`. A reasonable person expects typing `/login` to show the login page.
2. **`Set-Cookie` on login and logout.** Logout sets two cookies, one of them `__Host-` prefixed. A reasonable person expects to be signed out after clicking Sign out, and to stay signed in after refreshing.
3. **Unverified account pressing Create.** A reasonable person expects an explanation and a Resend button, not "Something went wrong".
4. **Zero-data account.** New user with no links, then with links but no clicks. A reasonable person expects an empty state that says what to do next, never a blank box, `NaN`, or a broken chart.
5. **Maximum-length values.** Destination 2048 chars, title 200 chars, slug 32 chars. A reasonable person expects the table and the bar chart to stay inside the layout at 390px.

---

## Part 1: Go

### Task 1: `GET /api/links/{id}`

**Files:**
- Modify: `api/internal/links/service.go`
- Modify: `api/internal/links/handler.go`
- Modify: `api/internal/links/service_test.go`
- Modify: `api/internal/db/queries/links.sql` (no change expected; `GetLinkByID` already exists)

**Interfaces:**
- Consumes: `sqlcgen.Queries.GetLinkByID(ctx, id int64) (sqlcgen.Link, error)`, `links.ErrNotFound`, `links.toLink(row sqlcgen.Link) Link`.
- Produces: `func (s *Service) Get(ctx context.Context, userID, id int64) (Link, error)` returning `ErrNotFound` when the row is missing or owned by someone else. Handler route `GET /api/links/{id}` returning `200 {"link": <payload>}`.

- [ ] **Step 1: Write the failing service test**

Add to `api/internal/links/service_test.go`:

```go
func TestGetReturnsOwnLinkOnly(t *testing.T) {
	// create owner and intruder users, one link owned by owner
	// svc.Get(ctx, owner.ID, link.ID) -> link.Slug == created.Slug
	// svc.Get(ctx, intruder.ID, link.ID) -> errors.Is(err, links.ErrNotFound)
	// svc.Get(ctx, owner.ID, link.ID+9999) -> errors.Is(err, links.ErrNotFound)
}
```

- [ ] **Step 2: Run it and confirm it fails**

Run: `cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/links -run TestGetReturnsOwnLinkOnly -v`
Expected: FAIL, `svc.Get undefined`.

- [ ] **Step 3: Implement `Service.Get`**

Fetch with `GetLinkByID`. On `pgx.ErrNoRows` or `row.UserID != userID`, return `ErrNotFound`. Otherwise return `toLink(row)`. Ownership lives in the service so `Get`, `Update`, and `Delete` share one rule.

- [ ] **Step 4: Write the failing handler test**

Add to `api/internal/links/service_test.go`:

```go
func TestGetLinkHandlerStatuses(t *testing.T) {
	// no cookie                      -> 401
	// "GET /api/links/abc"           -> 400 invalid_id
	// intruder cookie                -> 404
	// owner cookie                   -> 200, body decodes to {"link":{...}} with matching slug
}
```

- [ ] **Step 5: Run it and confirm it fails**

Run: `cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/links -run TestGetLinkHandlerStatuses -v`
Expected: FAIL, `404` where `200` is expected because the route does not exist.

- [ ] **Step 6: Add the route and handler**

In `handler.go`, register `mux.HandleFunc("GET /api/links/{id}", h.get)`. The handler parses `r.PathValue("id")` with `strconv.ParseInt`, replies `400 invalid_id` on failure, calls `h.svc.Get`, maps `ErrNotFound` to `404 not_found`, and writes `map[string]any{"link": payload(l)}`.

- [ ] **Step 7: Run the package tests**

Run: `cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/links -v`
Expected: PASS.

- [ ] **Step 8: Commit**

```bash
git add api/internal/links
git commit -m "feat(api): add GET /api/links/{id}"
```

### Task 2: Overview queries and service

**Files:**
- Modify: `api/internal/db/queries/stats.sql`
- Modify: `api/internal/db/sqlcgen/*` (generated)
- Create: `api/internal/analytics/overview.go`
- Create: `api/internal/analytics/overview_test.go`

**Interfaces:**
- Consumes: `sqlcgen.Queries`.
- Produces:
  - `type OverviewService struct` and `func NewOverviewService(q *sqlcgen.Queries) *OverviewService`
  - `func (s *OverviewService) Overview(ctx context.Context, userID int64, from, to time.Time) (Overview, error)`
  - `type Overview struct` with JSON tags: `range`, `from`, `to`, `links_total`, `links_active`, `clicks_all_time`, `clicks`, `clicks_previous`, `bots`, `clicks_by_day []DayClicks`, `device_split []NamedCount`, `top_links []TopLink`
  - `type DayClicks struct { Day string \`json:"day"\`; Clicks int64 \`json:"clicks"\` }`
  - `type TopLink struct { ID int64 \`json:"id"\`; Slug string \`json:"slug"\`; Title string \`json:"title"\`; Clicks int64 \`json:"clicks"\` }`

- [ ] **Step 1: Write the five queries**

Append to `api/internal/db/queries/stats.sql`. Every one joins `links` and filters `l.user_id`.

```sql
-- name: OverviewTotals :one
SELECT
    (SELECT count(*) FROM links WHERE user_id = sqlc.arg(user_id))::bigint AS links_total,
    (SELECT count(*) FROM links WHERE user_id = sqlc.arg(user_id) AND disabled = false)::bigint AS links_active,
    (SELECT count(*) FROM clicks c JOIN links l ON l.id = c.link_id
     WHERE l.user_id = sqlc.arg(user_id) AND c.is_bot = false)::bigint AS clicks_all_time;

-- name: OverviewRange :one
SELECT count(*) FILTER (WHERE c.is_bot = false)::bigint AS clicks,
       count(*) FILTER (WHERE c.is_bot = true)::bigint  AS bots
FROM clicks c JOIN links l ON l.id = c.link_id
WHERE l.user_id = sqlc.arg(user_id)
  AND c.clicked_at >= sqlc.arg(from_at) AND c.clicked_at < sqlc.arg(to_at);

-- name: OverviewClicksPerDay :many
SELECT to_char(date_trunc('day', c.clicked_at AT TIME ZONE 'UTC'), 'YYYY-MM-DD')::text AS day,
       count(*)::bigint AS clicks
FROM clicks c JOIN links l ON l.id = c.link_id
WHERE l.user_id = sqlc.arg(user_id) AND c.is_bot = false
  AND c.clicked_at >= sqlc.arg(from_at) AND c.clicked_at < sqlc.arg(to_at)
GROUP BY 1 ORDER BY 1;

-- name: OverviewDeviceSplit :many
SELECT coalesce(c.device_class, 'unknown')::text AS name, count(*)::bigint AS clicks
FROM clicks c JOIN links l ON l.id = c.link_id
WHERE l.user_id = sqlc.arg(user_id) AND c.is_bot = false
  AND c.clicked_at >= sqlc.arg(from_at) AND c.clicked_at < sqlc.arg(to_at)
GROUP BY 1 ORDER BY clicks DESC, name ASC;

-- name: OverviewTopLinks :many
SELECT l.id, l.slug, coalesce(l.title, '')::text AS title, count(*)::bigint AS clicks
FROM clicks c JOIN links l ON l.id = c.link_id
WHERE l.user_id = sqlc.arg(user_id) AND c.is_bot = false
  AND c.clicked_at >= sqlc.arg(from_at) AND c.clicked_at < sqlc.arg(to_at)
GROUP BY l.id, l.slug, l.title
ORDER BY clicks DESC, l.slug ASC
LIMIT 5;
```

- [ ] **Step 2: Regenerate**

Run: `cd api && go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.28.0 generate`
Expected: `sqlcgen` gains `OverviewTotals`, `OverviewRange`, `OverviewClicksPerDay`, `OverviewDeviceSplit`, `OverviewTopLinks`.

- [ ] **Step 3: Write the failing service test**

In `api/internal/analytics/overview_test.go`:

```go
func TestOverviewCountsOnlyOwnLinks(t *testing.T) {
	// user A: 2 links (1 disabled), 3 human clicks today, 1 bot click today
	// user B: 1 link, 5 human clicks today
	// Overview(A, now-7d, now) -> links_total 2, links_active 1,
	//   clicks_all_time 3, clicks 3, bots 1, top_links[0].Slug == A's clicked slug
}

func TestOverviewRangeBoundaries(t *testing.T) {
	// click exactly at from -> counted; exactly at to -> not counted
}

func TestOverviewFillsMissingDays(t *testing.T) {
	// 3-day range with one click -> clicks_by_day has 3 entries, two of them zero
}

func TestOverviewPreviousPeriod(t *testing.T) {
	// click 8 days ago with a 7-day range -> clicks 0, clicks_previous 1
}

func TestOverviewEmptyUser(t *testing.T) {
	// no links -> all zeros, empty slices, no error
}
```

- [ ] **Step 4: Run and confirm failure**

Run: `cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/analytics -run TestOverview -v`
Expected: FAIL, `undefined: analytics.NewOverviewService`.

- [ ] **Step 5: Implement `Overview`**

Fetch totals and the current range. Fetch `clicks_previous` by calling `OverviewRange` again with `from-window` to `from`, where `window = to.Sub(from)`. Walk day by day from `truncate(from)` to `truncate(to)` in UTC and emit `DayClicks` for every day, zero when the query returned nothing. That is what makes the area chart continuous. Convert sqlc rows to `DayClicks`, `NamedCount`, `TopLink`.

- [ ] **Step 6: Run the package tests**

Run: `cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/analytics -v`
Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add api/internal/db/queries/stats.sql api/internal/db/sqlcgen api/internal/analytics
git commit -m "feat(api): add user-scoped overview aggregation"
```

### Task 3: `GET /api/overview` route

**Files:**
- Create: `api/internal/analytics/overview_handler.go`
- Modify: `api/internal/analytics/overview_test.go`
- Modify: `api/internal/server/server.go`
- Modify: `api/cmd/shortie/main.go`

**Interfaces:**
- Consumes: `analytics.OverviewService.Overview`, `links.Service.List`, `links.Payload`, `httpx.UserFrom`.
- Produces: `func NewOverviewHandler(overview *OverviewService, linkStore *links.Service) http.Handler` serving `GET /api/overview?range=7d|30d|90d`. `server.Deps` gains `Overview *analytics.OverviewService`.

- [ ] **Step 1: Export the link payload**

Rename `payload` to `Payload` in `api/internal/links/handler.go` and update its two call sites. Add the same to the existing `list` and `get` handlers. No behaviour change.

- [ ] **Step 2: Write the failing handler test**

```go
func TestOverviewHandlerStatuses(t *testing.T) {
	// no cookie            -> 401
	// ?range=1y            -> 400 invalid_range
	// ?range=90d           -> 200
	// body.recent_links    -> at most 5, all owned by the caller
	// body.range           -> "90d"
}
```

- [ ] **Step 3: Run and confirm failure**

Run: `cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/analytics -run TestOverviewHandler -v`
Expected: FAIL, `undefined: analytics.NewOverviewHandler`.

- [ ] **Step 4: Implement the handler**

Add `parseOverviewRange(raw string) (OverviewRange, error)` returning the canonical label (`"7d"`, `"30d"`, `"90d"`) and its `time.Duration`, defaulting to `7d`. Do **not** extend the existing `parseRange`: that one also serves `/api/links/{id}/stats`, which stays at 7d and 30d. (Superseded 2026-12-01: the per-link stats endpoint now accepts 90d too; see `docs/superpowers/specs/2026-12-01-per-link-analytics-design.md`.)

On success write `200` with the overview struct plus `recent_links` from `linkStore.List(ctx, user.ID, nil, nil, "", 5)` mapped through `links.Payload`. Set `ov.Range` to the canonical label and format `From` / `To` as RFC3339 in UTC; the service does not know the label. Reuse the package's existing `writeJSON` and `writeError`.

- [ ] **Step 5: Wire it in `server.go` and `main.go`**

Add `Overview` to `Deps`, build `analytics.NewOverviewService(q)` in `main.go`, and register:

```go
mux.Handle("GET /api/overview", httpx.RequireUser(d.Auth)(analytics.NewOverviewHandler(d.Overview, d.Links)))
```

Place it next to the stats route.

- [ ] **Step 6: Run the full Go suite**

Run: `cd api && go build ./... && go vet ./... && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./...`
Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add api/internal/analytics api/internal/links/handler.go api/internal/server/server.go api/cmd/shortie/main.go
git commit -m "feat(api): serve GET /api/overview for the dashboard"
```

### Task 4: Point email links at Next, keep old links working

**Files:**
- Modify: `api/internal/auth/email_flow.go`
- Modify: `api/internal/auth/email_handler.go`
- Modify: `api/internal/auth/handler.go`
- Modify: `api/internal/auth/email_flow_test.go`

**Interfaces:**
- Produces: verification email links to `{baseURL}/verify-email?token=...`; reset email links to `{baseURL}/reset-password?token=...`. `GET /api/auth/verify` returns `200 {"status":"verified"}` when `Accept` contains `application/json`, and keeps the HTML page otherwise. `GET /api/auth/password/reset/confirm` answers `302` to `{baseURL}/reset-password?token=...`.

- [ ] **Step 1: Write the failing tests**

```go
func TestVerificationLinkTargetsNext(t *testing.T)      // body contains "/verify-email?token="
func TestResetLinkTargetsNext(t *testing.T)             // body contains "/reset-password?token="
func TestVerifyReturnsJSONWhenAsked(t *testing.T)       // Accept: application/json -> 200 {"status":"verified"}
func TestVerifyReturnsJSONOnBadToken(t *testing.T)      // -> 400 {"error":{"code":"invalid_token"}}
func TestResetConfirmRedirects(t *testing.T)            // GET -> 302, Location "/reset-password?token=abc"
```

- [ ] **Step 2: Run and confirm failure**

Run: `cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/auth -run 'TestVerificationLink|TestResetLink|TestVerifyReturns|TestResetConfirm' -v`
Expected: FAIL on all five.

- [ ] **Step 3: Change the two link builders**

`email_flow.go:81` → `f.baseURL + "/verify-email?token=" + token`.
`email_flow.go:128` → `f.baseURL + "/reset-password?token=" + token`.

- [ ] **Step 4: Add JSON content negotiation to `verify`**

At the top of `emailHandler.verify`, if `strings.Contains(r.Header.Get("Accept"), "application/json")`, answer JSON: `200 {"status":"verified"}`, `400 {"error":{"code":"invalid_token","message":"this link is expired or already used"}}`, `500 {"error":{"code":"internal",...}}`. Keep the HTML path untouched for old links.

- [ ] **Step 5: Turn the reset form route into a redirect**

Replace `emailHandler.resetForm` with a handler that sets `Location: /reset-password?token=` + `url.QueryEscape(r.URL.Query().Get("token"))` and returns `302`. Keep `resetSubmit` exactly as is; it already accepts JSON.

- [ ] **Step 6: Run the auth package**

Run: `cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/auth -v`
Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add api/internal/auth
git commit -m "feat(api): point email links at the Next pages"
```

---

## Part 2: Web foundation

### Task 5: BFF route handler

**Files:**
- Create: `web/lib/upstream.ts`
- Create: `web/app/api/[...path]/route.ts`
- Create: `web/.env.example`
- Modify: `web/.gitignore` if `.env*` is not already ignored

**Interfaces:**
- Produces:
  - `lib/upstream.ts`: `export const API_URL: string`, `export function isAllowedPath(path: string): boolean`, `export function upstreamHeaders(input: { cookie?: string | null; clientIp?: string | null; country?: string | null; origin?: string | null; contentType?: string | null; accept?: string | null; userAgent?: string | null; secFetchSite?: string | null }): Headers`
  - `app/api/[...path]/route.ts`: exports `GET`, `POST`, `PATCH`, `DELETE`, each `(request: Request, ctx: { params: Promise<{ path: string[] }> }) => Promise<Response>`, plus `export const dynamic = "force-dynamic"`.

- [ ] **Step 1: Write the allowlist and header builder**

`isAllowedPath` accepts exactly these shapes:

```
/api/auth/signup
/api/auth/login
/api/auth/logout
/api/auth/me
/api/auth/verify
/api/auth/verify/resend
/api/auth/password/reset
/api/auth/password/reset/confirm
/api/links
/api/links/{digits}
/api/links/{digits}/stats
/api/overview
/api/report
```

Anything else, including `/api/links/1/../../admin`, returns false. `upstreamHeaders` sets `x-origin-secret` only when `process.env.ORIGIN_SECRET` is non-empty, sets `cf-connecting-ip` from `clientIp`, sets `cf-ipcountry` when present, and copies only the listed headers. It never copies `host` or any incoming `x-forwarded-*`.

- [ ] **Step 2: Implement the handler**

For each exported method: `await ctx.params`, join with `/`, prefix `/api/`, reject with `404` when `isAllowedPath` is false. Resolve `clientIp` from `x-real-ip`, else the first `x-forwarded-for` entry, else `"127.0.0.1"`. `fetch(API_URL + path, { method, headers, body, redirect: "manual", cache: "no-store" })`. Return `new Response(upstream.body, { status, headers })` where `headers` copies every upstream header except `content-encoding`, `content-length`, `transfer-encoding`, and then appends each entry of `upstream.headers.getSetCookie()`.

- [ ] **Step 3: Write `.env.example`**

```
API_URL=http://localhost:8080
ORIGIN_SECRET=
```

- [ ] **Step 4: Verify the allowlist with curl**

Start Go on 8080 and `bun dev` on 3000, then run each and compare:

```bash
curl -s -o /dev/null -w '%{http_code}\n' localhost:3000/api/links          # 401
curl -s -o /dev/null -w '%{http_code}\n' localhost:3000/api/links/1        # 401
curl -s -o /dev/null -w '%{http_code}\n' localhost:3000/api/admin          # 404
curl -s -o /dev/null -w '%{http_code}\n' localhost:3000/api/links/1/../admin # 404
curl -s -o /dev/null -w '%{http_code}\n' localhost:3000/api/auth/signup -X POST -H 'Content-Type: application/json' -d '{}'  # 400
```

- [ ] **Step 5: Verify `Set-Cookie` survives**

```bash
curl -si -X POST localhost:3000/api/auth/signup -H 'Content-Type: application/json' \
  -d '{"email":"bff@example.test","password":"rahasia12345"}' | grep -i set-cookie
```

Expected: a `shortie_session=...; HttpOnly; SameSite=Lax; Path=/` line. On https it must carry `__Host-` and `Secure`.

- [ ] **Step 6: Run typecheck and commit**

```bash
cd web && bun run typecheck && bun run lint
git add web/lib/upstream.ts web/app/api web/.env.example
git commit -m "feat(web): add same-origin BFF for the Go API"
```

### Task 6: Session guard and server fetch

**Files:**
- Create: `web/lib/api-server.ts`
- Create: `web/lib/session.ts`
- Create: `web/lib/errors.ts`
- Create: `web/lib/next-path.ts`
- Create: `web/app/(app)/layout.tsx`
- Move: `web/app/dashboard/` → `web/app/(app)/dashboard/`

**Interfaces:**
- Produces:
  - `lib/api-server.ts`: `export async function goFetch(path: string, init?: { method?: string; body?: unknown; cookie?: string | null; headers?: Record<string, string>; redirect?: RequestRedirect }): Promise<Response>`
  - `lib/session.ts`: `export type SessionUser = { id: number; email: string; email_verified: boolean }`, `export const getSession = cache(async (): Promise<SessionUser | null>)`, `export async function requireSession(): Promise<SessionUser>`
  - `lib/errors.ts`: `export type ApiErrorBody = { error: { code: string; message: string } }`, `export async function readError(res: Response): Promise<ApiErrorBody>`
  - `lib/next-path.ts`: `export function safeNextPath(raw: string | null | undefined): string`
  - `app/(app)/layout.tsx` default export rendering the shell with `user: SessionUser`.

- [ ] **Step 1: Implement `goFetch`**

`import "server-only"`. Prefix `API_URL`, set `content-type: application/json` when a body is present, forward `cookie` when given, add `x-origin-secret` when set, and force `cache: "no-store"`.

- [ ] **Step 2: Implement the guard**

`getSession` reads `(await cookies()).get("__Host-shortie_session") ?? cookies().get("shortie_session")`, returns `null` when absent, calls `goFetch("/api/auth/me", { cookie })`, returns `body.user` on `200`, `null` on `401`. Wrap in React `cache()`. `requireSession` calls `getSession` and `redirect("/login")` on `null`.

- [ ] **Step 3: Implement `safeNextPath` with Zod**

```ts
const nextPath = z.string().startsWith("/").refine((v) => !v.startsWith("//"))
```

Return `"/dashboard"` when parsing fails or the value is missing.

- [ ] **Step 4: Build the guarded layout**

Move the dashboard directory first so the route stays `/dashboard`:

```bash
git mv web/app/dashboard "web/app/(app)/dashboard"
```

`app/(app)/layout.tsx` is an async Server Component. Call `requireSession()`, then render the existing `<AppSidebar />` and `<SiteHeader />` with no props yet, and `<main>{children}</main>`. Keep the `SidebarProvider` / `SidebarInset` structure the old dashboard page used. The template content still builds; Task 7 gives the components their real props.

- [ ] **Step 5: Verify the guard**

With no cookie, `curl -si localhost:3000/dashboard | head -1` must be `307` with `location: /login`. With a valid cookie it must be `200`.

- [ ] **Step 6: Run typecheck and commit**

```bash
cd web && bun run typecheck && bun run lint && bun run build
git add web/lib web/app/\(app\) web/app/dashboard
git commit -m "feat(web): add session guard and server-side API client"
```

### Task 7: Real shell, no placeholders

**Files:**
- Modify: `web/components/app-sidebar.tsx`
- Modify: `web/components/site-header.tsx`
- Modify: `web/components/nav-main.tsx`
- Modify: `web/components/nav-user.tsx`
- Delete: `web/components/nav-documents.tsx`, `web/components/nav-secondary.tsx`
- Modify: `web/app/page.tsx`

**Interfaces:**
- Consumes: `SessionUser` from `lib/session.ts`.
- Produces: `AppSidebar({ user }: { user: SessionUser })`, `SiteHeader({ user }: { user: SessionUser })`. Logout posts to `/api/auth/logout` then `router.replace("/login")` and `router.refresh()`.

- [ ] **Step 1: Replace the nav data**

Nav groups become: `Links` → `/dashboard/links` (icon `Link2`), `Analytics` → `/dashboard/analytics` (icon `ChartArea`), `Settings` → `/dashboard/settings` (icon `Settings`). Secondary: `Report abuse` → `/report` (icon `Flag`). Remove `Documents`, `Data Library`, `Reports`, `Word Assistant` and the `nav-documents.tsx` / `nav-secondary.tsx` files.

- [ ] **Step 2: Replace the user block**

`nav-user.tsx` shows `user.email` and a derived initial instead of `shadcn / m@example.com`. Its menu contains `Sign out` only. No dead `Account` or `Billing` items.

- [ ] **Step 3: Replace the landing page**

`app/page.tsx` becomes a Server Component: headline, one paragraph stating what Shortie does, and two buttons, `Create account` → `/signup` and `Sign in` → `/login`. Remove "Project ready!" and the fake button.

- [ ] **Step 4: Pass the user through the layout**

In `app/(app)/layout.tsx`, pass `user={user}` to both components. The layout already called `requireSession()` in Task 6; no extra fetch.

- [ ] **Step 5: Verify**

Run `cd web && bun run build`. Then in the browser: nav highlights the active route, no console errors, `/` shows the new copy, `Sign out` from the user menu lands on `/login`.

- [ ] **Step 6: Commit**

```bash
git add web/components web/app/page.tsx web/app/\(app\)/layout.tsx
git commit -m "feat(web): replace template shell with real navigation"
```

---

## Part 3: Auth pages

### Task 8: `/login`

**Files:**
- Create: `web/app/(auth)/layout.tsx`
- Create: `web/app/(auth)/login/page.tsx`
- Create: `web/app/(auth)/login/login-form.tsx`

**Interfaces:**
- Consumes: `safeNextPath`, `readError`.
- Produces: `LoginForm({ next }: { next: string })`, a client component posting `{email, password}` to `/api/auth/login`.

- [ ] **Step 1: Build the auth layout**

Centered card, no sidebar, `max-w-sm`, app name at the top, link to the other auth page at the bottom. Use `Card`, `Input`, `Label`, `Button`.

- [ ] **Step 2: Build the form**

Client component. `onSubmit` prevents default, disables the button, posts JSON. On success `router.replace(next)` then `router.refresh()`. On failure read `error.message` and render it in a `role="alert"` paragraph above the button. Inputs: `type="email" required`, `type="password" required minLength={12} autoComplete="current-password"`.

- [ ] **Step 3: Wire the page**

Server Component reading `searchParams` (a Promise in Next 16), computing `next = safeNextPath(params.next)`, rendering `<LoginForm next={next} />`. If `getSession()` is non-null, `redirect("/dashboard")`.

- [ ] **Step 4: Verify**

Wrong password shows the Go message and keeps the email. Correct password lands on `/dashboard`. `/login?next=https://evil.test` lands on `/dashboard`, not the external URL.

- [ ] **Step 5: Commit**

```bash
git add web/app/\(auth\)
git commit -m "feat(web): add the login page"
```

### Task 9: `/signup`

**Files:**
- Create: `web/app/(auth)/signup/page.tsx`
- Create: `web/app/(auth)/signup/signup-form.tsx`

**Interfaces:**
- Produces: `SignupForm()` posting `{email, password}` to `/api/auth/signup`. Success redirects to `/dashboard` because the API already sets the session cookie.

- [ ] **Step 1: Build the form**

Same shape as `LoginForm`. `autoComplete="new-password"`, `minLength={12}`, helper text "At least 12 characters". On `201` go to `/dashboard`; on `400` show `error.message`; on `429` show the message and disable submit for 60 seconds.

- [ ] **Step 2: Verify**

Signup with a 12-character password lands on `/dashboard` and the banner from Task 10 is visible. Signup with 11 characters shows `email is invalid or password is shorter than 12 characters` before any redirect.

- [ ] **Step 3: Commit**

```bash
git add web/app/\(auth\)/signup
git commit -m "feat(web): add the signup page"
```

### Task 10: Unverified banner and resend

**Files:**
- Create: `web/components/unverified-banner.tsx`
- Modify: `web/app/(app)/layout.tsx`

**Interfaces:**
- Consumes: `SessionUser.email_verified`.
- Produces: `UnverifiedBanner({ email }: { email: string })`, a client component posting to `/api/auth/verify/resend`.

- [ ] **Step 1: Build the banner**

Rendered by the layout only when `user.email_verified === false`, above `{children}`. Copy: "Confirm your email to create links. We sent a link to {email}." Button `Resend email`. On `204` show "Sent. Check your inbox." On `429` show the `Retry-After` message. Disable while in flight.

- [ ] **Step 2: Block Create in the UI**

The Create button (Task 14) reads `email_verified` and renders disabled with a tooltip pointing at the banner. The API still enforces `403`; the UI block is UX, not security.

- [ ] **Step 3: Verify**

Unverified account sees the banner on `/dashboard` and `/dashboard/links`, the Create button is disabled, and Resend returns the sent message.

- [ ] **Step 4: Commit**

```bash
git add web/components/unverified-banner.tsx web/app/\(app\)/layout.tsx
git commit -m "feat(web): remind unverified users and offer resend"
```

### Task 11: Password reset flow

**Files:**
- Create: `web/app/(auth)/forgot-password/page.tsx`
- Create: `web/app/(auth)/forgot-password/forgot-password-form.tsx`
- Create: `web/app/(auth)/reset-password/page.tsx`
- Create: `web/app/(auth)/reset-password/reset-password-form.tsx`

**Interfaces:**
- Produces: forms posting to `/api/auth/password/reset` and `/api/auth/password/reset/confirm`.

- [ ] **Step 1: Build `/forgot-password`**

Email field, posts JSON. On `202` replace the form with "If that address exists, a reset link is on its way." Never reveal whether the address is registered, matching the API.

- [ ] **Step 2: Build `/reset-password`**

Reads `?token=`. When the token is missing or empty, render "This link is incomplete" with a link to `/forgot-password`, and no form. Otherwise a password field posting `{token, password}`. On `200` show "Password changed. Sign in with the new one." and a link to `/login`. On `400 invalid_token` show the expired message. On `400 weak_password` keep the token and show the length rule.

- [ ] **Step 3: Verify**

Request a reset from `/forgot-password`, read the link from the Go log, open it, set a new password, sign in with it. Then open the same link again: it must show the expired state.

- [ ] **Step 4: Commit**

```bash
git add web/app/\(auth\)/forgot-password web/app/\(auth\)/reset-password
git commit -m "feat(web): add the password reset flow"
```

### Task 12: `/verify-email`

**Files:**
- Create: `web/app/(auth)/verify-email/page.tsx`

**Interfaces:**
- Consumes: `goFetch`.
- Produces: a Server Component that calls `GET /api/auth/verify?token=` with `Accept: application/json` and renders one of three states.

- [ ] **Step 1: Build the page**

`searchParams` is a Promise. When `token` is missing, render "This link is incomplete". Otherwise call `goFetch("/api/auth/verify?token=" + encodeURIComponent(token), { method: "GET" })` with the JSON accept header. Map `200` → "Email confirmed", `400 invalid_token` → "This link is expired or already used", anything else → "Something went wrong, try the link again in a minute". Each state links to `/dashboard` or `/login`.

- [ ] **Step 2: Verify**

Open the verification link from the Go log. The page says confirmed and the banner disappears after a reload. Open it a second time: expired state, HTTP 200 page, no crash.

- [ ] **Step 3: Commit**

```bash
git add web/app/\(auth\)/verify-email
git commit -m "feat(web): add the email verification result page"
```

---

## Part 4: Links

### Task 13: Links list with search and pagination

**Files:**
- Create: `web/app/(app)/dashboard/links/page.tsx`
- Create: `web/components/links/link-table.tsx`
- Create: `web/lib/api-client.ts`
- Delete: `web/components/data-table.tsx`, `web/app/(app)/dashboard/data.json`

**Interfaces:**
- Produces:
  - `lib/api-client.ts`: `export type Link = { id: number; slug: string; destination: string; title: string; click_count: number; created_at: string; updated_at: string; disabled: boolean }`, `export type LinksPage = { links: Link[]; next_cursor: string }`, `export async function listLinks(params: { q?: string; cursor?: string }): Promise<LinksPage>`
  - `LinkTable({ initial, canCreate }: { initial: LinksPage; canCreate: boolean })`, a client component.

- [ ] **Step 1: Build the API client**

Thin wrapper over `fetch("/api/links?...")` that throws `ApiErrorBody` on non-2xx. Browser-only; no `server-only` import.

- [ ] **Step 2: Build the table**

Columns: Short link (slug, copied on click, shown as `/{slug}`), Destination (truncated, `title` attribute with the full value), Clicks (`tabular-nums`), Status (badge `Active` / `Disabled`), Created (`Intl.DateTimeFormat`, `tabular-nums`), Actions (dropdown: Edit, Delete, Open). Search input above the table, debounced 300ms, writing `q` to the URL. `Load more` button when `next_cursor` is non-empty, appending rows.

- [ ] **Step 3: Handle the states**

Loading: `Skeleton` rows. Empty with `q`: "No links match {q}" and a Clear button. Empty without `q`: `EmptyState` with "Create your first link" and the Create button. Error: inline message plus a Retry button.

- [ ] **Step 4: Wire the page**

Server Component: `requireSession()`, read `searchParams`, call `goFetch("/api/links?q=...")` for the first page, render `<LinkTable initial={...} canCreate={user.email_verified} />` inside `<Suspense>` because the table reads `useSearchParams`.

- [ ] **Step 5: Verify**

Create three links through the API with `curl`, then: the table lists them newest first, search by slug narrows them, `Load more` appends, and a 2048-character destination truncates without overflowing at 390px.

- [ ] **Step 6: Commit**

```bash
git add web/app/\(app\)/dashboard/links web/components/links web/lib/api-client.ts
git rm web/components/data-table.tsx "web/app/(app)/dashboard/data.json"
git commit -m "feat(web): add the links table"
```

### Task 14: Create link dialog

**Files:**
- Create: `web/components/links/create-link-dialog.tsx`
- Modify: `web/components/site-header.tsx`

**Interfaces:**
- Produces: `CreateLinkDialog({ disabled, label }: { disabled: boolean; label?: string })`, a client component with its own trigger button (`label` defaults to `New link`). Posts `{destination, slug, title}` to `/api/links`, then `router.refresh()`. Being self-contained is what lets Task 18's empty state reuse it without duplicating dialog state.

- [ ] **Step 1: Build the dialog**

Trigger button shows `label`, `disabled` when `disabled` is true with a tooltip "Confirm your email first". Fields: Destination (`type="url" required placeholder="https://"`), Slug (optional, `pattern="[a-z0-9_-]{3,32}"`, helper "3-32 characters, a-z 0-9 - _"), Title (optional, `maxLength={200}`). On success close, reset, `router.refresh()`.

- [ ] **Step 2: Map the error codes**

`invalid_destination`, `invalid_slug`, `reserved_slug`, `slug_taken`, `title_too_long`, `email_unverified` each show `error.message` under the matching field, or under the form for `email_unverified`. Unknown codes show the message at the top.

- [ ] **Step 3: Verify**

Create with a custom slug, with a random slug, with a reserved slug (`login`), with an existing slug, and with `ftp://x`. Each shows the matching Go message and the dialog stays open. Unverified account sees the button disabled.

- [ ] **Step 4: Commit**

```bash
git add web/components/links/create-link-dialog.tsx web/components/site-header.tsx
git commit -m "feat(web): add the create link dialog"
```

### Task 15: Edit and delete dialogs

**Files:**
- Create: `web/components/links/edit-link-dialog.tsx`
- Create: `web/components/links/delete-link-dialog.tsx`
- Modify: `web/components/links/link-table.tsx`

**Interfaces:**
- Produces: `EditLinkDialog({ linkId, open, onOpenChange })` fetching `GET /api/links/{id}` on open and sending `PATCH`; `DeleteLinkDialog({ link, open, onOpenChange })` sending `DELETE`.

- [ ] **Step 1: Build the edit dialog**

On open, fetch `/api/links/{id}`. While loading show skeletons in the fields. Fields: Destination, Title, Disabled (`Switch` or `Checkbox`). Slug is read-only with the note "Slugs cannot be changed". Save sends only changed fields. `404` shows "This link no longer exists" and closes.

- [ ] **Step 2: Build the delete dialog**

Shows the slug and destination, asks "Delete /{slug}? The short link stops working immediately." Confirm sends `DELETE`, closes, `router.refresh()`. Cancel does nothing.

- [ ] **Step 3: Wire both into the table**

The row dropdown opens the matching dialog with the row's id. After a successful mutation call `router.refresh()` so the server-rendered first page updates.

- [ ] **Step 4: Verify**

Edit a destination and confirm the table shows it after refresh. Disable a link and confirm the badge flips. Delete a link and confirm the row disappears and `curl -si localhost:8080/{slug}` returns `404`. Open an edit dialog for a link deleted in another tab: it shows "This link no longer exists".

- [ ] **Step 5: Commit**

```bash
git add web/components/links
git commit -m "feat(web): add edit and delete link dialogs"
```

---

## Part 5: Dashboard

### Task 16: Overview cards and area chart

**Files:**
- Create: `web/components/dashboard/overview-cards.tsx`
- Create: `web/components/dashboard/clicks-area-chart.tsx`
- Delete: `web/components/section-cards.tsx`, `web/components/chart-area-interactive.tsx`
- Modify: `web/app/(app)/dashboard/page.tsx`

**Interfaces:**
- Produces:
  - `lib/api-server.ts` gains `export type Overview = { range: "7d" | "30d" | "90d"; from: string; to: string; links_total: number; links_active: number; clicks_all_time: number; clicks: number; clicks_previous: number; bots: number; clicks_by_day: { day: string; clicks: number }[]; device_split: { name: string; clicks: number }[]; top_links: { id: number; slug: string; title: string; clicks: number }[]; recent_links: Link[] }` and `export async function getOverview(range: Overview["range"], cookie: string): Promise<Overview>`
  - `OverviewCards({ data }: { data: Overview })`, `ClicksAreaChart({ data, range }: { data: Overview; range: Overview["range"] })`.

- [ ] **Step 1: Build the cards**

Four cards matching the spec's mapping table. Delta badge only on the clicks card: `previous === 0` renders no badge rather than `+∞`. Bot card shows a percentage with one decimal and the raw count in the footer. All numbers use `tabular-nums`.

- [ ] **Step 2: Build the area chart**

Single series `clicks`, `--chart-1`, `ChartContainer` with `ChartTooltip`. Keep the `ToggleGroup` for `7d` / `30d` / `90d`, but make it drive the URL (`?range=`), not local state. X axis formats `day` as `MMM d`. Y axis hides when all values are zero.

- [ ] **Step 3: Wire the page**

Server Component: `requireSession()`, read `searchParams.range`, validate against the three allowed values, call `getOverview`, render cards then chart. Wrap the chart in `<Suspense>` because it reads `useSearchParams`.

- [ ] **Step 4: Verify**

Seed clicks by curling a link from three different user agents. Confirm: the numbers match `/api/overview` exactly, switching range refetches, and a fresh account shows zeros with no `NaN`.

- [ ] **Step 5: Commit**

```bash
git add web/components/dashboard web/app/\(app\)/dashboard/page.tsx
git rm web/components/section-cards.tsx web/components/chart-area-interactive.tsx
git commit -m "feat(web): fill the dashboard cards and area chart with real data"
```

### Task 17: Device pie and top-links bar

**Files:**
- Create: `web/components/dashboard/device-pie-chart.tsx`
- Create: `web/components/dashboard/top-links-bar-chart.tsx`
- Modify: `web/app/(app)/dashboard/page.tsx`

**Interfaces:**
- Produces: `DevicePieChart({ data }: { data: Overview["device_split"] })`, `TopLinksBarChart({ data }: { data: Overview["top_links"] })`.

- [ ] **Step 1: Build the pie**

`PieChart` + `Pie` with `innerRadius={60}`, `dataKey="clicks"`, `nameKey="name"`. Each slice gets `fill: "var(--chart-N)"` assigned by index. `ChartLegend` is required. Map device names to labels: `desktop` → Desktop, `mobile` → Mobile, `tablet` → Tablet, `unknown` → Unknown.

- [ ] **Step 2: Build the bar**

`BarChart layout="vertical"`, `XAxis type="number" dataKey="clicks" hide`, `YAxis type="category" dataKey="label"` with `tickFormatter` cutting at 12 characters, `Bar radius={5} fill="var(--color-clicks)"`. `label` is `title || slug`.

- [ ] **Step 3: Handle empty data**

Both render an `EmptyState` instead of an empty chart: pie → "No clicks in this range yet", bar → "No clicks yet. Share a link to see it here."

- [ ] **Step 4: Verify**

At 390px both charts stay inside the card with no horizontal scroll. Toggling dark mode keeps every slice distinguishable. With `device_split` empty both show the empty state, not a blank box.

- [ ] **Step 5: Commit**

```bash
git add web/components/dashboard
git commit -m "feat(web): add device and top-links charts"
```

### Task 18: Recent links table on the dashboard

**Files:**
- Create: `web/components/dashboard/recent-links-table.tsx`
- Modify: `web/app/(app)/dashboard/page.tsx`

**Interfaces:**
- Produces: `RecentLinksTable({ links }: { links: Overview["recent_links"] })`, read-only.

- [ ] **Step 1: Build the table**

Five rows max. Columns: Short link, Destination (truncated), Clicks, Created. The whole row links to `/dashboard/links`. No action menu, no dialogs.

- [ ] **Step 2: Handle empty**

No links: "You have not created a link yet" with a `Create your first link` button opening the shared create dialog.

- [ ] **Step 3: Verify**

With 7 links the table shows 5 and the newest is first. Clicking a row lands on `/dashboard/links`. A 2048-character destination truncates.

- [ ] **Step 4: Commit**

```bash
git add web/components/dashboard/recent-links-table.tsx web/app/\(app\)/dashboard/page.tsx
git commit -m "feat(web): add the recent links table to the dashboard"
```

---

## Part 6: Redirect and finish

### Task 19: Slug redirect route

**Files:**
- Create: `web/app/[slug]/route.ts`
- Modify: `web/AGENTS.md`

**Interfaces:**
- Produces: `GET(request: Request, ctx: { params: Promise<{ slug: string }> })` returning Go's `302` and `Location` untouched, or `404`.

- [ ] **Step 1: Implement the route**

`await ctx.params`, reject a slug containing `/` with `404`. `goFetch("/" + encodeURIComponent(slug), { method: "GET" })` with `redirect: "manual"`, forwarding `user-agent`, `referer`, `cf-ipcountry` from the incoming request. Return `302` with the upstream `Location` and `cache-control: no-store`. Any other upstream status passes through as a plain `404`.

- [ ] **Step 2: Record the route-collision rule**

Append to `web/AGENTS.md`: every top-level page must be a static route, because `app/[slug]/route.ts` owns unmatched single-segment paths. A new page placed under a dynamic segment would be shadowed.

- [ ] **Step 3: Verify the matrix**

```bash
curl -si localhost:3000/demo | head -3        # 302 + Location: https://example.com
curl -s -o /dev/null -w '%{http_code}\n' localhost:3000/nope    # 404
curl -s -o /dev/null -w '%{http_code}\n' localhost:3000/login   # 200 (page, not redirect)
curl -s -o /dev/null -w '%{http_code}\n' localhost:3000/api/links # 401 (BFF, not redirect)
```

- [ ] **Step 4: Commit**

```bash
git add web/app/\[slug\] web/AGENTS.md
git commit -m "feat(web): serve short links from the Next origin"
```

### Task 20: Full verification and cleanup

**Files:**
- Modify: `README.md`
- Modify: `web/.env.example` if a variable changed during implementation

**Interfaces:** none.

- [ ] **Step 1: Run every gate**

```bash
cd api && go build ./... && go vet ./... && gofmt -l .
cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./...
cd web && bun run build && bun run lint && bun run typecheck
```

Expected: no output from `gofmt -l`, all tests pass, build and typecheck clean.

- [ ] **Step 2: Run the detector**

`/home/diyoanggara/.config/opencode/skills/impeccable/scripts/impeccable detect --json web/app web/components`
Expected: `[]`.

- [ ] **Step 3: Walk the manual smoke path**

Signup → banner appears → Create disabled → Resend → open the link from the Go log → banner gone → create a link → edit it → disable it → delete it → dashboard numbers match the list. Repeat at 390px in light and dark.

- [ ] **Step 4: Update the README**

Add the two web env vars, the `bun dev` step, and a note that the browser talks to `/api/*` on the Next origin while server components call Go directly.

- [ ] **Step 5: Commit**

```bash
git add README.md web/.env.example
git commit -m "docs: describe the web app setup"
```
