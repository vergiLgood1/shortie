"use client"

import { useRouter } from "next/navigation"
import { Area, AreaChart, CartesianGrid, XAxis, YAxis } from "recharts"

import { EmptyState } from "@/components/dashboard/empty-state"
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import {
  ChartContainer,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from "@/components/ui/chart"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import type { Overview, OverviewRange } from "@/lib/api-server"

const chartConfig = {
  clicks: {
    label: "Clicks",
    color: "var(--chart-1)",
  },
} satisfies ChartConfig

const ranges: { value: OverviewRange; label: string }[] = [
  { value: "7d", label: "7d" },
  { value: "30d", label: "30d" },
  { value: "90d", label: "90d" },
]

const dayFormat = new Intl.DateTimeFormat("en-US", {
  month: "short",
  day: "numeric",
  timeZone: "UTC",
})

function formatDay(day: string) {
  return dayFormat.format(new Date(`${day}T00:00:00Z`))
}

export function ClicksAreaChart({ data, range }: { data: Overview; range: OverviewRange }) {
  const router = useRouter()
  const empty = data.clicks_by_day.every((day) => day.clicks === 0)

  return (
    <Card className="@container/card">
      <CardHeader>
        <CardTitle>Clicks per day</CardTitle>
        <CardDescription>
          Human clicks only. Bots have their own card and never reach this line.
        </CardDescription>
        <CardAction>
          <ToggleGroup
            multiple={false}
            value={[range]}
            onValueChange={(value) => {
              const next = value[0] as OverviewRange | undefined
              if (!next || next === range) return
              router.replace(`/dashboard?range=${next}`)
            }}
            variant="outline"
          >
            {ranges.map((item) => (
              <ToggleGroupItem key={item.value} value={item.value} className="px-3">
                {item.label}
              </ToggleGroupItem>
            ))}
          </ToggleGroup>
        </CardAction>
      </CardHeader>
      <CardContent className="px-2 pt-4 sm:px-6 sm:pt-6">
        {empty ? (
          <EmptyState title="No clicks in this range yet">
            Share a short link and the first clicks will show up here.
          </EmptyState>
        ) : (
          <ChartContainer config={chartConfig} className="aspect-auto h-[260px] w-full">
            <AreaChart data={data.clicks_by_day}>
              <defs>
                <linearGradient id="fillClicks" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="5%" stopColor="var(--color-clicks)" stopOpacity={0.9} />
                  <stop offset="95%" stopColor="var(--color-clicks)" stopOpacity={0.05} />
                </linearGradient>
              </defs>
              <CartesianGrid vertical={false} />
              <XAxis
                dataKey="day"
                tickLine={false}
                axisLine={false}
                tickMargin={8}
                minTickGap={32}
                tickFormatter={formatDay}
              />
              <YAxis
                hide
                width={36}
                tickLine={false}
                axisLine={false}
                allowDecimals={false}
              />
              <ChartTooltip
                cursor={false}
                content={
                  <ChartTooltipContent
                    labelFormatter={(value) => formatDay(String(value))}
                    indicator="line"
                  />
                }
              />
              <Area
                dataKey="clicks"
                type="monotone"
                fill="url(#fillClicks)"
                stroke="var(--color-clicks)"
                strokeWidth={2}
              />
            </AreaChart>
          </ChartContainer>
        )}
      </CardContent>
    </Card>
  )
}