import { ClicksAreaChart } from "@/components/dashboard/clicks-area-chart"
import { OverviewCards } from "@/components/dashboard/overview-cards"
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
  await requireSession()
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
    </>
  )
}