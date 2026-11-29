import { Card, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { getLinkHealth, type OverviewRange } from "@/lib/api-server"
import { requireSession, sessionCookieHeader } from "@/lib/session"

import { HealthTable } from "./health-table"

const allowedRanges: OverviewRange[] = ["7d", "30d", "90d"]

function parseRange(raw: string | undefined): OverviewRange {
  return allowedRanges.includes(raw as OverviewRange) ? (raw as OverviewRange) : "7d"
}

export const metadata = { title: "Link health" }

export default async function LinkHealthPage({
  searchParams,
}: {
  searchParams: Promise<{ range?: string }>
}) {
  await requireSession()
  const { range: raw } = await searchParams
  const range = parseRange(raw)
  const cookie = await sessionCookieHeader()

  const data = await getLinkHealth(range, cookie).catch(() => null)

  if (!data) {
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

  return <HealthTable data={data} range={range} />
}
