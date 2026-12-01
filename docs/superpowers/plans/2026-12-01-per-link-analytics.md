# Per-link Analytics Page Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the `/dashboard/analytics` placeholder with a per-link report: referrers, countries, devices, and clicks over 7d/30d/90d.

**Architecture:** The Go stats endpoint gains `90d`, returns its own window bounds, and fills every UTC day in the window. A server component reads `?link=&range=`, resolves the selected link, and renders the report; a client control writes both parameters to the URL.

**Tech Stack:** Go 1.27, pgx/sqlc, `net/http`; Next.js 16 App Router, React 19, recharts via `components/ui/chart.tsx`, Base UI select and toggle group.

**Spec:** `docs/superpowers/specs/2026-12-01-per-link-analytics-design.md`

## Global Constraints

- UI copy is English. Conversation language does not leak into the app.
- One accent: electric indigo for the active nav item, the active range control, and chart series 1. Nothing else.
- Radius: 8px inline nav, 12px controls, 16px cards, pill for badges.
- `tabular-nums` on every metric, count, and timestamp.
- KPI cards carry `bg-linear-to-t from-primary/5 to-card` (`DESIGN.md:267`).
- No new dependency.
- Paths stay unversioned (`/api/...`).
- Do not invent metrics. Every number on the page comes from the payload.

## Review Focus

- **User has links, none clicked in range.** The default-link chain must fall through `overview.top_links[0]` (empty here) to the newest link, and the page must render a flat report instead of a 404 or an empty screen.
- **Window arithmetic.** `7d` must yield 7 buckets that end on the current UTC day, not 8 and not 6. A bucket count that disagrees with `total` makes the chart lie.
- **`Intl.DisplayNames` on a sentinel.** `.of("unknown")` throws `RangeError`, so a naive lookup crashes the whole page on a click with no country.
- **Range change losing the link.** Changing the range must not silently re-pick the busiest link for the new window.
- **404 for a link the user does not own.** The page must show the error card, never a zeroed report.

---

### Task 1: Serve 90 days, with a window and dense days

**Files:**
- Modify: `api/internal/analytics/stats.go` (`StatsResult`, `Stats`, `parseRange`, the 400 body, new `fillDayCounts`)
- Modify: `api/internal/analytics/overview_handler.go:75-77` (comment only)
- Test: `api/internal/analytics/stats_test.go`
- Modify: `docs/superpowers/plans/2026-11-28-shortie-web-foundation.md:257`

**Interfaces:**
- Produces: `StatsResult.From time.Time` (json `from`), `StatsResult.To time.Time` (json `to`), `ClicksByDay []DayCount` guaranteed dense.
- Produces: `parseRange` accepts `""`, `7d`, `30d`, `90d`; anything else is an error.
- Consumes: existing `DayCount{Day string; Clicks int64}` and `sqlcgen.ClicksPerDayRow`.

- [ ] **Step 1: Write the failing tests**

Append to `api/internal/analytics/stats_test.go`:

```go
func TestStatsDenseDaysCoverTheWindow(t *testing.T) {
	pool, q := dbtest.Setup(t)
	_, linkID := seedLink(t, q, "dense")
	insertClick(t, pool, linkID, time.Date(2026, 11, 18, 9, 0, 0, 0, time.UTC), "ID", false)

	from := time.Date(2026, 11, 17, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	got, err := analytics.NewStatsService(q).Stats(context.Background(), linkID, from, to)
	if err != nil {
		t.Fatalf("Stats() error = %v", err)
	}
	if len(got.ClicksByDay) != 3 {
		t.Fatalf("buckets = %d, want 3: %+v", len(got.ClicksByDay), got.ClicksByDay)
	}
	if got.ClicksByDay[0].Day != "2026-11-17" || got.ClicksByDay[0].Clicks != 0 {
		t.Fatalf("first bucket = %+v, want 2026-11-17 zero-filled", got.ClicksByDay[0])
	}
	if got.ClicksByDay[1].Clicks != 1 || got.ClicksByDay[2].Clicks != 0 {
		t.Fatalf("buckets = %+v, want [0 1 0]", got.ClicksByDay)
	}
	if !got.From.Equal(from) || !got.To.Equal(to) {
		t.Fatalf("window = %v..%v, want %v..%v", got.From, got.To, from, to)
	}
}

func TestStatsHandlerAccepts90d(t *testing.T) {
	pool, q := dbtest.Setup(t)
	ctx := context.Background()
	authSvc := auth.NewService(q, time.Now)
	_, token, err := authSvc.Signup(ctx, "stats90@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	user, err := authSvc.UserFromToken(ctx, token)
	if err != nil {
		t.Fatalf("UserFromToken() error = %v", err)
	}
	linkSvc := links.NewService(q, links.NewCache(16, time.Minute), nil)
	link, err := linkSvc.Create(ctx, user.ID, links.CreateInput{Destination: "https://example.test/90d"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	insertClick(t, pool, link.ID, time.Now().UTC().AddDate(0, 0, -80), "ID", false)

	h := httpx.RequireUser(authSvc)(analytics.NewHandler(analytics.NewStatsService(q), linkSvc))
	path := "/api/links/" + strconv.FormatInt(link.ID, 10) + "/stats"

	for _, tc := range []struct {
		range string
		want  int
	}{{"90d", 1}, {"30d", 0}} {
		req := httptest.NewRequest(http.MethodGet, path+"?range="+tc.range, nil)
		req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d: %s", tc.range, rec.Code, rec.Body)
		}
		var body struct {
			Total       int64  `json:"total"`
			From        string `json:"from"`
			To          string `json:"to"`
			ClicksByDay []struct {
				Day string `json:"day"`
			} `json:"clicks_by_day"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("%s decode: %v", tc.range, err)
		}
		if body.Total != int64(tc.want) {
			t.Fatalf("%s total = %d, want %d", tc.range, body.Total, tc.want)
		}
		if body.From == "" || body.To == "" {
			t.Fatalf("%s payload has no window: %s", tc.range, rec.Body)
		}
	}
}

func TestStatsHandlerRejectsUnknownRange(t *testing.T) {
	_, q := dbtest.Setup(t)
	ctx := context.Background()
	authSvc := auth.NewService(q, time.Now)
	_, token, err := authSvc.Signup(ctx, "statsrange@shortie.test", "rahasia12345")
	if err != nil {
		t.Fatalf("Signup() error = %v", err)
	}
	user, err := authSvc.UserFromToken(ctx, token)
	if err != nil {
		t.Fatalf("UserFromToken() error = %v", err)
	}
	linkSvc := links.NewService(q, links.NewCache(16, time.Minute), nil)
	link, err := linkSvc.Create(ctx, user.ID, links.CreateInput{Destination: "https://example.test/range"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	h := httpx.RequireUser(authSvc)(analytics.NewHandler(analytics.NewStatsService(q), linkSvc))
	req := httptest.NewRequest(http.MethodGet,
		"/api/links/"+strconv.FormatInt(link.ID, 10)+"/stats?range=1y", nil)
	req.AddCookie(&http.Cookie{Name: auth.SessionCookieName, Value: token})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "7d, 30d or 90d") {
		t.Fatalf("body = %s, want the new range message", rec.Body)
	}
}
```

Add `encoding/json` and `strings` to that file's imports.

- [ ] **Step 2: Run the tests and watch them fail**

Run: `cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/analytics -run 'TestStatsDenseDays|TestStatsHandlerAccepts90d|TestStatsHandlerRejectsUnknownRange' -v`

Expected: FAIL — `got.From` undefined, `undefined: json` until imports land, and `90d` answered with 400.

- [ ] **Step 3: Implement the window, dense days, and the 90d case**

In `stats.go`:

- Add `From time.Time \`json:"from"\`` and `To time.Time \`json:"to"\`` to `StatsResult`, and set them in `Stats` from the `from`/`to` arguments after `.UTC()`.
- Replace the `out.ClicksByDay` loop with `out.ClicksByDay = fillDayCounts(from, to, perDay)`.
- Add `fillDayCounts(from, to time.Time, rows []sqlcgen.ClicksPerDayRow) []DayCount`, copying the span rule from `overview.go:126-146`: `span := int(to.Sub(from)/(24*time.Hour))`, floor at 1, pull `end` back one nanosecond when `to` is exactly midnight, start at `end.Truncate(24h).AddDate(0,0,-(span-1))`, then emit one `DayCount` per day from a `map[string]int64`.
- In `parseRange`, add `case "90d": return 90 * 24 * time.Hour, nil`.
- Change the handler's 400 body to `range must be 7d, 30d or 90d`.

- [ ] **Step 4: Rewrite the stale comment and supersede the old instruction**

In `overview_handler.go:75-77`, replace the comment above `parseOverviewRange` with: both range parsers now accept 7d, 30d and 90d, and differ only in that this one also returns the canonical label.

At `docs/superpowers/plans/2026-11-28-shortie-web-foundation.md:257`, append to the sentence that forbids extending `parseRange`: `(superseded 2026-12-01: the per-link stats endpoint now accepts 90d; see docs/superpowers/specs/2026-12-01-per-link-analytics-design.md)`.

- [ ] **Step 5: Run the package and the whole suite**

Run: `cd api && gofmt -l . && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./...`

Expected: `gofmt` prints nothing; every package `ok`.

- [ ] **Step 6: Commit**

```bash
git add api/internal/analytics docs/superpowers/plans/2026-11-28-shortie-web-foundation.md
git commit -m "feat(api): serve 90 days of per-link stats with a dense window"
```

---

### Task 2: Read the stats payload from the server

**Files:**
- Modify: `web/lib/api-server.ts`
- Modify: `web/components/dashboard/device-pie-chart.tsx:23`
- Create: `web/lib/countries.ts`

**Interfaces:**
- Produces: `type NamedCount = { name: string; clicks: number }`, `type LinkStats`, and `getLinkStats(id: number, range: OverviewRange, cookie: string | null): Promise<LinkStats>`.
- Produces: `export const deviceLabels: Record<string, string>` in `device-pie-chart.tsx`.
- Produces: `countryName(code: string): string`.

- [ ] **Step 1: Add the stats reader**

In `api-server.ts`, below `getLinkHealth`:

```ts
export type LinkStats = {
  from: string
  to: string
  total: number
  bots: number
  clicks_by_day: { day: string; clicks: number }[]
  top_referrers: { name: string; clicks: number }[]
  countries: { name: string; clicks: number }[]
  devices: { name: string; clicks: number }[]
}

export async function getLinkStats(
  id: number,
  range: OverviewRange,
  cookie: string | null,
): Promise<LinkStats> {
  const res = await goFetch(`/api/links/${id}/stats?range=${range}`, { cookie })
  if (!res.ok) throw new Error("could not load the link stats")
  return (await res.json()) as LinkStats
}
```

- [ ] **Step 2: Export the device labels**

Change `const deviceLabels` to `export const deviceLabels` in `device-pie-chart.tsx` so the analytics page reuses one map. No other change in that file.

- [ ] **Step 3: Add the country namer**

Create `web/lib/countries.ts`:

```ts
// Intl.DisplayNames throws RangeError on a structurally invalid region such as
// "unknown" or Tor's "T1", so every lookup falls back to the same word.
const regions = new Intl.DisplayNames(["en"], { type: "region" })

export function countryName(code: string): string {
  if (!/^[A-Za-z]{2}$/.test(code)) return "Unknown"
  try {
    return regions.of(code.toUpperCase()) ?? "Unknown"
  } catch {
    return "Unknown"
  }
}
```

- [ ] **Step 4: Check it compiles**

Run: `cd web && bun run typecheck && bun run lint`

Expected: both clean.

- [ ] **Step 5: Commit**

```bash
git add web/lib/api-server.ts web/lib/countries.ts web/components/dashboard/device-pie-chart.tsx
git commit -m "feat(web): read per-link stats and name countries"
```

---

### Task 3: Page shell, header, controls, KPIs, chart

**Files:**
- Modify: `web/app/(app)/dashboard/analytics/page.tsx`
- Create: `web/app/(app)/dashboard/analytics/analytics-controls.tsx`
- Create: `web/app/(app)/dashboard/analytics/clicks-chart.tsx`

**Interfaces:**
- Consumes: `getLinkStats`, `getOverview`, `getAllLinks`, `LinkStats`, `OverviewRange` from `@/lib/api-server`.
- Produces: `<AnalyticsControls links={Link[]} selectedId={number} range={OverviewRange} />`, a client component that pushes `/dashboard/analytics?link=<id>&range=<r>`.
- Produces: `<ClicksChart data={LinkStats["clicks_by_day"]} label={string} />`.

- [ ] **Step 1: Write the controls**

`analytics-controls.tsx` is `"use client"`. Copy the range markup from `health-table.tsx:165-198` (ToggleGroup at `sm`, Select below, `rangeLabel` map with `90d: "Last 3 months"`, `aria-label="Select a range"`). Add a link `Select` with `aria-label="Select a link"` whose items come from `links`, labelled `title || slug`, with a trailing ` (disabled)` suffix when `link.disabled`. Both controls navigate with:

```tsx
function go(nextLink: number, nextRange: OverviewRange) {
  router.push(`/dashboard/analytics?link=${nextLink}&range=${nextRange}`, { scroll: false })
}
```

So a range change always carries the currently selected link id.

- [ ] **Step 2: Write the chart**

`clicks-chart.tsx` is `"use client"`. Reuse `ChartContainer` with a one-series `chartConfig`, an `AreaChart` over `data`, `CartesianGrid vertical={false}`, `XAxis dataKey="day"` with `tickFormatter={dayLabel}` and `minTickGap={24}`, `tickLine={false}`, `axisLine={false}`, a `ChartTooltip`, and a fill using `var(--color-desktop)`. `dayLabel` formats `YYYY-MM-DD` as a short month/day in UTC; copy it from `components/data-table.tsx:796`. Wrap the container in `role="img"` with an `aria-label` prop, because `accessibilityLayer` alone does not give it a name.

- [ ] **Step 3: Write the page**

`page.tsx` stays a server component with `export const metadata = { title: "Analytics" }`:

1. Parse `searchParams` for `link` (integer, else undefined) and `range` (one of `7d`/`30d`/`90d`, else `7d`).
2. `await requireSession()`, `const cookie = await sessionCookieHeader()`.
3. `const links = await getAllLinks(cookie)`. If empty, return the "No links yet" card with a `Button` linking to `/dashboard`.
4. Resolve the link: the one matching `link`, else `(await getOverview(range, cookie)).top_links[0]?.id`, else `links[0].id`. Wrap the overview call in `.catch(() => null)`, since it is only a default hint.
5. `const stats = await getLinkStats(selected.id, range, cookie).catch(() => null)`. On null, return the "Could not load the report" card, same copy as `link-health`.
6. Render: header block (title `selected.title || selected.slug`, slug, `Disabled` badge when `selected.disabled`, destination on one truncated line with `title`), `<AnalyticsControls>`, three KPI cards (`human clicks`, `bot clicks`, `per day` = `total / clicks_by_day.length` to one decimal), then `<ClicksChart>`.

KPI grid classes: `grid grid-cols-1 gap-4 px-4 sm:grid-cols-2 lg:grid-cols-3 lg:px-6` plus the shared `*:data-[slot=card]:bg-linear-to-t *:data-[slot=card]:from-primary/5 *:data-[slot=card]:to-card *:data-[slot=card]:shadow-xs` from `health-table.tsx:135`.

- [ ] **Step 4: Check it compiles and renders**

Run: `cd web && bun run typecheck && bun run lint && bun run build`

Expected: clean, and the build lists `/dashboard/analytics` as a dynamic route.

- [ ] **Step 5: Commit**

```bash
git add "web/app/(app)/dashboard/analytics"
git commit -m "feat(web): add the per-link analytics report"
```

---

### Task 4: Breakdown panels and the empty states

> **Superseded (2026-12-01):** the ranked-list-with-neutral-bar design below was
> replaced at the user's request by shadcn charts: a horizontal bar for referrer,
> a donut for country, and a radial ring for device, with the count in a ranked
> legend. The file is now `breakdowns.tsx`; spec decision 7 carries the contract.
> The empty-state behaviour described here still holds.

**Files:**
- Create: `web/app/(app)/dashboard/analytics/breakdown-panel.tsx`
- Modify: `web/app/(app)/dashboard/analytics/page.tsx`

**Interfaces:**
- Consumes: `countryName`, `deviceLabels`.
- Produces: `<BreakdownPanel title={string} rows={NamedCount[]} renderName={(name: string) => string} />`.

- [ ] **Step 1: Write the panel**

`breakdown-panel.tsx` is a plain component (no `"use client"`): a `Card` with `CardHeader`/`CardTitle`, then for each row a flex line with the name, a decorative bar, and the count. The bar is `<span aria-hidden className="bg-foreground/10" style={{ width: `${(row.clicks / max) * 100}%` }} />` inside a `h-1.5 flex-1 rounded-full` track. Counts use `tabular-nums` and `Intl.NumberFormat("en-US")`. When `rows.length === 0`, render `No clicks in this range.` in `text-muted-foreground text-sm`. Panels never pad to five rows.

- [ ] **Step 2: Render the three panels**

In `page.tsx`, below the chart:

```tsx
<div className="grid grid-cols-1 gap-4 px-4 lg:grid-cols-3 lg:px-6">
  <BreakdownPanel title="Referrer" rows={stats.top_referrers} renderName={(n) => (n === "direct" ? "Direct" : n)} />
  <BreakdownPanel title="Country" rows={stats.countries} renderName={countryName} />
  <BreakdownPanel title="Device" rows={stats.devices} renderName={(n) => deviceLabels[n] ?? n} />
</div>
```

- [ ] **Step 3: Verify the report renders**

Run: `cd web && bun run typecheck && bun run lint && bun run build`

Then, with the dev server on `:3000` and the API on `:8080` (`BASE_URL=http://localhost:3000`), sign in as `demo@shortie.test` / `demo12345` and open `/dashboard/analytics?range=90d`. Expected: the page lands on `demo-launch`, 46 human clicks, 4 bots, three panels populated, no console errors.

- [ ] **Step 4: Commit**

```bash
git add "web/app/(app)/dashboard/analytics"
git commit -m "feat(web): break the analytics report down by source, country, and device"
```

---

### Task 5: End-to-end verification

**Files:** none (verification only).

- [ ] **Step 1: Run the full checks**

Run: `cd api && gofmt -l . && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test -race ./...` and `cd web && bun run typecheck && bun run lint && bun run build`.

Expected: no `gofmt` output, every Go package `ok`, web clean.

- [ ] **Step 2: Drive the browser against the demo seed**

With the dev servers running, confirm each line of the spec's verification list:

- cold `/dashboard/analytics` shows a link in the selector and a populated report;
- `?link=<demo-launch>&range=90d` reports 46 human clicks and 4 bots;
- `7d` is less than or equal to `90d`, and changing the range keeps the same link;
- changing the link updates header, chart, and all three panels;
- `?link=999999` shows the error card;
- a link with no clicks shows the flat chart and "No clicks in this range";
- the selector and range controls are reachable by keyboard and labelled;
- the chart has an accessible name.

- [ ] **Step 3: Report**

Summarise the checks with the numbers observed. No commit; the branch is ready for review.
