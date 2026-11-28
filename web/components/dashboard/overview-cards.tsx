import { ArrowDownIcon, ArrowUpIcon } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import {
  Card,
  CardAction,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import type { Overview } from "@/lib/api-server"

const number = new Intl.NumberFormat("en-US")

function Delta({ current, previous }: { current: number; previous: number }) {
  // A percentage of nothing is not a trend. With no clicks in the previous
  // window there is no baseline, so the card shows no badge at all.
  if (previous === 0) return null

  const change = ((current - previous) / previous) * 100
  const rounded = Math.abs(change) >= 10 ? Math.round(change) : Math.round(change * 10) / 10
  const up = change >= 0

  return (
    <Badge variant="outline" className="tabular-nums">
      {up ? <ArrowUpIcon /> : <ArrowDownIcon />}
      {up ? "+" : ""}
      {rounded}%
    </Badge>
  )
}

export function OverviewCards({ data }: { data: Overview }) {
  const disabled = Math.max(data.links_total - data.links_active, 0)
  const handled = data.clicks + data.bots
  const botShare = handled === 0 ? 0 : (data.bots / handled) * 100

  return (
    <div className="grid grid-cols-1 gap-4 px-4 *:data-[slot=card]:bg-linear-to-t *:data-[slot=card]:from-primary/5 *:data-[slot=card]:to-card *:data-[slot=card]:shadow-xs lg:px-6 @xl/main:grid-cols-2 @5xl/main:grid-cols-4 dark:*:data-[slot=card]:bg-card">
      <Card className="@container/card">
        <CardHeader>
          <CardDescription>Clicks, all time</CardDescription>
          <CardTitle className="text-2xl font-semibold tabular-nums @[250px]/card:text-3xl">
            {number.format(data.clicks_all_time)}
          </CardTitle>
        </CardHeader>
        <CardFooter className="flex-col items-start gap-1.5 text-sm">
          <p className="text-muted-foreground">Bots excluded from every count here.</p>
        </CardFooter>
      </Card>

      <Card className="@container/card">
        <CardHeader>
          <CardDescription>Clicks, last {data.range}</CardDescription>
          <CardTitle className="text-2xl font-semibold tabular-nums @[250px]/card:text-3xl">
            {number.format(data.clicks)}
          </CardTitle>
          <CardAction>
            <Delta current={data.clicks} previous={data.clicks_previous} />
          </CardAction>
        </CardHeader>
        <CardFooter className="flex-col items-start gap-1.5 text-sm">
          <p className="text-muted-foreground tabular-nums">
            {number.format(data.clicks_previous)} in the previous {data.range}
          </p>
        </CardFooter>
      </Card>

      <Card className="@container/card">
        <CardHeader>
          <CardDescription>Links</CardDescription>
          <CardTitle className="text-2xl font-semibold tabular-nums @[250px]/card:text-3xl">
            {number.format(data.links_total)}
          </CardTitle>
        </CardHeader>
        <CardFooter className="flex-col items-start gap-1.5 text-sm">
          <p className="text-muted-foreground tabular-nums">
            {number.format(data.links_active)} active, {number.format(disabled)} disabled
          </p>
        </CardFooter>
      </Card>

      <Card className="@container/card">
        <CardHeader>
          <CardDescription>Bot share, last {data.range}</CardDescription>
          <CardTitle className="text-2xl font-semibold tabular-nums @[250px]/card:text-3xl">
            {botShare.toFixed(1)}%
          </CardTitle>
        </CardHeader>
        <CardFooter className="flex-col items-start gap-1.5 text-sm">
          <p className="text-muted-foreground tabular-nums">
            {number.format(data.bots)} bot {data.bots === 1 ? "click" : "clicks"} in the
            last {data.range}
          </p>
        </CardFooter>
      </Card>
    </div>
  )
}