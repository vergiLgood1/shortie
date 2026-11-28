import { ClicksAreaChart } from "@/components/dashboard/clicks-area-chart"
import { DevicePieChart } from "@/components/dashboard/device-pie-chart"
import { OverviewCards } from "@/components/dashboard/overview-cards"
import { RecentLinksTable } from "@/components/dashboard/recent-links-table"
import { TopLinksBarChart } from "@/components/dashboard/top-links-bar-chart"
import { getOverview, type OverviewRange } from "@/lib/api-server"
import { requireSession, sessionCookieHeader } from "@/lib/session"

const allowedRanges: OverviewRange[] = ["7d", "30d", "90d"]

function parseRange(raw: string | undefined): OverviewRange {
  return allowedRanges.includes(raw as OverviewRange) ? (raw as OverviewRange) : "7d"
}

export default async function Page({
  searchParams,
}: {
  searchParams: Promise<{ range?: string }>
}) {
  const user = await requireSession()
  const { range: raw } = await searchParams
  const range = parseRange(raw)
  const cookie = await sessionCookieHeader()
  const data = await getOverview(range, cookie)

  return (
    <>
      <OverviewCards data={data} />
      <div className="px-4 lg:px-6">
        <ClicksAreaChart data={data} range={range} />
      </div>
      <div className="px-4 lg:px-6">
        <RecentLinksTable links={data.recent_links} canCreate={user.email_verified} />
      </div>
      <div className="grid grid-cols-1 gap-4 px-4 lg:grid-cols-2 lg:px-6">
        <DevicePieChart data={data.device_split} />
        <TopLinksBarChart data={data.top_links} />
      </div>
    </>
  )
}