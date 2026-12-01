import { Card, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { getLinkHealth } from "@/lib/api-server"
import { requireSession, sessionCookieHeader } from "@/lib/session"
import { resolveRange } from "@/lib/ranges.server"

import { HealthTable } from "./health-table"

export const metadata = { title: "Link health" }

export default async function LinkHealthPage({
  searchParams,
}: {
  searchParams: Promise<{ range?: string }>
}) {
  await requireSession()
  const { range: raw } = await searchParams
  const range = await resolveRange(raw)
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
