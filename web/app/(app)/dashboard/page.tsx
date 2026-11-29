import { ChartAreaInteractive } from "@/components/chart-area-interactive"
import { DataTable } from "@/components/data-table"
import { SectionCards } from "@/components/section-cards"
import { getOverview, type OverviewRange } from "@/lib/api-server"
import { requireSession, sessionCookieHeader } from "@/lib/session"

import data from "./data.json"

const allowedRanges: OverviewRange[] = ["7d", "30d", "90d"]

function parseRange(raw: string | undefined): OverviewRange {
  return allowedRanges.includes(raw as OverviewRange) ? (raw as OverviewRange) : "7d"
}

export default async function DashboardPage({
  searchParams,
}: {
  searchParams: Promise<{ range?: string }>
}) {
  await requireSession()
  const { range: raw } = await searchParams
  const range = parseRange(raw)
  const cookie = await sessionCookieHeader()
  const overview = await getOverview(range, cookie)

  return (
    <>
      <SectionCards data={overview} />
      <div className="px-4 lg:px-6">
        <ChartAreaInteractive data={overview.clicks_by_day} range={range} />
      </div>
      <DataTable data={data} />
    </>
  )
}