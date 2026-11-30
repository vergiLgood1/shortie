"use client"

import { useRouter } from "next/navigation"
import { toast } from "sonner"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { ApiClientError, updateLink } from "@/lib/api-client"
import type {
  HealthItem,
  HealthReason,
  LinkHealth,
  OverviewRange,
} from "@/lib/api-server"

const number = new Intl.NumberFormat("en-US")

const reasonLabel: Record<HealthReason, string> = {
  reported: "Reported",
  duplicate: "Duplicate destination",
  no_clicks: "No clicks",
}

const rangeLabel: Record<OverviewRange, string> = {
  "7d": "Last 7 days",
  "30d": "Last 30 days",
  "90d": "Last 3 months",
}

// Clicks are stored in UTC and the page is rendered on the server, so the
// formatter is pinned rather than reading the runtime zone.
function formatWhen(value: string): string {
  return new Date(value).toLocaleDateString("en-US", {
    timeZone: "UTC",
    month: "short",
    day: "numeric",
    year: "numeric",
  })
}

function errorMessage(err: unknown, fallback: string): string {
  return err instanceof ApiClientError ? err.message : fallback
}

function Stat({
  label,
  value,
  footer,
}: {
  label: string
  value: number
  footer: string
}) {
  return (
    <Card className="@container/card">
      <CardHeader>
        <CardDescription>{label}</CardDescription>
        <CardTitle className="text-2xl font-semibold tabular-nums @[250px]/card:text-3xl">
          {number.format(value)}
        </CardTitle>
      </CardHeader>
      <CardFooter className="text-muted-foreground text-sm">{footer}</CardFooter>
    </Card>
  )
}

function ReasonChips({ item }: { item: HealthItem }) {
  return (
    <div className="flex flex-col gap-1">
      <div className="flex flex-wrap gap-1">
        {item.reasons.map((reason) => (
          <Badge key={reason} variant="outline">
            {reasonLabel[reason]}
          </Badge>
        ))}
      </div>
      {item.duplicate_slugs.length > 0 ? (
        <p className="text-muted-foreground text-xs">
          Same destination as /{item.duplicate_slugs.join(", /")}
        </p>
      ) : null}
    </div>
  )
}

export function HealthTable({
  data,
  range,
}: {
  data: LinkHealth
  range: OverviewRange
}) {
  const router = useRouter()

  function selectRange(next: string | null) {
    if (next && next !== range) {
      router.push(`/dashboard/link-health?range=${next}`, { scroll: false })
    }
  }

  function disable(item: HealthItem) {
    toast.promise(updateLink(item.id, { disabled: true }), {
      loading: "Disabling link",
      success: () => {
        router.refresh()
        return `/${item.slug} disabled`
      },
      error: (err) => errorMessage(err, "Could not disable the link"),
    })
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="grid grid-cols-1 gap-4 px-4 lg:px-6 @xl/main:grid-cols-2 @5xl/main:grid-cols-4 *:data-[slot=card]:bg-linear-to-t *:data-[slot=card]:from-primary/5 *:data-[slot=card]:to-card *:data-[slot=card]:shadow-xs dark:*:data-[slot=card]:bg-card">
        <Stat
          label={`Human clicks, ${range}`}
          value={data.human_clicks}
          footer="Bots are counted separately"
        />
        <Stat label={`Bots, ${range}`} value={data.bot_clicks} footer="Excluded from every human number" />
        <Stat
          label="Links checked"
          value={data.links_active}
          footer={`${number.format(data.links_disabled)} disabled, excluded`}
        />
        <Stat
          label="Needs attention"
          value={data.attention_total}
          footer={
            data.items_truncated
              ? `Showing the first ${number.format(data.items.length)} of ${number.format(data.attention_total)}`
              : "One row per finding"
          }
        />
      </div>

      <div className="px-4 lg:px-6">
        <Card className="py-0">
          <CardHeader className="flex flex-col gap-3 border-b py-4 sm:flex-row sm:items-center sm:justify-between">
            <div className="flex flex-col gap-1">
              <CardTitle>Needs attention</CardTitle>
              <CardDescription>
                {rangeLabel[range]}. Disabled links are not checked.
              </CardDescription>
            </div>
            <ToggleGroup
              multiple={false}
              value={[range]}
              onValueChange={(value) => selectRange(value[0] ?? null)}
              variant="outline"
              aria-label="Select a range"
              className="hidden *:data-[slot=toggle-group-item]:px-3! sm:flex"
            >
              <ToggleGroupItem value="7d">7d</ToggleGroupItem>
              <ToggleGroupItem value="30d">30d</ToggleGroupItem>
              <ToggleGroupItem value="90d">90d</ToggleGroupItem>
            </ToggleGroup>
            <Select value={range} onValueChange={selectRange}>
              <SelectTrigger className="w-40 sm:hidden" size="sm" aria-label="Select a range">
                <SelectValue placeholder={rangeLabel[range]} />
              </SelectTrigger>
              <SelectContent className="rounded-xl">
                <SelectItem value="7d" className="rounded-lg">
                  Last 7 days
                </SelectItem>
                <SelectItem value="30d" className="rounded-lg">
                  Last 30 days
                </SelectItem>
                <SelectItem value="90d" className="rounded-lg">
                  Last 3 months
                </SelectItem>
              </SelectContent>
            </Select>
          </CardHeader>

          <CardContent className="px-0">
            {data.items.length === 0 ? (
              <p className="text-muted-foreground px-6 py-10 text-center text-sm">
                Nothing needs attention in this range.
              </p>
            ) : (
              <>
                <Table className="hidden md:table">
                  <TableHeader>
                    <TableRow>
                      <TableHead className="pl-6">Link</TableHead>
                      <TableHead>Reason</TableHead>
                      <TableHead className="text-right">Clicks</TableHead>
                      <TableHead className="text-right">Last click</TableHead>
                      <TableHead className="pr-6 text-right">Action</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {data.items.map((item) => (
                      <TableRow key={item.id}>
                        <TableCell className="pl-6">
                          <div className="flex flex-col gap-0.5">
                            <span className="font-mono text-sm">/{item.slug}</span>
                            {item.title ? (
                              <span className="text-muted-foreground text-xs">
                                {item.title}
                              </span>
                            ) : null}
                          </div>
                        </TableCell>
                        <TableCell>
                          <ReasonChips item={item} />
                        </TableCell>
                        <TableCell className="text-right tabular-nums">
                          {number.format(item.clicks)}
                        </TableCell>
                        <TableCell className="text-right tabular-nums">
                          {item.last_clicked_at ? formatWhen(item.last_clicked_at) : "—"}
                        </TableCell>
                        <TableCell className="pr-6 text-right">
                          <Button size="sm" variant="outline" onClick={() => disable(item)}>
                            Disable
                          </Button>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>

                <ul className="divide-y md:hidden">
                  {data.items.map((item) => (
                    <li key={item.id} className="flex flex-col gap-2 px-4 py-3">
                      <div className="flex items-start justify-between gap-3">
                        <div className="flex min-w-0 flex-col gap-0.5">
                          <span className="font-mono text-sm">/{item.slug}</span>
                          {item.title ? (
                            <span className="text-muted-foreground truncate text-xs">
                              {item.title}
                            </span>
                          ) : null}
                        </div>
                        <Button
                          size="sm"
                          variant="outline"
                          className="shrink-0"
                          onClick={() => disable(item)}
                        >
                          Disable
                        </Button>
                      </div>
                      <ReasonChips item={item} />
                      <div className="text-muted-foreground flex gap-4 text-xs tabular-nums">
                        <span>{number.format(item.clicks)} clicks</span>
                        <span>
                          {item.last_clicked_at
                            ? `last ${formatWhen(item.last_clicked_at)}`
                            : "never clicked"}
                        </span>
                      </div>
                    </li>
                  ))}
                </ul>
              </>
            )}
          </CardContent>
          {data.items_truncated ? (
            <CardFooter className="text-muted-foreground border-t py-3 text-xs">
              Showing the first 100 rows. Fix the ones above, then reload.
            </CardFooter>
          ) : null}
        </Card>
      </div>
    </div>
  )
}
