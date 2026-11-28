import Link from "next/link"

import { CreateLinkDialog } from "@/components/links/create-link-dialog"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import type { Overview } from "@/lib/api-server"

const dateFormat = new Intl.DateTimeFormat("en-US", {
  month: "short",
  day: "numeric",
  year: "numeric",
  timeZone: "UTC",
})

export function RecentLinksTable({
  links,
  canCreate,
}: {
  links: Overview["recent_links"]
  canCreate: boolean
}) {
  return (
    <Card className="@container/card">
      <CardHeader>
        <CardTitle>Recent links</CardTitle>
        <CardDescription>
          The five newest. Manage everything on the{" "}
          <Link href="/dashboard/links" className="underline underline-offset-4">
            links page
          </Link>
          .
        </CardDescription>
      </CardHeader>
      <CardContent>
        {links.length === 0 ? (
          <div className="flex flex-col items-center gap-2 rounded-lg border border-dashed px-6 py-10 text-center">
            <p className="font-medium">You have not created a link yet</p>
            <p className="text-muted-foreground max-w-sm text-sm">
              Pick a destination and Shortie makes the short link.
            </p>
            <CreateLinkDialog disabled={!canCreate} label="Create your first link" />
          </div>
        ) : (
          <div className="overflow-hidden rounded-xl ring-1 ring-border">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Short link</TableHead>
                  <TableHead className="hidden sm:table-cell">Destination</TableHead>
                  <TableHead className="text-right">Clicks</TableHead>
                  <TableHead className="hidden md:table-cell">Created</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {links.map((link) => (
                  <TableRow key={link.id} className="relative">
                    <TableCell>
                      <Link
                        href="/dashboard/links"
                        className="font-mono text-sm after:absolute after:inset-0 hover:underline"
                      >
                        /{link.slug}
                      </Link>
                    </TableCell>
                    <TableCell className="hidden max-w-[24rem] sm:table-cell">
                      <span
                        className="block truncate text-muted-foreground"
                        title={link.destination}
                      >
                        {link.title || link.destination}
                      </span>
                    </TableCell>
                    <TableCell className="text-right tabular-nums">
                      {link.click_count}
                    </TableCell>
                    <TableCell className="hidden whitespace-nowrap text-muted-foreground tabular-nums md:table-cell">
                      {dateFormat.format(new Date(link.created_at))}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>
        )}
      </CardContent>
    </Card>
  )
}