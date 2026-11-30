import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { getBlockedDomains } from "@/lib/api-server"
import { requireSession, sessionCookieHeader } from "@/lib/session"

export const metadata = { title: "Safety" }

function formatDate(raw: string): string {
  return new Date(raw).toLocaleDateString("en-US", {
    timeZone: "UTC",
    year: "numeric",
    month: "short",
    day: "numeric",
  })
}

export default async function SafetyPage() {
  await requireSession()
  const cookie = await sessionCookieHeader()
  const domains = await getBlockedDomains(cookie).catch(() => null)

  if (!domains) {
    return (
      <div className="px-4 lg:px-6">
        <Card>
          <CardHeader>
            <CardTitle>Could not load the blocklist</CardTitle>
            <CardDescription>
              The API did not answer. Reload the page to try again.
            </CardDescription>
          </CardHeader>
        </Card>
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-4 px-4 lg:px-6">
      <Card>
        <CardHeader>
          <CardTitle>What Shortie refuses to shorten</CardTitle>
          <CardDescription>
            A blocked domain also blocks its subdomains. Links already stored are
            not rewritten; they simply cannot be created again.
          </CardDescription>
        </CardHeader>
      </Card>

      <Card className="py-0">
        <CardContent className="px-0">
          {domains.length === 0 ? (
            <p className="text-muted-foreground px-6 py-10 text-center text-sm">
              No domains are blocked.
            </p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead className="pl-6">Domain</TableHead>
                  <TableHead>Reason</TableHead>
                  <TableHead className="pr-6 text-right">Added</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {domains.map((entry) => (
                  <TableRow key={entry.domain}>
                    <TableCell className="pl-6 font-mono text-sm">{entry.domain}</TableCell>
                    <TableCell className="text-muted-foreground">
                      {entry.reason || "—"}
                    </TableCell>
                    <TableCell className="pr-6 text-right tabular-nums">
                      {formatDate(entry.created_at)}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
