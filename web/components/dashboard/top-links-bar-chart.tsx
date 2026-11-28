"use client"

import { Bar, BarChart, XAxis, YAxis } from "recharts"

import { EmptyState } from "@/components/dashboard/empty-state"
import {
  Card,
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
import type { Overview } from "@/lib/api-server"

const chartConfig = {
  clicks: {
    label: "Clicks",
    color: "var(--chart-1)",
  },
} satisfies ChartConfig

function shortLabel(label: string) {
  return label.length > 12 ? `${label.slice(0, 12)}…` : label
}

export function TopLinksBarChart({ data }: { data: Overview["top_links"] }) {
  if (data.length === 0) {
    return (
      <Card className="@container/card">
        <CardHeader>
          <CardTitle>Top links</CardTitle>
          <CardDescription>The five links with the most clicks.</CardDescription>
        </CardHeader>
        <CardContent>
          <EmptyState title="No clicks yet">
            Share a link and it will show up here once people follow it.
          </EmptyState>
        </CardContent>
      </Card>
    )
  }

  const rows = data.map((row) => ({
    label: row.title || row.slug,
    clicks: row.clicks,
  }))

  return (
    <Card className="@container/card">
      <CardHeader>
        <CardTitle>Top links</CardTitle>
        <CardDescription>The five links with the most clicks.</CardDescription>
      </CardHeader>
      <CardContent>
        <ChartContainer config={chartConfig} className="aspect-auto h-[260px] w-full">
          <BarChart data={rows} layout="vertical" margin={{ left: 4, right: 12 }}>
            <XAxis type="number" dataKey="clicks" hide />
            <YAxis
              type="category"
              dataKey="label"
              tickLine={false}
              axisLine={false}
              width={104}
              tickFormatter={shortLabel}
            />
            <ChartTooltip
              cursor={false}
              content={<ChartTooltipContent labelKey="label" indicator="line" />}
            />
            <Bar dataKey="clicks" fill="var(--color-clicks)" radius={5} barSize={18} />
          </BarChart>
        </ChartContainer>
      </CardContent>
    </Card>
  )
}