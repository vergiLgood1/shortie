# Shortie dashboard on the shadcn dashboard-01 shell: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make the shadcn `dashboard-01` block the real Shortie dashboard — one shell, live data from the Go API, Shortie wording — while keeping every template control and adding the legacy pie and bar charts.

**Architecture:** The template shell moves into `app/(app)/layout.tsx` and `/dashboard` becomes a server component that fetches `GET /api/overview?range=` and `GET /api/links`. Go gains one additive field (per-day device counts) so the template's two-series area chart can render real data. Template components keep their markup and controls; only their props, labels, and data sources change.

**Tech Stack:** Go 1.27.4, stdlib `net/http`, pgx/v5, sqlc v1.28.0. Next 16.4.6 App Router, React 19.3.1, Tailwind v4, shadcn/ui, recharts, TanStack Table v9, dnd-kit, sonner, cmdk, bun.

**Spec:** `docs/superpowers/specs/2026-11-29-shortie-dashboard-template-design.md`

## Global Constraints

- The template's UI and features are not simplified and not redesigned. Markup, controls, spacing, and animation stay; only labels, titles, content, and data sources change.
- API paths carry no version segment: `/api/auth/*`, `/api/links`, `/api/overview`, `/api/report`.
- Go: no new dependencies. `sqlc generate` runs as `go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.28.0 generate`.
- Integration tests need `TEST_DATABASE_URL=postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable`.
- The Go origin is only reached through `lib/api-server.ts` (RSC) or the BFF allowlist in `lib/upstream.ts` (browser). A new browser path must be added to the allowlist before it is called.
- `tabular-nums` on every number. UI copy is English.
- No metric without a data source. No `href="#"` in any block this plan touches, except the navDocuments block, which the user chose to leave as the template shipped it.
- Web has no unit-test runner; verification is `bun run typecheck`, `bun run lint`, `bun run build`, and the explicit browser or `curl` assertions in each task.
- Web commands run in `web/`; Go commands run in `api/`.

## Review Focus

1. **Zero-data account.** A user with no links and no clicks: cards show `0`, charts show the empty state, the table shows `No results.` No `NaN`, no `$`, no broken axis.
2. **Narrow viewport.** At 390px the cards, charts, pie, bar, and the table stay inside the layout with no horizontal page scroll.
3. **Unverified account.** The create affordances (New link, quick-create) are disabled and the banner explains why.
4. **Range agreement.** After switching 90d/30d/7d, the cards, chart, pie, and bar all describe the same window, and the URL carries it.
5. **Empty search.** The command palette with no links and an unmatched query shows an empty result, not a crash or a dead list.

---

## Task 1: Per-day device counts in the Go overview

**Files:**
- Modify: `api/internal/db/queries/stats.sql`
- Modify: `api/internal/analytics/stats.go`
- Modify: `api/internal/analytics/overview.go`
- Modify: `api/internal/analytics/overview_test.go`

**Interfaces:**
- Produces: `sqlcgen.Queries.OverviewClicksPerDayDevice(ctx, OverviewClicksPerDayDeviceParams) ([]OverviewClicksPerDayDeviceRow, error)` with row fields `Day string`, `Device string`, `Clicks int64`.
- Produces: `analytics.DeviceDayCount{Day string; Clicks int64; Mobile int64; Desktop int64}` with JSON tags `day`, `clicks`, `mobile`, `desktop`.
- Produces: `Overview.ClicksByDay` changes type from `[]DayCount` to `[]DeviceDayCount`.
- Consumes: `OverviewService.fillDays` (overview.go) and `Overview` (overview.go).

- [ ] **Step 1: Write the failing test**

In `api/internal/analytics/overview_test.go`, extend `TestOverviewCountsOnlyOwnLinks` after the existing `clicks_by_day` assertions (or add a new test that seeds the same clicks) with:

```go
if len(got.ClicksByDay) != 1 {
    t.Fatalf("ClicksByDay length = %d, want 1", len(got.ClicksByDay))
}
day := got.ClicksByDay[0]
if day.Day != "2026-11-20" {
    t.Errorf("day = %q, want 2026-11-20", day.Day)
}
if day.Clicks != 3 {
    t.Errorf("day.Clicks = %d, want 3", day.Clicks)
}
if day.Mobile != 2 {
    t.Errorf("day.Mobile = %d, want 2", day.Mobile)
}
if day.Desktop != 1 {
    t.Errorf("day.Desktop = %d, want 1", day.Desktop)
}
```

The seeded clicks are already in the test: two `mobile` (non-bot) and one `desktop` (non-bot), the fourth `desktop` being a bot.

- [ ] **Step 2: Run the test to verify it fails**

Run: `cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/analytics/ -run TestOverviewCountsOnlyOwnLinks -v`
Expected: FAIL — `got.ClicksByDay[0].Mobile undefined` (field does not exist yet).

- [ ] **Step 3: Add the sqlc query**

Append to `api/internal/db/queries/stats.sql`:

```sql
-- name: OverviewClicksPerDayDevice :many
SELECT to_char(date_trunc('day', c.clicked_at AT TIME ZONE 'UTC'), 'YYYY-MM-DD')::text AS day,
       coalesce(c.device_class, 'unknown')::text AS device,
       count(*)::bigint AS clicks
FROM clicks c JOIN links l ON l.id = c.link_id
WHERE l.user_id = sqlc.arg(owner_id)
  AND c.is_bot = false
  AND c.clicked_at >= sqlc.arg(from_at)
  AND c.clicked_at < sqlc.arg(to_at)
GROUP BY 1, 2
ORDER BY 1, 2;
```

Regenerate: `cd api && go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.28.0 generate`

- [ ] **Step 4: Add `DeviceDayCount` and change `Overview.ClicksByDay`**

In `api/internal/analytics/stats.go`, after `DayCount`, add:

```go
// DeviceDayCount is one UTC day bucket split by device class. Clicks is the
// total for the day; Mobile and Desktop are the two series the dashboard area
// chart draws. Tablet and unknown clicks are counted in Clicks only.
type DeviceDayCount struct {
	Day     string `json:"day"`
	Clicks  int64  `json:"clicks"`
	Mobile  int64  `json:"mobile"`
	Desktop int64  `json:"desktop"`
}
```

Leave `DayCount` unchanged (per-link stats keeps using it).

- [ ] **Step 5: Fill the new field in `overview.go`**

In `api/internal/analytics/overview.go`:

- Change `Overview.ClicksByDay []DayCount` to `[]DeviceDayCount`.
- After the `perDay` query, add a `devicePerDay` query call to `OverviewClicksPerDayDevice` with the same params.
- Change `fillDays` to accept both result sets and return `[]DeviceDayCount`. Aggregate the device rows into a `map[string]map[string]int64` keyed by day then device; for each day bucket, set `Clicks` from the total map, `Mobile` from `devices[day]["mobile"]`, `Desktop` from `devices[day]["desktop"]`.

- [ ] **Step 6: Run the test to verify it passes**

Run: `cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./internal/analytics/ -v`
Expected: PASS, including `TestOverviewCountsOnlyOwnLinks` and the existing device-split tests.

- [ ] **Step 7: Run the full API suite**

Run: `cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./...`
Expected: PASS.

- [ ] **Step 8: Commit**

```bash
cd api && git add internal/db/queries/stats.sql internal/db/sqlcgen internal/analytics/stats.go internal/analytics/overview.go internal/analytics/overview_test.go
git commit -m "feat(api): split overview clicks per day by device for the two-series chart"
```

---

## Task 2: Mirror the new field in the web overview type

**Files:**
- Modify: `web/lib/api-server.ts`

**Interfaces:**
- Produces: `Overview["clicks_by_day"]` element type `{ day: string; clicks: number; mobile: number; desktop: number }`.
- Consumes: the JSON shape from Task 1.

- [ ] **Step 1: Update the type**

In `web/lib/api-server.ts`, change:

```ts
  clicks_by_day: { day: string; clicks: number }[]
```

to:

```ts
  clicks_by_day: { day: string; clicks: number; mobile: number; desktop: number }[]
```

- [ ] **Step 2: Typecheck**

Run: `cd web && bun run typecheck`
Expected: PASS.

- [ ] **Step 3: Commit**

```bash
cd web && git add lib/api-server.ts
git commit -m "feat(web): type the per-device daily click buckets"
```

---

## Task 3: Collapse to one shell and retire the legacy dashboard

**Files:**
- Create: `web/app/(app)/dashboard/page.tsx`
- Move: `web/app/dashboard/data.json` → `web/app/(app)/dashboard/data.json`
- Delete: `web/app/dashboard/page.tsx`
- Delete: `web/app/(app)/dashboard/legacy/page.tsx` (and the `legacy` directory)

**Interfaces:**
- Consumes: `SectionCards`, `ChartAreaInteractive`, `DataTable` — this task renders their current mock versions first.
- Produces: the `/dashboard` route inside the `(app)` group, behind `requireSession`.

- [ ] **Step 1: Move the mock data and create the dashboard page**

Move `app/dashboard/data.json` to `app/(app)/dashboard/data.json` so the panel still compiles before Tasks 4–6 replace it. Create `web/app/(app)/dashboard/page.tsx` with the template body, minus the shell it used to wrap itself in:

```tsx
import { ChartAreaInteractive } from "@/components/chart-area-interactive"
import { DataTable } from "@/components/data-table"
import { SectionCards } from "@/components/section-cards"

import data from "./data.json"

export default function DashboardPage() {
  return (
    <>
      <SectionCards />
      <div className="px-4 lg:px-6">
        <ChartAreaInteractive />
      </div>
      <DataTable data={data} />
    </>
  )
}
```

The page is only a composition boundary here. Tasks 4–6 give these components their real props, and Task 6 deletes `data.json`.

- [ ] **Step 2: Delete the duplicate and the legacy page**

```bash
cd web && git rm app/dashboard/page.tsx app/\(app\)/dashboard/legacy/page.tsx
```

- [ ] **Step 3: Typecheck and build**

Run: `cd web && bun run typecheck && bun run build`
Expected: PASS. The route list shows `/dashboard` as a dynamic route and no `/dashboard/legacy`.

- [ ] **Step 4: Verify the guard and the routes**

Run: `curl -s -o /dev/null -w '%{http_code}\n' localhost:3000/dashboard` then with the session cookie `-b /tmp/opencode/jar2b.txt`.
Expected: `307` without the cookie, `200` with it. `curl -s -o /dev/null -w '%{http_code}\n' localhost:3000/dashboard/legacy` returns `404`.

- [ ] **Step 5: Commit**

```bash
cd web && git add app/\(app\)/dashboard/page.tsx && git commit -m "refactor(web): one app shell, retire the legacy dashboard route"
```

---

## Task 4: SectionCards on real overview data

**Files:**
- Modify: `web/components/section-cards.tsx`
- Modify: `web/app/(app)/dashboard/page.tsx`

**Interfaces:**
- Consumes: `Overview` from `@/lib/api-server`; `getOverview(range, cookie)` and `sessionCookieHeader()`.
- Produces: `export function SectionCards({ data }: { data: Overview })`.

Keep the template wrapper and card chrome verbatim: the grid with `*:data-[slot=card]:bg-linear-to-t *:data-[slot=card]:from-primary/5 *:data-[slot=card]:to-card *:data-[slot=card]:shadow-xs`, and each card's `CardHeader` + `CardDescription` + `CardTitle` + `CardAction` + `CardFooter` with the icon + line-clamp footer.

- [ ] **Step 1: Rewrite `SectionCards`**

Four cards, template shape, real numbers. Reuse the delta badge logic from `components/dashboard/overview-cards.tsx` (`Delta` with the `previous === 0` guard and the one-decimal rounding):

1. **Clicks, all time** — `data.clicks_all_time`. No badge. Footer: "Bots excluded from every count here."
2. **Clicks, last {data.range}** — `data.clicks` + `<Delta current={data.clicks} previous={data.clicks_previous} />`. Footer: "{previous} in the previous {range}".
3. **Links** — `data.links_total`. No badge. Footer: "{active} active, {disabled} disabled".
4. **Bot share, last {range}** — `(bots / (clicks + bots) * 100).toFixed(1) + "%"` when `clicks + bots > 0`, else `0.0%`. Footer: "{bots} bot clicks in the last {range}".

Every number uses `tabular-nums`.

- [ ] **Step 2: Fetch and pass data in the page**

In `web/app/(app)/dashboard/page.tsx`, add the same range parsing the legacy page used:

```ts
const allowedRanges: OverviewRange[] = ["7d", "30d", "90d"]
function parseRange(raw: string | undefined): OverviewRange {
  return allowedRanges.includes(raw as OverviewRange) ? (raw as OverviewRange) : "7d"
}
```

Make the page `async`, await `searchParams`, `requireSession()`, `sessionCookieHeader()`, then `getOverview(range, cookie)`. Render `<SectionCards data={data} />`.

- [ ] **Step 3: Typecheck, lint**

Run: `cd web && bun run typecheck && bun run lint`
Expected: PASS.

- [ ] **Step 4: Browser check**

At `http://localhost:3000/dashboard` with a signed-in cookie, confirm four cards render with the real totals from `GET /api/overview`. With a fresh zero-link account, all four show `0` and the bot share shows `0.0%`.

- [ ] **Step 5: Commit**

```bash
cd web && git add components/section-cards.tsx app/\(app\)/dashboard/page.tsx
git commit -m "feat(web): feed the dashboard KPI cards from the overview"
```

---

## Task 5: ChartAreaInteractive on real per-day device data

**Files:**
- Modify: `web/components/chart-area-interactive.tsx`
- Modify: `web/app/(app)/dashboard/page.tsx`

**Interfaces:**
- Produces: `export function ChartAreaInteractive({ data, range }: { data: Overview["clicks_by_day"]; range: OverviewRange })`.
- Consumes: `useRouter` from `next/navigation`, `Overview`, `OverviewRange`.

Keep the card, the `CardAction` `ToggleGroup` (90d/30d/7d) and the mobile `Select`, both `linearGradient` defs, the `CartesianGrid`, the `XAxis` date formatter, the tooltip, and the two stacked `Area`s.

- [ ] **Step 1: Replace the mock data with props**

Remove the `chartData` array and the local `timeRange`/`wasMobile` state. Map `data` to the recharts rows unchanged (the API already returns `{ day, mobile, desktop }`; the `XAxis dataKey` becomes `day`).

Title becomes **"Clicks"**. Description: "Last 3 months" / "Last 30 days" / "Last 7 days" by `range`.

- [ ] **Step 2: Drive the range through the URL**

`const router = useRouter()`. The toggle and select call
`router.push(\`/dashboard?range=${next}\`, { scroll: false })` instead of `setTimeRange`.
Keep the mobile fallback: when `isMobile` and `range !== "7d"`, push `7d` once (the documented "adjust state when a prop changes" pattern, using a `wasMobile` state, not an effect).

- [ ] **Step 3: Pass the props in the page**

`<ChartAreaInteractive data={data.clicks_by_day} range={range} />`.

- [ ] **Step 4: Typecheck, lint**

Run: `cd web && bun run typecheck && bun run lint`
Expected: PASS.

- [ ] **Step 5: Browser check**

Toggle 90d → 30d → 7d. The chart's point count and the URL's `range` change together. At 390px the select appears and starts on 7d.

- [ ] **Step 6: Commit**

```bash
cd web && git add components/chart-area-interactive.tsx app/\(app\)/dashboard/page.tsx
git commit -m "feat(web): render the dashboard area chart from real per-day device clicks"
```

---

## Task 6: DataTable on the real link list

**Files:**
- Modify: `web/components/data-table.tsx`
- Modify: `web/app/(app)/dashboard/page.tsx`

**Interfaces:**
- Consumes: `Link` from `@/lib/api-client`; `updateLink`, `deleteLink`, `getLink` from `@/lib/api-client`; `goFetch`; `CreateLinkDialog`; `useRouter`.
- Produces: `export function DataTable({ links, canCreate }: { links: Link[]; canCreate: boolean })`.

Keep every control: `Tabs` + mobile view `Select`, the `TabsList` with count badges, the columns `DropdownMenu`, the primary action `Button`, `DndContext` + `SortableContext` + `DragHandle` + `DraggableRow`, the select checkbox column, `columnFilteringFeature`/`columnVisibilityFeature`/`rowPaginationFeature`/`rowSelectionFeature`/`rowSortingFeature`, the pagination footer, the row-action `DropdownMenu`, and the `Drawer` `TableCellViewer`.

- [ ] **Step 1: Replace the schema**

```ts
export const schema = z.object({
  id: z.number(),
  title: z.string(),
  slug: z.string(),
  status: z.string(),
  destination: z.string(),
  clicks: z.number(),
  created_at: z.string(),
})
```

Derive `status` from `link.disabled` as `"Active"` or `"Disabled"` before handing rows to the table. `getRowId` stays `row.id.toString()`.

- [ ] **Step 2: Remap the columns (same count, same control types)**

| id | header | cell |
|---|---|---|
| `drag` | unchanged | unchanged |
| `select` | unchanged | unchanged |
| `title` | **Title** | `<TableCellViewer item={row.original} />` |
| `slug` | **Slug** | mono badge `/{slug}` |
| `status` | **Status** | badge with `CircleCheckIcon` (Active) or `LoaderIcon` (Disabled) |
| `destination` | `Destination` (right-aligned header) | inline-edit `form` + `Input` + `toast.promise(updateLink(...))` |
| `clicks` | `Clicks` (right-aligned) | `tabular-nums`, read-only |
| `created_at` | **Created** | right-aligned date |
| `actions` | — | Edit / Copy short link / Enable–Disable / Delete |

The inline edit calls `updateLink(row.id, { destination })` through the BFF and refreshes on success. The action menu uses `Edit` (opens `EditLinkDialog`), `Copy short link` (`navigator.clipboard.writeText` of `window.location.origin + "/" + slug`), `Enable`/`Disable` (`updateLink(id, { disabled })`), and `Delete` (opens `DeleteLinkDialog`). Import those two dialogs from `@/components/links/`.

- [ ] **Step 3: Remap the tabs and the primary button**

Tab values become `all`, `active`, `disabled`, `top`. Labels: **All links**, **Active** (badge = active count), **Disabled** (badge = disabled count), **Most clicks**. Each `TabsContent` renders the same `Table`; the active tab applies a `columnFilters` entry on `status`, and `top` sorts by `clicks` descending. Remove the three dashed placeholder boxes.

The primary button label becomes **New link**, disabled when `!canCreate`, and opens `CreateLinkDialog`.

The mobile view `Select` uses the same four values and labels.

- [ ] **Step 4: Replace the drawer body**

In `TableCellViewer`:
- The title is the link title (fallback `/{slug}`).
- The description is the destination.
- The mock `chartData` chart becomes the link's real clicks per day from `GET /api/links/{id}/stats` (fetch on drawer open with the BFF path already allowlisted; render the same `AreaChart` shape, or the existing `EmptyState` text when there are no clicks).
- The trending line shows the link's total clicks.
- The form fields become Title, Destination, Status (Active/Disabled `Select`), and Slug (read-only `Input`), keeping the two-column grids. `Submit` calls `updateLink` then `router.refresh()`; `Done` closes the drawer.

- [ ] **Step 5: Fetch and pass links in the page**

In `web/app/(app)/dashboard/page.tsx`, after the overview fetch:

```ts
const linkRes = await goFetch("/api/links", { cookie })
const links: Link[] = linkRes.ok ? (await linkRes.json()).links : []
```

Render `<DataTable links={links} canCreate={user.email_verified} />` and delete the now-unused `import data from "./data.json"` plus the `data.json` file (`git rm app/\(app\)/dashboard/data.json`).

- [ ] **Step 6: Typecheck, lint**

Run: `cd web && bun run typecheck && bun run lint`
Expected: PASS.

- [ ] **Step 7: Browser check**

With the seeded account: drag a row, select rows, hide a column, switch tabs, page forward, edit a destination inline (toast appears, value persists after reload), run each row action, and open the drawer. With a zero-link account: `No results.` in the table and the New link control disabled for an unverified user.

- [ ] **Step 8: Commit**

```bash
cd web && git add components/data-table.tsx app/\(app\)/dashboard/page.tsx
git commit -m "feat(web): make the dashboard table the real link list"
```

---

## Task 7: Pie and bar charts on the dashboard

**Files:**
- Modify: `web/app/(app)/dashboard/page.tsx`

**Interfaces:**
- Consumes: `DevicePieChart`, `TopLinksBarChart` from `@/components/dashboard/`, both already taking `data`.

- [ ] **Step 1: Add the chart row**

In the page, between the area chart and the table:

```tsx
<div className="grid grid-cols-1 gap-4 px-4 lg:grid-cols-2 lg:px-6">
  <DevicePieChart data={data.device_split} />
  <TopLinksBarChart data={data.top_links} />
</div>
```

- [ ] **Step 2: Typecheck, lint**

Run: `cd web && bun run typecheck && bun run lint`
Expected: PASS.

- [ ] **Step 3: Browser check**

Both charts render real data and show their `EmptyState` on a zero-click account. At 390px they stack and cause no horizontal scroll.

- [ ] **Step 4: Commit**

```bash
cd web && git add app/\(app\)/dashboard/page.tsx
git commit -m "feat(web): bring the device pie and top-links bar onto the dashboard"
```

---

## Task 8: Real navigation, header, and user menu

**Files:**
- Modify: `web/components/app-sidebar.tsx`
- Modify: `web/components/nav-main.tsx`
- Modify: `web/components/nav-secondary.tsx`
- Modify: `web/components/nav-user.tsx`
- Modify: `web/components/site-header.tsx`
- Modify: `web/app/(app)/layout.tsx`

**Interfaces:**
- Produces: `AppSidebar({ user, ...props })` where `user: SessionUser`.
- Produces: `NavUser({ user }: { user: SessionUser })`.
- Produces: `NavMain({ items, onOpenSearch })` where items are `{ title, url, icon }` and the quick-create row opens `CreateLinkDialog` and calls `onOpenSearch`.
- Produces: `NavSecondary({ items, onOpenSearch, ...props })` where Search is a button item.
- Consumes: `SessionUser`, `CreateLinkDialog`, `usePathname`, `useRouter`.

Keep the template shape of each component (dropdown menus, `SidebarMenuButton` sizing, tooltips, the quick-create row with its primary button and ghost icon button).

- [ ] **Step 1: Restore real items and brand in `app-sidebar.tsx`**

Brand: **Shortie**, a `Link` to `/dashboard`. navMain items: Dashboard → `/dashboard`, Links → `/dashboard/links`, Analytics → `/dashboard/analytics`, Reports → `/report`, Settings → `/dashboard/settings`. The quick-create child is `CreateLinkDialog`, and the ghost icon button triggers the palette (Task 9) via `onOpenSearch`. Keep the `NavDocuments` block exactly as the template shipped it. Keep `NavSecondary` with Settings → `/dashboard/settings`, Search (button), and Get Help left as `#`. Pass `user` to `NavUser`.

- [ ] **Step 2: Restore active state and links in `nav-main.tsx` / `nav-secondary.tsx`**

Use the pre-template implementations (visible via `git show 7085af5^:web/components/nav-main.tsx`) for the `usePathname` active logic and `Link` rendering, merged with the template's quick-create row and tooltips. `nav-secondary` supports items with either `url` (renders a `Link`) or `onSelect` (renders a `button`).

- [ ] **Step 3: Make `nav-user.tsx` real**

Keep the template dropdown, fed by `SessionUser`: email as the name, the `Verified` / `Email not verified` line, `Account` → `/dashboard/settings`, and `Sign out` calling `fetch("/api/auth/logout", { method: "POST" })` then `router.replace("/login")` + `router.refresh()` (as the pre-template version did). Remove Billing and Notifications, which have no feature. Drop the `/avatars/shadcn.jpg` image and keep the initial fallback.

- [ ] **Step 4: Give `site-header.tsx` real titles**

Use the pre-template title map (`/dashboard` → Overview, `/dashboard/links` → Links, `/dashboard/analytics` → Analytics, `/dashboard/settings` → Settings) with a `Shortie` fallback, driven by `usePathname`.

- [ ] **Step 5: Pass the user in the layout**

In `web/app/(app)/layout.tsx`, pass `user={user}` to `<AppSidebar variant="inset" user={user} />`. Keep `requireSession`, the `UnverifiedBanner`, and `(user.email_verified ? null : ...)`.

- [ ] **Step 6: Typecheck, lint**

Run: `cd web && bun run typecheck && bun run lint`
Expected: PASS.

- [ ] **Step 7: Browser check**

Every nav item navigates and highlights on the matching route. Sign out returns to `/login`. The user menu shows the signed-in email. No `href="#"` outside the Documents block.

- [ ] **Step 8: Commit**

```bash
cd web && git add components/app-sidebar.tsx components/nav-main.tsx components/nav-secondary.tsx components/nav-user.tsx components/site-header.tsx app/\(app\)/layout.tsx
git commit -m "feat(web): wire the template navigation to the real routes and user"
```

---

## Task 9: Command palette

**Files:**
- Create: `web/components/ui/command.tsx`
- Create: `web/components/command-palette.tsx`
- Modify: `web/app/(app)/layout.tsx`
- Modify: `web/package.json` (via the shadcn CLI)
- Modify: `web/bun.lock`

**Interfaces:**
- Produces: `CommandPalette()` rendered once in `(app)/layout.tsx`; it opens on the `shortie:open-palette` window event and on `Cmd/Ctrl+K`, fetches `/api/links?q=<query>`, and navigates to `/dashboard/links?q=<slug>` on select.
- Consumes: the BFF path `/api/links` (already allowlisted).

- [ ] **Step 1: Add the shadcn command block**

Run: `cd web && bunx --bun shadcn@latest add command --yes`
Expected: `components/ui/command.tsx` is created and `cmdk` is added to `package.json`.

- [ ] **Step 2: Build the palette**

Create `web/components/command-palette.tsx`: a `"use client"` component holding an `open` state, a `keydown` listener for `Cmd/Ctrl+K`, and a listener for the `shortie:open-palette` window event. Render `CommandDialog` with `CommandInput` and a `CommandList`; a "Navigation" group with the five nav destinations, and a "Links" group populated from `listLinks({ q })`, debounced. Selecting a link pushes `/dashboard/links?q=<slug>` and closes. Include a `sonner`-free empty state via `CommandEmpty` ("No links found.").

- [ ] **Step 3: Mount it in the layout**

Render `<CommandPalette />` inside `app/(app)/layout.tsx`, and pass `onOpenSearch={() => window.dispatchEvent(new Event("shortie:open-palette"))}` into `AppSidebar`. Since the layout is a server component, wrap the dispatch in a tiny client component (`web/components/search-trigger.tsx`) or pass the handler from a client boundary; the AppSidebar already is `"use client"`, so lift the event dispatch into it and drop the `onOpenSearch` prop if simpler.

- [ ] **Step 4: Typecheck, lint**

Run: `cd web && bun run typecheck && bun run lint`
Expected: PASS.

- [ ] **Step 5: Browser check**

`Cmd/Ctrl+K` and both Search entries open the palette. Typing part of a slug lists the link; selecting it lands on `/dashboard/links?q=<slug>`. An unmatched query shows "No links found."

- [ ] **Step 6: Commit**

```bash
cd web && git add components/ui/command.tsx components/command-palette.tsx app/\(app\)/layout.tsx components/app-sidebar.tsx package.json bun.lock
git commit -m "feat(web): add a command palette for finding links"
```

---

## Task 10: Align DESIGN.md with the template and the latest tokens

**Files:**
- Modify: `web/DESIGN.md`
- Commit: `web/app/globals.css` (the pre-existing uncommitted token change)

**Interfaces:**
- Consumes: nothing. Documentation and the token file.

- [ ] **Step 1: Update the surface and elevation rules**

In `web/DESIGN.md`, replace the "flat, 1px ring, never a shadow" rule with the treatment the shadcn `dashboard-01` block uses: cards may carry a subtle top-down gradient (`from-primary/5 to-card`) and a small elevation (`shadow-xs`), while the base surface keeps its 1px ring. Keep the radius ladder, the single `--primary` accent, and the `tabular-nums` rule.

- [ ] **Step 2: Confirm the token values**

Confirm `web/app/globals.css` carries `--accent: oklch(0.7037 0.1568 277.9576)`, `--muted-foreground: oklch(0.6050 0 180)`, `--destructive: oklch(0.6540 0.2320 28.6600)`, and that DESIGN.md's colour section names those values.

- [ ] **Step 3: Commit**

```bash
cd web && git add DESIGN.md app/globals.css
git commit -m "docs(web): describe the template card treatment and current tokens"
```

---

## Task 11: Full verification

**Files:** none.

- [ ] **Step 1: Go suite**

Run: `cd api && TEST_DATABASE_URL='postgres://postgres@127.0.0.1:55432/shortie_test?sslmode=disable' go test ./...`
Expected: PASS.

- [ ] **Step 2: Web gates**

Run: `cd web && bun run typecheck && bun run lint && bun run build`
Expected: PASS with no warnings. One `/dashboard` route, no `/dashboard/legacy`.

- [ ] **Step 3: impeccable**

Run: `/home/diyoanggara/.config/opencode/skills/impeccable/scripts/impeccable detect --json web/app web/components`
Expected: `[]`.

- [ ] **Step 4: Browser sweep**

At 1280 and 390px, light and dark: cards, area chart, pie, bar, and the full table interaction set. Confirm no horizontal page scroll (`document.documentElement.scrollWidth === clientWidth`) at 390px, and that the zero-link account shows empty states everywhere.

- [ ] **Step 5: Confirm no dead links**

Grep the dashboard tree for `href="#"` and confirm every hit is inside the `NavDocuments` block only.
