# Shortie tools, link health, and safety implementation plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the sidebar's placeholder `Documents` block with two real tools, add a Link health report and a Safety reference page, and return abuse reporting to a public page.

**Architecture:** Three additive Go endpoints (`GET /api/blocked-domains`, `GET /api/links/{id}/qr.svg`, `GET /api/link-health`) sit behind the existing session middleware. Four new Next.js server-rendered pages under `app/(app)/dashboard/` read them through `lib/api-server.ts`, with small client islands only where interaction is required. The sidebar and header are re-pointed at the new routes.

**Tech Stack:** Go 1.27 (`net/http` ServeMux, pgx, sqlc), `github.com/skip2/go-qrcode`, Next.js App Router (React 19), shadcn/ui, Tailwind, Bun.

**Spec:** `docs/superpowers/specs/2026-11-29-shortie-tools-link-health-design.md`

## Global Constraints

- Paths carry no version segment: `/api/link-health`, `/api/blocked-domains`, `/api/links/{id}/qr.svg`.
- Every new endpoint requires a session (`httpx.RequireUser`). No endpoint may read another user's link.
- Range vocabulary is exactly `7d | 30d | 90d`, default `7d`; anything else is `400`.
- QR payload is `BASE_URL + "/" + slug` from Go config, never the request host.
- No new environment variable in `web/`.
- Redirect stays `302` + `Cache-Control: no-store`; this plan does not touch it.
- UI copy is English. `DESIGN.md` is normative: one indigo accent, radius 8/12/16/pill, `tabular-nums` on every count/date, no dead nav links, no placeholder metrics.
- New pages live at literal paths under `app/(app)/dashboard/…`; never add a dynamic segment (it would be shadowed by `app/[slug]/route.ts`).
- One conventional commit per task. Gates per task: `gofmt -l .` empty, `go test ./...` green, `bun run typecheck`, `bun run lint`.
- Branch: Task 1 lands on `feat/dashboard-template`, which still holds the uncommitted hand edits. Cut `feat/tools-link-health` from that commit before Task 2, so the dashboard work can be reviewed and pushed on its own.

## Review Focus

These are the inputs the spec implies but no happy-path test would exercise. Each one gets its test in the task named.

1. **An account with zero links.** Link health must return zeros and an empty `items` array (not `null`); the QR page and Safety must render empty states, not blank cards. Test in Task 4 (`TestLinkHealthEmptyUser`), verified in Task 11.
2. **A disabled link that still has an open abuse report.** It must disappear from Link health entirely and be counted in `links_disabled`, because disabling is the owner's answer to the report. Test in Task 4.
3. **A duplicate destination where one member is disabled.** The remaining enabled link must not be flagged. Test in Task 4.
4. **A link created exactly at the window start.** `created_at < from` is strict, so it is not flagged as dead on day zero. Test in Task 4.
5. **A destination that already carries `utm_source`.** The builder must replace the parameter, not append a second one. Verified in Task 9's browser step.

---

### Task 1: Settle the working tree — public report page, clean nav props

The working tree currently holds hand edits that mix wanted and unwanted changes. This task keeps the wanted ones and removes the regression before any new feature lands.

**Files:**
- Delete: `web/app/(app)/dashboard/report/page.tsx`, `web/app/(app)/dashboard/report/report-form.tsx`
- Restore: `web/app/report/page.tsx`, `web/app/report/report-form.tsx`
- Modify: `web/components/app-sidebar.tsx:51-55`
- Modify: `web/components/nav-main.tsx:18-22,29-33`

**Interfaces:**
- Produces: `NavMain({ items })` with no `canCreate` prop; `navSecondary` entry `{ title: "Report abuse", url: "/report" }`.

- [ ] **Step 1: Restore the public page and drop the shell copy**

```bash
git checkout HEAD -- web/app/report
rm -rf "web/app/(app)/dashboard/report"
ls web/app/report
```

Expected: `page.tsx` and `report-form.tsx` exist; the `(app)` copy is gone.

- [ ] **Step 2: Remove the unused prop from NavMain**

In `web/components/nav-main.tsx`, delete `canCreate` from the props type and the destructuring. Keep the quick-row removal the user made; `NavSecondary` already owns Search.

- [ ] **Step 3: Fix the sidebar entry**

In `web/components/app-sidebar.tsx`, change the Report abuse entry to `url: "/report"`. Delete the `canCreate` argument from the `<NavMain … />` call.

- [ ] **Step 4: Verify**

```bash
cd web && bun run typecheck && bun run lint
```

Expected: both exit 0, no unused-variable warning. If `typecheck` complains about `.next/dev/types/validator.ts` referencing a deleted file, stop `next dev`, `rm -rf .next/dev/types`, restart, and re-run.

- [ ] **Step 5: Commit**

```bash
git add -A web/app/report "web/app/(app)/dashboard" web/components/app-sidebar.tsx web/components/nav-main.tsx web/components/links/create-link-dialog.tsx
git commit -m "fix(web): return abuse reporting to a public page"
```

---

### Task 2: Blocked domains endpoint

**Files:**
- Modify: `api/internal/db/queries/abuse.sql`
- Regenerate: `api/internal/db/sqlcgen/*`
- Create: `api/internal/abuse/domains.go`
- Test: `api/internal/abuse/domains_test.go`
- Modify: `api/internal/server/server.go:70-75`

**Interfaces:**
- Produces: `abuse.BlockedDomain{Domain string; Reason string; CreatedAt time.Time}`, `(*abuse.Service).BlockedDomains(ctx context.Context) ([]BlockedDomain, error)`, `abuse.NewDomainsHandler(svc *Service) http.Handler`.
- Consumes: existing `sqlcgen.Queries.ListBlockedDomainsDetailed`.

- [ ] **Step 1: Add the query**

Append to `api/internal/db/queries/abuse.sql`:

```sql
-- name: ListBlockedDomainsDetailed :many
SELECT domain,
       coalesce(reason, '')::text AS reason,
       created_at
FROM blocked_domains
ORDER BY domain
LIMIT sqlc.arg(row_limit);
```

Leave `ListBlockedDomains` untouched: it feeds the in-memory matcher and must not be capped.

- [ ] **Step 2: Regenerate**

```bash
cd api && go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.28.0 generate
```

Expected: `internal/db/sqlcgen/` gains `ListBlockedDomainsDetailed` and its row type.

- [ ] **Step 3: Write the failing tests**

`api/internal/abuse/domains_test.go`, package `abuse_test`:

```go
func TestBlockedDomainsReturnsReasonAndDate(t *testing.T) {
	pool, q := dbtest.Setup(t)
	ctx := context.Background()
	svc := abuse.NewService(q)

	_, err := pool.Exec(ctx, `INSERT INTO blocked_domains (domain, reason) VALUES
		('b.test', 'phishing'), ('a.test', NULL)`)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	got, err := svc.BlockedDomains(ctx)
	if err != nil {
		t.Fatalf("BlockedDomains() error = %v", err)
	}
	if len(got) != 2 || got[0].Domain != "a.test" || got[1].Domain != "b.test" {
		t.Fatalf("domains = %+v, want a.test then b.test", got)
	}
	if got[0].Reason != "" {
		t.Errorf("null reason = %q, want empty", got[0].Reason)
	}
	if got[1].Reason != "phishing" {
		t.Errorf("reason = %q, want phishing", got[1].Reason)
	}
	if got[0].CreatedAt.IsZero() {
		t.Error("created_at is zero")
	}
}

func TestBlockedDomainsHandlerRequiresSession(t *testing.T) {
	_, q := dbtest.Setup(t)
	handler := abuse.NewDomainsHandler(abuse.NewService(q))

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/blocked-domains", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}
```

- [ ] **Step 4: Run to verify failure**

```bash
cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/abuse/ -run 'BlockedDomains' -v
```

Expected: FAIL — `undefined: abuse.NewDomainsHandler`, `svc.BlockedDomains undefined`.

- [ ] **Step 5: Implement**

`api/internal/abuse/domains.go`: `BlockedDomains` calls the query with `RowLimit: 200` and maps rows to the struct. `NewDomainsHandler` returns an `http.ServeMux` with `GET /api/blocked-domains`, reads `httpx.UserFrom(r.Context())`, writes `{"domains":[…]}` as JSON, and on a query error calls the package's existing `writeJSONError(w, http.StatusInternalServerError, "internal", "could not load the blocklist")` from `handler.go`.

- [ ] **Step 6: Run to verify pass**

```bash
cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/abuse/ -v
```

Expected: PASS, including the existing blocklist tests.

- [ ] **Step 7: Wire the route**

In `api/internal/server/server.go`, next to the overview route:

```go
mux.Handle("GET /api/blocked-domains", httpx.RequireUser(d.Auth)(abuse.NewDomainsHandler(d.Abuse)))
```

- [ ] **Step 8: Commit**

```bash
git add api/internal/db api/internal/abuse api/internal/server/server.go
git commit -m "feat(api): expose the blocked domain list with reasons"
```

---

### Task 3: QR SVG endpoint

**Files:**
- Create: `api/internal/links/qr.go`
- Test: `api/internal/links/qr_test.go`
- Modify: `api/internal/links/handler.go:17-29`
- Modify: `api/internal/server/server.go` (links handler call)
- Modify: `api/go.mod`, `api/go.sum`

**Interfaces:**
- Produces: `links.QRPayload(baseURL, slug string) string`; `links.NewHandler(svc *Service, baseURL string) http.Handler`.
- Consumes: existing `(*links.Service).Get(ctx, userID, id int64) (Link, error)`.

- [ ] **Step 1: Add the dependency**

```bash
cd api && go get github.com/skip2/go-qrcode
```

- [ ] **Step 2: Write the failing tests**

`api/internal/links/qr_test.go`:

```go
func TestQRPayloadKeepsSlugCase(t *testing.T) {
	got := links.QRPayload("https://shorte.id/", "QTSHxCF")
	if got != "https://shorte.id/QTSHxCF" {
		t.Fatalf("payload = %q", got)
	}
}

func newQRTestHandler(t *testing.T, q *sqlcgen.Queries, email string) (http.Handler, string) {
	t.Helper()
	authSvc := auth.NewService(q, time.Now)
	_, token, err := authSvc.Signup(context.Background(), email, "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	svc := links.NewService(q, links.NewCache(16, time.Minute), nil)
	return httpx.RequireUser(authSvc)(links.NewHandler(svc, "https://shorte.id")), token
}

func TestQRHandlerServesOwnerSVG(t *testing.T) {
	_, q := dbtest.Setup(t)
	ctx := context.Background()
	handler, token := newQRTestHandler(t, q, "qr-owner@shortie.test")
	user, err := auth.NewService(q, time.Now).UserFromToken(ctx, token)
	if err != nil {
		t.Fatalf("UserFromToken() error = %v", err)
	}
	link, err := q.InsertLink(ctx, sqlcgen.InsertLinkParams{
		UserID: user.ID, Slug: "qr-owner", Destination: "https://example.test/qr",
	})
	if err != nil {
		t.Fatalf("InsertLink() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/links/"+strconv.FormatInt(link.ID, 10)+"/qr.svg", nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", rec.Code, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "image/svg+xml") {
		t.Fatalf("content-type = %q", got)
	}
	if body := rec.Body.String(); !strings.Contains(body, "<svg") || !strings.Contains(body, "<rect") {
		t.Fatalf("body is not an SVG module grid")
	}
}

func TestQRHandlerHidesOtherUsersLink(t *testing.T) {
	// same seeding, but request with a stranger's token; expect 404.
}

func TestQRScaleFallsBack(t *testing.T) {
	// same owner request with "?scale=999"; expect 200.
}
```

Copy the remaining session setup from `internal/analytics/overview_test.go:218-245` if any import differs.

- [ ] **Step 3: Run to verify failure**

```bash
cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/links/ -run QR -v
```

Expected: FAIL — `undefined: links.QRPayload`.

- [ ] **Step 4: Implement `api/internal/links/qr.go`**

- `QRPayload` trims trailing slashes from `baseURL` and joins `"/" + slug`.
- `writeQRSVG(w io.Writer, content string, scale int) error`: `qrcode.New(content, qrcode.Medium)`, read `Bitmap()` (`[][]bool`), add a 4-module quiet zone, emit one `<rect>` per dark module (or one `<path>` of `M x y h1 v1 h-1 z` segments), with `shape-rendering="crispEdges"`. Clamp `scale` to `1..16`, default 6.
- In `handler.go`, add `baseURL string` to `Handler`, change `NewHandler(svc *Service, baseURL string)`, register `mux.HandleFunc("GET /api/links/{id}/qr.svg", h.qr)`.
- `h.qr`: parse `id` with `strconv.ParseInt`, call `h.svc.Get(ctx, user.ID, id)`, map `ErrNotFound` to `404`, then set `Content-Type: image/svg+xml; charset=utf-8` and `Cache-Control: private, max-age=86400`.

- [ ] **Step 5: Run to verify pass**

```bash
cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/links/ -v
```

Expected: PASS.

- [ ] **Step 6: Update the one call site**

`api/internal/server/server.go`: `links.NewHandler(d.Links, d.Config.BaseURL)`. Fix any test that constructs `links.NewHandler`.

- [ ] **Step 7: Commit**

```bash
git add api/internal/links api/internal/server/server.go api/go.mod api/go.sum
git commit -m "feat(api): serve a link QR as SVG"
```

---

### Task 4: Link health data layer

**Files:**
- Modify: `api/internal/db/queries/stats.sql`
- Regenerate: `api/internal/db/sqlcgen/*`
- Create: `api/internal/analytics/link_health.go`
- Test: `api/internal/analytics/link_health_test.go`

**Interfaces:**
- Produces:
  - `analytics.HealthReason` with constants `ReasonReported = "reported"`, `ReasonDuplicate = "duplicate"`, `ReasonNoClicks = "no_clicks"`.
  - `analytics.HealthItem{ID int64; Slug, Title, Destination string; Clicks int64; LastClickedAt *time.Time; Reasons []string; DuplicateSlugs []string}`.
  - `analytics.LinkHealth{Range string; From, To time.Time; LinksTotal, LinksActive, LinksDisabled, HumanClicks, BotClicks int64; Items []HealthItem; ItemsTruncated bool}`.
  - `analytics.NewLinkHealthService(q *sqlcgen.Queries) *LinkHealthService` and `(*LinkHealthService).Health(ctx context.Context, userID int64, from, to time.Time) (LinkHealth, error)`.
- Consumes: `OverviewTotals`, `OverviewRange`, and the three new queries.

- [ ] **Step 1: Add the queries to `stats.sql`**

```sql
-- name: LinkHealthClicks :many
SELECT l.id, l.slug, coalesce(l.title, '')::text AS title, l.destination, l.created_at,
       count(c.id) FILTER (
           WHERE c.is_bot = false
             AND c.clicked_at >= sqlc.arg(from_at)
             AND c.clicked_at < sqlc.arg(to_at)
       )::bigint AS clicks,
       max(c.clicked_at) FILTER (WHERE c.is_bot = false) AS last_clicked_at
FROM links l
LEFT JOIN clicks c ON c.link_id = l.id
WHERE l.user_id = sqlc.arg(owner_id)
  AND l.disabled_at IS NULL
GROUP BY l.id
ORDER BY l.slug;

-- name: LinkHealthOpenReports :many
SELECT r.link_id, count(*)::bigint AS reports
FROM link_reports r
JOIN links l ON l.id = r.link_id
WHERE l.user_id = sqlc.arg(owner_id)
  AND r.resolved_at IS NULL
GROUP BY r.link_id;

-- name: LinkHealthDuplicateDestinations :many
SELECT destination, array_agg(slug ORDER BY slug)::text[] AS slugs
FROM links
WHERE user_id = sqlc.arg(owner_id)
  AND disabled_at IS NULL
GROUP BY destination
HAVING count(*) > 1;
```

The click join is deliberately unbounded so `last_clicked_at` is all-time; the range lives in the `FILTER`.

- [ ] **Step 2: Regenerate**

```bash
cd api && go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.28.0 generate
```

- [ ] **Step 3: Write the failing tests**

`api/internal/analytics/link_health_test.go`, package `analytics_test`. Reuse `seedLink` and `insertDeviceClick` from `overview_test.go` (same package). To control `created_at`, insert then `UPDATE links SET created_at = $2 WHERE id = $1`.

```go
func TestLinkHealthFlagsOldLinkWithNoClicks(t *testing.T)      // created 10d ago, no clicks, window 7d -> reasons ["no_clicks"]
func TestLinkHealthIgnoresNewLinkWithNoClicks(t *testing.T)    // created inside the window -> absent from items
func TestLinkHealthBoundaryCreatedAtFrom(t *testing.T)         // created_at == from -> absent (strict <)
func TestLinkHealthFlagsReportedLink(t *testing.T)             // unresolved report -> "reported"; resolved report -> not flagged
func TestLinkHealthFlagsDuplicateDestinations(t *testing.T)    // two enabled links, same destination -> both flagged, each lists the other slug
func TestLinkHealthDuplicateIgnoresDisabledTwin(t *testing.T)  // one disabled -> enabled one absent
func TestLinkHealthSkipsDisabledLinks(t *testing.T)            // disabled + open report -> absent, LinksDisabled == 1
func TestLinkHealthEmptyUser(t *testing.T)                     // zeros, Items non-nil and len 0, ItemsTruncated false
```

Each test calls `analytics.NewLinkHealthService(q).Health(ctx, userID, from, to)` with an explicit UTC window (never `time.Now()`), so the assertions are deterministic. Convention for every case: `to := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)`, `from := to.Add(-7 * 24 * time.Hour)`, and `created_at` moved with `UPDATE links SET created_at = $2 WHERE id = $1`.

- [ ] **Step 4: Run to verify failure**

```bash
cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/analytics/ -run LinkHealth -v
```

Expected: FAIL — `undefined: analytics.NewLinkHealthService`.

- [ ] **Step 5: Implement `link_health.go`**

Order of work inside `Health`: run the five queries, build `reportsByLink map[int64]int64` and `duplicatesByDestination map[string][]string`, then for each row append reasons in this fixed order — `reported` when the map has a positive count, `duplicate` when its destination group has more than one slug (and set `DuplicateSlugs` to the group minus its own slug), `no_clicks` when `Clicks == 0 && CreatedAt.Before(from)`. Drop rows with no reasons. Sort with a rank map (`reported` 0, `duplicate` 1, `no_clicks` 2), then `LastClickedAt` ascending with `nil` first, then slug. Cap at 100 and set `ItemsTruncated` when trimmed. `Range` stays empty here; the handler owns the label.

- [ ] **Step 6: Run to verify pass**

```bash
cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/analytics/ -v
```

Expected: PASS, including the existing overview and stats tests.

- [ ] **Step 7: Commit**

```bash
git add api/internal/db api/internal/analytics/link_health.go api/internal/analytics/link_health_test.go
git commit -m "feat(api): compute the link health report"
```

---

### Task 5: Link health endpoint

**Files:**
- Modify: `api/internal/analytics/link_health.go` (append the handler)
- Modify: `api/internal/analytics/link_health_test.go`
- Modify: `api/internal/server/server.go`

**Interfaces:**
- Produces: `analytics.NewLinkHealthHandler(svc *LinkHealthService, now func() time.Time) http.Handler`.
- Consumes: `parseOverviewRange` (same package), `httpx.UserFrom`.

- [ ] **Step 1: Write the failing handler test**

```go
func TestLinkHealthHandlerStatuses(t *testing.T) {
	// Setup, Signup, one old link with no clicks.
	// handler := httpx.RequireUser(authSvc)(analytics.NewLinkHealthHandler(
	//     analytics.NewLinkHealthService(q), func() time.Time { return fixed }))
	// anon            -> 401
	// ?range=1y       -> 400
	// ?range=7d       -> 200, body.range == "7d", len(body.items) == 1,
	//                    body.items[0].reasons == ["no_clicks"]
}
```

- [ ] **Step 2: Run to verify failure**

```bash
cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/analytics/ -run LinkHealthHandler -v
```

Expected: FAIL — `undefined: analytics.NewLinkHealthHandler`.

- [ ] **Step 3: Implement the handler**

`GET /api/link-health`: read the session user, `parseOverviewRange`, `to := h.now().UTC()`, `from := to.Add(-window)`, call `Health`, set `Range` to the parsed label, write JSON. Mirror `overview_handler.go`'s error shape (`{"error":{"code":"invalid_range",…}}`).

- [ ] **Step 4: Run to verify pass**

```bash
cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/analytics/ -v
```

- [ ] **Step 5: Wire and commit**

`Deps` carries services, not raw queries, so add the service the same way as `Overview`:

1. `internal/server/server.go` — add `LinkHealth *analytics.LinkHealthService` to `Deps`, and next to the overview route:
   ```go
   linkHealthHandler := httpx.RequireUser(d.Auth)(analytics.NewLinkHealthHandler(d.LinkHealth, time.Now))
   mux.Handle("GET /api/link-health", linkHealthHandler)
   ```
2. `cmd/shortie/main.go` — add `LinkHealth: analytics.NewLinkHealthService(q),` to the `server.Deps{…}` literal.

```bash
git add api/internal/analytics api/internal/server/server.go
git commit -m "feat(api): serve the link health report"
```

---

### Task 6: Safety page

**Files:**
- Modify: `web/lib/api-server.ts`
- Create: `web/app/(app)/dashboard/safety/page.tsx`

**Interfaces:**
- Produces: `export type BlockedDomain = { domain: string; reason: string; created_at: string }`; `getBlockedDomains(cookie: string | null): Promise<BlockedDomain[]>`.
- Consumes: `requireSession`, `sessionCookieHeader`, `goFetch`, `Card`, `Table`.

- [ ] **Step 1: Add the type and fetch**

In `lib/api-server.ts`: the type above, plus

```ts
export async function getBlockedDomains(cookie: string | null): Promise<BlockedDomain[]> {
  const res = await goFetch("/api/blocked-domains", { cookie })
  if (!res.ok) throw new Error("could not load the blocklist")
  return ((await res.json()) as { domains: BlockedDomain[] }).domains
}
```

- [ ] **Step 2: Build the page**

Server component: `await requireSession()` with no binding (the shell contract; the page needs no user field), `const cookie = await sessionCookieHeader()`, `const domains = await getBlockedDomains(cookie).catch(() => [])`.

Render: a `Card` explainer ("A blocked domain also blocks its subdomains. Links already stored are not rewritten; they simply cannot be created again."), then a `Table` with `Domain`, `Reason` (fallback `—`), `Added` (`new Date(created_at).toLocaleDateString("en-US", { timeZone: "UTC" })`, `tabular-nums`). Empty state: **"No domains are blocked."**

- [ ] **Step 3: Verify**

```bash
cd web && bun run typecheck && bun run lint
```

Then load `http://localhost:3000/dashboard/safety` with a session; expect the table, and after `psql` inserts one row, expect it ordered by domain.

- [ ] **Step 4: Commit**

```bash
git add web/lib/api-server.ts "web/app/(app)/dashboard/safety"
git commit -m "feat(web): show the blocked domain list"
```

---

### Task 7: Link health page

**Files:**
- Modify: `web/lib/api-server.ts`
- Create: `web/app/(app)/dashboard/link-health/page.tsx`
- Create: `web/app/(app)/dashboard/link-health/health-table.tsx`

**Interfaces:**
- Produces: `export type HealthReason = "reported" | "duplicate" | "no_clicks"`; `export type HealthItem = { id: number; slug: string; title: string; destination: string; clicks: number; last_clicked_at: string | null; reasons: HealthReason[]; duplicate_slugs: string[] }`; `export type LinkHealth = { range: OverviewRange; from: string; to: string; links_total: number; links_active: number; links_disabled: number; human_clicks: number; bot_clicks: number; items: HealthItem[]; items_truncated: boolean }`; `getLinkHealth(range, cookie): Promise<LinkHealth>`.
- Consumes: `updateLink` from `lib/api-client.ts`, `useRouter`.

- [ ] **Step 1: Add the types and fetch**

Mirror the JSON in the spec exactly; the fetch is `/api/link-health?range=${range}`.

- [ ] **Step 2: Build the server page**

`searchParams: Promise<{ range?: string }>`, `await requireSession()` with no binding, validate the range against `["7d","30d","90d"]` (same helper as the dashboard), fetch, pass `data` and `range` to `<HealthTable />`.

- [ ] **Step 3: Build the client table**

`"use client"`. Four stat cards (`Clicks`, `Bots`, `Links checked`, `Needs attention`) with `tabular-nums`; the **Links checked** card footer reads `{links_disabled} disabled, excluded`, so the exclusion is visible. Then a `ToggleGroup` (`7d/30d/90d`) that `router.push`es `?range=` with `scroll: false`. Table columns: Link (`/slug` mono + title), Reason (one `Badge` per reason, neutral chrome), Clicks, Last click (`—` when null), Action. `Disable` calls `updateLink(item.id, { disabled: true })`, shows a toast, then `router.refresh()`. Empty state and the `items_truncated` note as specified. Below `md`, render stacked rows instead of a table.

- [ ] **Step 4: Verify**

```bash
cd web && bun run typecheck && bun run lint && bun run build
```

Browser: `/dashboard/link-health?range=7d` shows the seeded flagged link; `Disable` removes it after refresh; `?range=90d` changes the numbers.

- [ ] **Step 5: Commit**

```bash
git add web/lib/api-server.ts "web/app/(app)/dashboard/link-health"
git commit -m "feat(web): add the link health report page"
```

---

### Task 8: QR codes page

**Files:**
- Modify: `web/lib/upstream.ts:22-23`
- Create: `web/app/(app)/dashboard/qr-codes/page.tsx`
- Create: `web/app/(app)/dashboard/qr-codes/qr-grid.tsx`

**Interfaces:**
- Produces: `QrGrid({ links }: { links: Link[] })`; BFF allowance for `/api/links/{id}/qr.svg`.
- Consumes: `getAllLinks` from `lib/api-server.ts`.

- [ ] **Step 1: Allow the path through the BFF**

```ts
const linkQR = z.string().regex(/^\/api\/links\/[0-9]+\/qr\.svg$/)
// isAllowedPath: return … || linkQR.safeParse(path).success
```

- [ ] **Step 2: Build the server page**

`requireSession`, `getAllLinks(cookie).catch(() => [])`, filter `!link.disabled`, render `<QrGrid links={enabled} />` plus the one-line note: "Disabled links are hidden; their redirect is off."

- [ ] **Step 3: Build the grid**

`"use client"`. A text input filters by slug, title, or destination (case-insensitive). Each card: `<img src={`/api/links/${link.id}/qr.svg?scale=6`} alt={`QR code for /${link.slug}`} />`, `/slug` in mono, truncated destination, `<a href={`/api/links/${link.id}/qr.svg?scale=10`} download={`${link.slug}.svg`}>Download SVG</a>`, and a copy button using `navigator.clipboard.writeText(`${window.location.origin}/${link.slug}`)`. Empty state: **"Create a link to get its QR code."**

- [ ] **Step 4: Verify**

```bash
cd web && bun run typecheck && bun run lint
curl -s -o /dev/null -w '%{http_code} %{content_type}\n' -b /tmp/opencode/jar2b.txt 'http://localhost:3000/api/links/1/qr.svg'
```

Expected: `200 image/svg+xml; charset=utf-8`, and the browser shows a scannable code.

- [ ] **Step 5: Commit**

```bash
git add web/lib/upstream.ts "web/app/(app)/dashboard/qr-codes"
git commit -m "feat(web): add the QR codes page"
```

---

### Task 9: UTM builder page

**Files:**
- Create: `web/app/(app)/dashboard/utm-builder/page.tsx`
- Create: `web/app/(app)/dashboard/utm-builder/utm-form.tsx`
- Modify: `web/components/links/create-link-dialog.tsx`

**Interfaces:**
- Produces: `CreateLinkDialog` accepts `initialDestination?: string`; `UtmForm({ canCreate }: { canCreate: boolean })`.
- Consumes: `CreateLinkDialog`, `Button`, `Input`, `Label`, `Card`.

- [ ] **Step 1: Extend the dialog**

Add `initialDestination?: string` to the props and `defaultValue={initialDestination}` on the destination `Input`. Do not change any existing call site.

- [ ] **Step 2: Build the form**

`"use client"`. Fields: destination (required), `utm_source`, `utm_medium`, `utm_campaign`, `utm_term`, `utm_content`. Compose with `new URL(destination)` + `searchParams.set(...)` for each non-empty field, so an existing `utm_source` is replaced and non-UTM params survive. Invalid URL → inline error, buttons disabled. Preview in a mono `break-all` block. Buttons: **Copy URL** and **Create link** (opens `CreateLinkDialog` with `initialDestination={composed}`).

- [ ] **Step 3: Build the page**

Server component with `requireSession`; renders the intro copy and `<UtmForm canCreate={user.email_verified} />`.

- [ ] **Step 4: Verify in the browser**

Enter `https://example.com/x?utm_source=old&ref=a`, set source `newsletter`, medium `email`. Expect the preview to contain `utm_source=newsletter` exactly once and `ref=a` preserved. Open **Create link** and confirm the destination field is prefilled.

- [ ] **Step 5: Commit**

```bash
git add "web/app/(app)/dashboard/utm-builder" web/components/links/create-link-dialog.tsx
git commit -m "feat(web): add the UTM builder"
```

---

### Task 10: Sidebar and header

**Files:**
- Rename: `web/components/nav-documents.tsx` → `web/components/nav-tools.tsx`
- Modify: `web/components/app-sidebar.tsx`
- Modify: `web/components/site-header.tsx`
- Modify: `web/lib/upstream.ts` (two literal paths)

**Interfaces:**
- Produces: `NavTools({ items })` rendering a `SidebarGroup` labelled **Tools**, with no per-item dropdown and no trailing `More` item.

- [ ] **Step 1: Rename and simplify**

```bash
git mv web/components/nav-documents.tsx web/components/nav-tools.tsx
```

Inside: rename the export to `NavTools`, change the label to `Tools`, delete the `DropdownMenu` block and the trailing `More` `SidebarMenuItem`, and drop the now-unused imports (`MoreHorizontalIcon`, `FolderIcon`, `ShareIcon`, `Trash2Icon`, `useSidebar`, the dropdown primitives).

- [ ] **Step 2: Repoint the sidebar**

`navMain` becomes five items in this order: Dashboard `/dashboard`, Links `/dashboard/links`, Analytics `/dashboard/analytics`, Link health `/dashboard/link-health` (`ActivityIcon`), Safety `/dashboard/safety` (`ShieldCheckIcon`).

`tools` becomes: QR codes `/dashboard/qr-codes` (`QrCodeIcon`), UTM builder `/dashboard/utm-builder` (`TagIcon`).

`navSecondary` stays Settings, Get Help (`#`, the one documented deviation), Report abuse `/report`, Search.

- [ ] **Step 3: Add header titles**

`site-header.tsx` `titles` gains `"/dashboard/link-health": "Link health"`, `"/dashboard/safety": "Safety"`, `"/dashboard/qr-codes": "QR codes"`, `"/dashboard/utm-builder": "UTM builder"`.

- [ ] **Step 4: Complete the BFF allowlist**

Add `/api/link-health` and `/api/blocked-domains` to `literalPaths`. The pages fetch these server-side, so this is forward-looking: it keeps the browser able to reach them later, per the spec. Comment that.

- [ ] **Step 5: Verify**

```bash
cd web && bun run typecheck && bun run lint && bun run build
grep -rn 'href="#"' app components || true
```

Expected: build green; the only `#` left is Get Help (and the `url: "#"` data entry that feeds it).

- [ ] **Step 6: Commit**

```bash
git add web/components/nav-tools.tsx web/components/app-sidebar.tsx web/components/site-header.tsx web/lib/upstream.ts
git commit -m "feat(web): replace the documents block with tools and the new pages"
```

---

### Task 11: Full verification

**Files:** none unless a gate fails.

- [ ] **Step 1: Go gates**

```bash
cd api && gofmt -l . && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./...
```

Expected: `gofmt` prints nothing; every package `ok`.

- [ ] **Step 2: Web gates**

```bash
cd web && bun run typecheck && bun run lint && bun run build
```

Expected: all exit 0; only the known Google Sans Flex fallback warning.

- [ ] **Step 3: Design gate**

```bash
cd web && /home/diyoanggara/.config/opencode/skills/impeccable/scripts/impeccable detect --json app components
```

Expected: `[]`.

- [ ] **Step 4: Browser sweep**

For `/dashboard/link-health`, `/dashboard/safety`, `/dashboard/qr-codes`, `/dashboard/utm-builder`, and `/report`:

- 1280 and 390 px, light and dark (`localStorage.theme` + reload; `next-themes` re-adds `dark` otherwise).
- `document.documentElement.scrollWidth === clientWidth` on every page.
- Link health with a zero-link account: four zero cards, **"Nothing needs attention in this range."**
- QR page with zero links: **"Create a link to get its QR code."**
- Safety with zero rows: **"No domains are blocked."**
- `/report` reachable without a session (fresh incognito), and the nav entry from the shell points at it.
- One flagged link: `Disable` removes the row and the count drops by one.

- [ ] **Step 5: Commit any fixes**

```bash
git add -A
git commit -m "fix(web): close the gaps found in the verification sweep"
```

If nothing changed, skip this step.
