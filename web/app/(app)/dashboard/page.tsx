import { ChartAreaInteractive } from "@/components/chart-area-interactive"
import { DataTable } from "@/components/data-table"
import { DevicePieChart } from "@/components/dashboard/device-pie-chart"
import { TopLinksBarChart } from "@/components/dashboard/top-links-bar-chart"
import { SectionCards } from "@/components/section-cards"
import { getAllLinks, getOverview, type OverviewRange } from "@/lib/api-server"
import { requireSession, sessionCookieHeader } from "@/lib/session"

const allowedRanges: OverviewRange[] = ["7d", "30d", "90d"]

function parseRange(raw: string | undefined): OverviewRange {
  return allowedRanges.includes(raw as OverviewRange) ? (raw as OverviewRange) : "7d"
}

export default async function DashboardPage({
  searchParams,
}: {
  searchParams: Promise<{ range?: string }>
}) {
  const user = await requireSession()
  const { range: raw } = await searchParams
  const range = parseRange(raw)
  const cookie = await sessionCookieHeader()
  const overview = await getOverview(range, cookie)

  const links = await getAllLinks(cookie).catch(() => [])

  return (
    <>
      <SectionCards data={overview} />
      <div className="px-4 lg:px-6">
        <ChartAreaInteractive data={overview.clicks_by_day} range={range} />
      </div>
      <div className="grid grid-cols-1 gap-4 px-4 lg:grid-cols-2 lg:px-6">
        <DevicePieChart data={overview.device_split} />
        <TopLinksBarChart data={overview.top_links} />
      </div>
      <DataTable links={links} canCreate={user.email_verified} />
    </>
  )
}