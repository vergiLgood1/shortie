import Link from "next/link"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import type { Link as ShortLink } from "@/lib/api-client"
import {
  getAllLinks,
  getLinkStats,
  getOverview,
  type OverviewRange,
} from "@/lib/api-server"
import { requireSession, sessionCookieHeader } from "@/lib/session"
import { countryName } from "@/lib/countries"
import { rangeLabel } from "@/lib/ranges"
import { deviceLabels } from "@/lib/devices"

import { AnalyticsControls } from "./analytics-controls"
import { BreakdownPanel } from "./breakdown-panel"
import { ClicksChart } from "./clicks-chart"

const number = new Intl.NumberFormat("en-US")

const allowedRanges: OverviewRange[] = ["7d", "30d", "90d"]

function parseRange(raw: string | undefined): OverviewRange {
  return allowedRanges.includes(raw as OverviewRange) ? (raw as OverviewRange) : "7d"
}

function parseLinkID(raw: string | undefined): number | null {
  // Number() would accept "0x10", "1e3", and surrounding whitespace, so a
  // hand-edited URL could quietly point at a different link.
  if (!raw || !/^[1-9]\d*$/.test(raw)) return null
  const id = Number(raw)
  return Number.isSafeInteger(id) ? id : null
}

export const metadata = { title: "Analytics" }

function Stat({
  label,
  value,
  footer,
}: {
  label: string
  value: string
  footer: string
}) {
  return (
    <Card className="@container/card">
      <CardHeader>
        <CardDescription>{label}</CardDescription>
        <CardTitle className="text-2xl font-semibold tabular-nums @[250px]/card:text-3xl">
          {value}
        </CardTitle>
      </CardHeader>
      <CardFooter className="text-muted-foreground text-sm">{footer}</CardFooter>
    </Card>
  )
}

function NoLinks() {
  return (
    <div className="px-4 lg:px-6">
      <Card>
        <CardHeader>
          <CardTitle>No links yet</CardTitle>
          <CardDescription>
            Shorten a link first, then its report appears here.
          </CardDescription>
        </CardHeader>
        <CardFooter>
          <Button variant="outline" render={<Link href="/dashboard" />}>
            Back to the overview
          </Button>
        </CardFooter>
      </Card>
    </div>
  )
}

function CouldNotLoad() {
  return (
    <div className="px-4 lg:px-6">
      <Card>
        <CardHeader>
          <CardTitle>Could not load the report</CardTitle>
          <CardDescription>
            The API did not answer. Reload the page to try again.
          </CardDescription>
        </CardHeader>
      </Card>
    </div>
  )
}

function LinkNotFound() {
  return (
    <div className="px-4 lg:px-6">
      <Card>
        <CardHeader>
          <CardTitle>Link not found</CardTitle>
          <CardDescription>
            This link does not exist, or it belongs to another account. Pick one
            from the dashboard.
          </CardDescription>
        </CardHeader>
        <CardFooter>
          <Button variant="outline" render={<Link href="/dashboard" />}>
            Back to the overview
          </Button>
        </CardFooter>
      </Card>
    </div>
  )
}

export default async function AnalyticsPage({
  searchParams,
}: {
  searchParams: Promise<{ link?: string; range?: string }>
}) {
  await requireSession()
  const { link: rawLink, range: rawRange } = await searchParams
  const range = parseRange(rawRange)
  const cookie = await sessionCookieHeader()

  const links = await getAllLinks(cookie).catch(() => null)

  if (!links) return <CouldNotLoad />
  if (links.length === 0) return <NoLinks />

  // A link named in the URL wins, and an id that is not in the owner's list is
  // an error rather than a silent fallback: it is someone else's link, a
  // deleted one, or a typo, and showing a different link would hide that.
  // Without a parameter, prefer the busiest link in this range; the overview
  // already ranks them, and it is empty when nothing was clicked in the
  // window, so the newest link (the list is created_at DESC) is the fallback.
  const requested = parseLinkID(rawLink)
  let target: ShortLink | undefined

  if (requested !== null) {
    target = links.find((item) => item.id === requested)
    if (!target) return <LinkNotFound />
  } else {
    const overview = await getOverview(range, cookie).catch(() => null)
    const busiest = overview?.top_links[0]?.id
    target =
      (busiest ? links.find((item) => item.id === busiest) : undefined) ??
      links[0]
  }

  const stats = await getLinkStats(target.id, range, cookie).catch(() => null)

  if (!stats) return <CouldNotLoad />

  const perDay =
    stats.clicks_by_day.length > 0
      ? stats.total / stats.clicks_by_day.length
      : 0

  return (
    <div className="flex flex-col gap-4 px-4 lg:px-6">
      <div className="flex flex-col gap-3 border-b pb-4">
        <div className="flex flex-col gap-1">
          <div className="flex flex-wrap items-center gap-2">
            <h2 className="truncate text-lg font-semibold" title={target.title}>
              {target.title || `/${target.slug}`}
            </h2>
            <span className="text-muted-foreground font-mono text-sm">
              /{target.slug}
            </span>
            {target.disabled ? <Badge variant="outline">Disabled</Badge> : null}
          </div>
          <p
            className="text-muted-foreground truncate text-sm"
            title={target.destination}
          >
            {target.destination}
          </p>
        </div>
        <AnalyticsControls links={links} selectedId={target.id} range={range} />
      </div>

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 *:data-[slot=card]:bg-linear-to-t *:data-[slot=card]:from-primary/5 *:data-[slot=card]:to-card *:data-[slot=card]:shadow-xs dark:*:data-[slot=card]:bg-card">
        <Stat
          label={`Human clicks, ${rangeLabel[range].toLowerCase()}`}
          value={number.format(stats.total)}
          footer="Bots are counted separately"
        />
        <Stat
          label={`Bot clicks, ${rangeLabel[range].toLowerCase()}`}
          value={number.format(stats.bots)}
          footer="Excluded from every human number"
        />
        <Stat
          label="Per day"
          value={perDay.toFixed(1)}
          footer={`${rangeLabel[range].toLowerCase()}, human clicks only`}
        />
      </div>

      <ClicksChart
        data={stats.clicks_by_day}
        label={rangeLabel[range]}
        total={stats.total}
      />

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-3">
        <BreakdownPanel
          title="Referrer"
          rows={stats.top_referrers}
          renderName={(name) => (name === "direct" ? "Direct" : name)}
        />
        <BreakdownPanel
          title="Country"
          rows={stats.countries}
          renderName={countryName}
        />
        <BreakdownPanel
          title="Device"
          rows={stats.devices}
          renderName={(name) => deviceLabels[name] ?? name}
        />
      </div>
    </div>
  )
}
