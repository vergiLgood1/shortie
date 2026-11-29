# Shortie dashboard on the shadcn dashboard-01 shell

Status: draft, waiting on approval.
Supersedes nothing. Builds on `2026-11-28-shortie-web-foundation-design.md`.

## Goal

Make the shadcn `dashboard-01` block the real Shortie dashboard: one shell, real
data from the Go API, Shortie wording everywhere.

Hard constraint from the user: **do not simplify the template and do not change
its UI or its features.** Structure, controls, and interactions stay. Only the
labels, titles, and content become Shortie's, and the numbers become real.

Second constraint: the legacy dashboard's **pie chart and bar chart stay**, and
land on the dashboard alongside the template's cards, chart, and table.

## Non-goals

- No new pages. `/dashboard`, `/dashboard/links`, `/dashboard/analytics`,
  `/dashboard/settings`, `/report` keep their roles.
- No redesign of the template's controls, spacing, or animation.
- No auth or API-surface change beyond one additive overview field.

## Decisions already locked

1. Option 1 was chosen: the template becomes the real dashboard, and the mock
   metrics are replaced with live data.
2. `/dashboard/legacy` is retired. Its pie and bar charts move to `/dashboard`.
3. The template files were installed verbatim with
   `shadcn add dashboard-01 --overwrite --yes` (commit `7085af5`).

## Shell: one, not two

Today two shells exist:

- `app/(app)/layout.tsx` — the signed-in shell (`requireSession`, sidebar,
  header, unverified banner).
- `app/dashboard/page.tsx` — the template page wraps its own
  `SidebarProvider` + `AppSidebar` + `SiteHeader` + `SidebarInset`.

Both now render the same template components, so the page-level wrapper is a
duplicate. The change:

1. Keep the shell in `app/(app)/layout.tsx`. It already matches the template's
   inner structure (`@container/main` + `gap-4 py-4 md:gap-6 md:py-6`).
2. Move the dashboard body into `app/(app)/dashboard/page.tsx`. It renders only
   content: `SectionCards`, `ChartAreaInteractive`, the pie/bar row, `DataTable`.
3. Delete `app/dashboard/` (page, `data.json`) and
   `app/(app)/dashboard/legacy/`.
4. `/dashboard` becomes session-guarded (it now sits under `(app)`), which fixes
   the current public mock page.

Route check: `app/(app)/dashboard/links|analytics|settings` already sit in the
group; adding `app/(app)/dashboard/page.tsx` produces `/dashboard` and no
conflict, because route groups do not add a path segment.

## Data

### Server reads (RSC)

`/dashboard` calls `getOverview(range, cookie)` in `lib/api-server.ts`, exactly
like the legacy page did. Range comes from `?range=7d|30d|90d`, default `7d`.

The links table needs the full link list. It calls `goFetch("/api/links", { cookie })`
server-side (limit 50 default in `links.Service.List`).

### One additive field for the two-series chart

The template's area chart draws two stacked series (`mobile`, `desktop`). The
overview already returns `clicks_by_day: { day, clicks }[]` (one total per day),
so the template shape cannot be fed yet.

Change: extend each `clicks_by_day` bucket with the two device counts.

- Query: add `OverviewClicksPerDayDevice` to `internal/db/queries/stats.sql`,
  grouping by day and `coalesce(device_class,'unknown')`, filtered `is_bot = false`.
  Regenerate with
  `go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.28.0 generate`.
- Go: a new `analytics.DeviceDayCount{Day, Clicks, Mobile, Desktop}` type carries
  the buckets; `Overview.ClicksByDay` becomes `[]DeviceDayCount`. `DayCount`
  stays for the per-link stats endpoint. `fillDays` fills the two device series,
  zero where absent.
- JSON: `clicks_by_day: { day, clicks, mobile, desktop }[]`. `clicks` stays the
  total, so nothing existing breaks.
- Types: mirror it in `lib/api-server.ts`.

`tablet` and `unknown` are intentionally absent from the chart (the template has
exactly two series); they still appear in the device pie.

### Range selection

The template keeps its `ToggleGroup` (90d / 30d / 7d) and its mobile `Select`.
Instead of filtering mock dates in local state, the selected range drives the
server fetch via `?range=` (a small `router.push`, keeping `scroll: false`).
`SectionCards`, `ChartAreaInteractive`, the pie, and the bar all read the same
fetched overview, so the range change is consistent across the page.

The existing "fall back to 7d on the mobile breakpoint" behaviour is kept.

## Component mapping

Niceties of the template are kept in every case: `CardAction` badges, footers,
`@container/card` sizing, `tabular-nums`, the gradient card wrapper, the
toggle/select pair, the dnd/selection/pagination/column-visibility controls,
the row-action dropdown, and the drawer.

### SectionCards (four KPI cards)

Keep the template's card chrome (action badge, footer with icon + line). Numbers
become real, using the shape already proven in
`components/dashboard/overview-cards.tsx`:

| # | Template | Shortie |
|---|---|---|
| 1 | Total Revenue `$1,250.00` | **Clicks, all time** + footer "Bots excluded from every count here." |
| 2 | New Customers `1,234` | **Clicks, last {range}** + delta badge vs the previous window + footer with the previous count |
| 3 | Active Accounts `45,678` | **Links** + footer "{active} active, {disabled} disabled" |
| 4 | Growth Rate `4.5%` | **Bot share, last {range}** + footer "{bots} bot clicks" |

Cards 1 and 3 carry no trend badge (no baseline / not a rate); cards 2 and 4 do.

### ChartAreaInteractive

Keep the title/description/action layout, the gradients, the stacked areas, and
the tooltip. Real content only:

- Title: "Total Visitors" → **"Clicks"**.
- Description: "Last 3 months" / "Last 30 days" / "Last 7 days" by range.
- Series: `mobile`, `desktop` from the new `clicks_by_day` fields.
- Legend labels: "Mobile" / "Desktop".

### Device pie + top links bar (added, from legacy)

Swap `components/dashboard/device-pie-chart.tsx` and
`components/dashboard/top-links-bar-chart.tsx` onto the dashboard, in the same
`grid grid-cols-1 gap-4 lg:grid-cols-2` row the legacy page used. No changes to
those two components beyond being rendered here.

### DataTable

All template features stay: tabs, mobile view `Select`, it `TabsList` with count
badges, the columns dropdown, the primary action button, drag reordering,
row checkboxes, inline-edit forms with `toast.promise`, the row-action dropdown,
pagination (rows-per-page + first/prev/next/last), and the drawer with a chart
and a form.

Content becomes Shortie. Proposed mapping:

Columns (same count and control types as the template):

| Template | Shortie | Control |
|---|---|---|
| drag | drag | reorder handle (unchanged) |
| select | select | checkbox (unchanged) |
| Header | **Title** (falls back to `/{slug}`) | drawer trigger (`TableCellViewer`) |
| Section Type | **Slug** as `/{slug}` | mono badge |
| Status (`Done`/`In Progress`) | **Status** `Active` / `Disabled` | badge, check vs loader icon |
| Target | **Destination** | inline-edit input + toast |
| Limit | **Clicks** | right-aligned, `tabular-nums`, read-only |
| Reviewer | **Created** | right-aligned date |
| actions | actions | see below |

Tabs (`Outline` / `Past Performance` / `Key Personnel` / `Focus Documents`) →
**All links / Active / Disabled / Most clicks**, with live count badges on
Active and Disabled. Each tab renders the real table filtered/sorted by the
selected view — no dashed placeholder boxes.

Primary button (`Add Section`) → **New link**, opens `CreateLinkDialog` (the
component the links page already uses).

Row actions (`Edit / Make a copy / Favorite / Delete`) →
**Edit / Copy short link / Enable–Disable / Delete**, wired to the existing
`updateLink` / `deleteLink` calls through the BFF, followed by
`router.refresh()`.

Drawer (`TableCellViewer`): the mock area chart becomes the link's real
clicks-per-day chart from `GET /api/links/{id}/stats`; the trending line becomes
the link's total clicks; the form keeps its two-column shape with real fields
(Title, Destination, Status as Active/Disabled, Slug read-only) and real
`Submit` / `Done` behaviour.

Data source: the links list fetched server-side, handed to `DataTable` as
`initialData`; `setData` handles drag reordering locally.

### AppSidebar

Header brand `Acme Inc.` → **Shortie**, linking to `/dashboard`. `cmd` icon can
stay or become a link glyph.

Blocks the user asked to keep, with real destinations (no `#`):

| Block | Template | Proposed Shortie |
|---|---|---|
| navMain | Dashboard, Lifecycle, Analytics, Projects, Team | Dashboard → `/dashboard`, Links → `/dashboard/links`, Analytics → `/dashboard/analytics`, Settings → `/dashboard/settings` |
| navMain quick row | Quick Create, Inbox | **New link** (opens `CreateLinkDialog`), **Report** → `/report` |
| navDocuments | Documents: Data Library, Reports, Word Assistant | group kept (relabelled) with real links, see open decision 3 |
| navSecondary | Settings, Get Help, Search | Settings → `/dashboard/settings`, Get Help → `/report`, Search → see open decision 4 |
| navUser | shadcn / m@example.com / avatar | the signed-in user's email + working **Log out**; Account/Billing/Notifications entries removed or pointed at real targets |

### SiteHeader

Keeps the trigger + separator. The static `<h1>Documents</h1>` becomes the page
title of the route (`Dashboard`, `Links`, …), so it is not a leftover template
string.

## Verification

- `bun run typecheck`, `bun run lint`, `bun run build` green.
- `go test ./...` with `TEST_DATABASE_URL` set; the overview test is extended for
  the new per-day device fields.
- Browser pass at 1280 and 390 px, light and dark: cards, chart, pie, bar, and
  the full table interaction set (drag, select, columns, tabs, pagination,
  inline edit, row actions, drawer).
- `impeccable detect` returns no findings.
- No `href="#"` anywhere in the dashboard tree; no metric without a source.

## Resolved decisions

1. **Design vs template.** Keep the template chrome as installed (gradient
   cards, `shadow-xs`), then **update `DESIGN.md`** so it matches the latest
   `globals.css` tokens and the template's surfaces. DESIGN.md stops saying
   "flat 1px ring, never a shadow" and instead documents the template's card
   treatment as the new rule. Both the doc change and the css change are part of
   this scope.
2. **Inline edit column.** `Target` binds to **Destination** (real PATCH through
   the BFF + `toast.promise`); `Limit` becomes a read-only **Clicks** column
   (`tabular-nums`, right-aligned).
3. **navDocuments content.** Left as the template shipped it for now (Data
   Library / Reports / Word Assistant, `#` urls). The user wants to decide the
   real destinations later, so this block keeps the template strings and does
   not block the rest. Tracked as a known temporary deviation from the
   no-dead-nav rule.
4. **Search.** Build a command palette with `cmdk` (shadcn `command` block). The
   template's Search entry and its non-dead-nav twin open it; it searches the
   user's links via `/api/links?q=` and navigates. Adds `cmdk` +
   `components/ui/command.tsx`.
5. **Links duplication.** The dashboard table shows the full link list with the
   template's features; `/dashboard/links` stays the focused management page.
6. **`web/app/globals.css`.** Keep the uncommitted token change and commit it
   with this work. DESIGN.md is updated to match
   (`--accent` = `oklch(0.7037 0.1568 277.9576)`, `--muted-foreground` 0.6050,
   `--destructive` 0.6540 0.2320 28.66).

### Remaining minor choices, applied as recommended

- **navMain** (five real items): Dashboard → `/dashboard`, Links →
  `/dashboard/links`, Analytics → `/dashboard/analytics`, Reports → `/report`,
  Settings → `/dashboard/settings`.
- **navMain quick row**: primary button **New link** (opens `CreateLinkDialog`),
  icon button **Search** (opens the command palette).
- **navSecondary**: Settings → `/dashboard/settings`, Search → palette, Get Help
  left as `#` alongside the navDocuments block (same later-decision bucket).
- **navUser**: the signed-in email, working **Log out**, and **Account** →
  `/dashboard/settings`. Billing and Notifications have no feature, so they leave
  the dropdown.

## Files touched (expected)

Web:
`app/(app)/layout.tsx`, `app/(app)/dashboard/page.tsx` (new),
`app/dashboard/*` (deleted), `app/(app)/dashboard/legacy/*` (deleted),
`components/app-sidebar.tsx`, `components/section-cards.tsx`,
`components/chart-area-interactive.tsx`, `components/data-table.tsx`,
`components/site-header.tsx`, `components/nav-user.tsx`,
`components/nav-documents.tsx`, `components/nav-main.tsx`,
`components/nav-secondary.tsx`, `lib/api-server.ts`,
`components/ui/command.tsx` (new), `components/command-palette.tsx` (new),
`package.json`, `bun.lock`.

Docs:
`DESIGN.md`, `docs/superpowers/specs/2026-11-29-shortie-dashboard-template-design.md`.

API:
`internal/db/queries/stats.sql`, `internal/analytics/overview.go`,
`internal/analytics/overview_test.go`, regenerated `internal/db/sqlcgen/*`.
