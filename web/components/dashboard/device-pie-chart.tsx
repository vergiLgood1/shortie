"use client"

import { Cell, Pie, PieChart } from "recharts"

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
  ChartLegend,
  ChartLegendContent,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from "@/components/ui/chart"
import type { Overview } from "@/lib/api-server"

export const deviceLabels: Record<string, string> = {
  desktop: "Desktop",
  mobile: "Mobile",
  tablet: "Tablet",
  unknown: "Unknown",
}

export function DevicePieChart({ data }: { data: Overview["device_split"] }) {
  if (data.length === 0) {
    return (
      <Card className="@container/card">
        <CardHeader>
          <CardTitle>Clicks by device</CardTitle>
          <CardDescription>Human clicks only, from the User-Agent.</CardDescription>
        </CardHeader>
        <CardContent>
          <EmptyState title="No clicks in this range yet">
            The first click will tell us which device it came from.
          </EmptyState>
        </CardContent>
      </Card>
    )
  }

  const slices = data.map((row, index) => ({
    name: row.name,
    label: deviceLabels[row.name] ?? row.name,
    clicks: row.clicks,
    fill: `var(--chart-${index + 1})`,
  }))

  const config = Object.fromEntries(
    slices.map((slice) => [slice.name, { label: slice.label, color: slice.fill }]),
  ) satisfies ChartConfig

  return (
    <Card className="@container/card">
      <CardHeader>
        <CardTitle>Clicks by device</CardTitle>
        <CardDescription>Human clicks only, from the User-Agent.</CardDescription>
      </CardHeader>
      <CardContent>
        <ChartContainer config={config} className="mx-auto aspect-square h-[260px]">
          <PieChart>
            <ChartTooltip
              cursor={false}
              content={<ChartTooltipContent nameKey="name" indicator="dot" />}
            />
            <Pie
              data={slices}
              dataKey="clicks"
              nameKey="name"
              innerRadius={60}
              strokeWidth={2}
            >
              {slices.map((slice) => (
                <Cell key={slice.name} fill={slice.fill} />
              ))}
            </Pie>
            <ChartLegend content={<ChartLegendContent nameKey="name" />} />
          </PieChart>
        </ChartContainer>
      </CardContent>
    </Card>
  )
}