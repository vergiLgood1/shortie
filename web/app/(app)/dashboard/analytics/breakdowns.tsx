"use client"

import type { ReactNode } from "react"
import {
  Bar,
  BarChart,
  Cell,
  LabelList,
  Pie,
  PieChart,
  PolarAngleAxis,
  RadialBar,
  RadialBarChart,
  XAxis,
  YAxis,
} from "recharts"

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
import type { LinkStats } from "@/lib/api-server"
import { countryName } from "@/lib/countries"
import { deviceLabels } from "@/lib/devices"

type Row = LinkStats["top_referrers"][number]

type Slice = {
  name: string
  label: string
  clicks: number
  fill: string
}

const number = new Intl.NumberFormat("en-US")

// Three charts share one row, so a long referrer host has to give way rather
// than push the bar out of the card. The full value is in the tooltip.
function shorten(value: string): string {
  return value.length > 14 ? `${value.slice(0, 13)}…` : value
}

// A block that has nothing to plot still has to say why. A titled frame with a
// silent chart reads as broken.
function Panel({
  title,
  description,
  rows,
  children,
}: {
  title: string
  description: string
  rows: unknown[]
  children: ReactNode
}) {
  return (
    <Card className="@container/card">
      <CardHeader>
        <CardTitle>{title}</CardTitle>
        <CardDescription>{description}</CardDescription>
      </CardHeader>
      <CardContent>
        {rows.length === 0 ? (
          <EmptyState title="No clicks in this range">
            Nothing was clicked here between these dates.
          </EmptyState>
        ) : (
          children
        )}
      </CardContent>
    </Card>
  )
}

// The ranking under a donut or a ring chart. Recharts' own legend hands its
// payload back reversed, so it would read smallest first; this list keeps the
// ranked order and the counts visible instead of hiding them in a tooltip.
function RankedLegend({ items }: { items: Slice[] }) {
  return (
    <ul className="mt-3 flex flex-col gap-1.5">
      {items.map((item) => (
        <li key={item.name} className="flex items-center gap-2 text-xs">
          <span
            aria-hidden
            className="size-2 shrink-0 rounded-[2px]"
            style={{ background: item.fill }}
          />
          <span className="text-muted-foreground truncate">{item.label}</span>
          <span className="ml-auto tabular-nums">{number.format(item.clicks)}</span>
        </li>
      ))}
    </ul>
  )
}

const barConfig = {
  clicks: { label: "Clicks", color: "var(--chart-1)" },
} satisfies ChartConfig

function sliceConfig(slices: Slice[]): ChartConfig {
  return Object.fromEntries(
    slices.map((slice) => [slice.name, { label: slice.label, color: slice.fill }]),
  )
}

export function ReferrerBreakdown({ rows }: { rows: Row[] }) {
  const data = rows.map((row) => ({
    name: row.name === "direct" ? "Direct" : row.name,
    clicks: row.clicks,
  }))

  return (
    <Panel title="Referrer" description="Clicks by referrer" rows={rows}>
      <ChartContainer config={barConfig} className="h-[220px] w-full">
        <BarChart
          accessibilityLayer
          data={data}
          layout="vertical"
          margin={{ left: 0, right: 12, top: 4, bottom: 4 }}
        >
          <XAxis type="number" hide domain={[0, (max: number) => max * 1.2]} />
          <YAxis
            type="category"
            dataKey="name"
            width={104}
            tickLine={false}
            axisLine={false}
            tickFormatter={shorten}
            tick={{ fontSize: 12, fill: "var(--muted-foreground)" }}
          />
          <ChartTooltip
            cursor={false}
            content={<ChartTooltipContent indicator="dot" />}
          />
          <Bar dataKey="clicks" fill="var(--color-clicks)" radius={4}>
            <LabelList
              dataKey="clicks"
              position="right"
              offset={6}
              fill="var(--foreground)"
              fontSize={12}
            />
          </Bar>
        </BarChart>
      </ChartContainer>
    </Panel>
  )
}

export function CountryBreakdown({ rows }: { rows: Row[] }) {
  const slices: Slice[] = rows.map((row, index) => ({
    name: row.name,
    label: countryName(row.name),
    clicks: row.clicks,
    fill: `var(--chart-${index + 1})`,
  }))

  return (
    <Panel title="Country" description="Clicks by country" rows={rows}>
      <ChartContainer
        config={sliceConfig(slices)}
        className="mx-auto aspect-square h-[180px]"
      >
        <PieChart>
          <ChartTooltip
            cursor={false}
            content={<ChartTooltipContent nameKey="name" indicator="dot" />}
          />
          <Pie
            data={slices}
            dataKey="clicks"
            nameKey="name"
            innerRadius={48}
            strokeWidth={2}
          >
            {slices.map((slice) => (
              <Cell key={slice.name} fill={slice.fill} />
            ))}
          </Pie>
        </PieChart>
      </ChartContainer>
      <RankedLegend items={slices} />
    </Panel>
  )
}

export function DeviceBreakdown({ rows }: { rows: Row[] }) {
  const slices: Slice[] = rows.map((row, index) => ({
    name: row.name,
    label: deviceLabels[row.name] ?? row.name,
    clicks: row.clicks,
    fill: `var(--chart-${index + 1})`,
  }))
  const max = slices.reduce((top, slice) => Math.max(top, slice.clicks), 0)

  return (
    <Panel title="Device" description="Clicks by device" rows={rows}>
      <ChartContainer
        config={sliceConfig(slices)}
        className="mx-auto aspect-square h-[180px]"
      >
        <RadialBarChart
          data={slices}
          innerRadius={28}
          outerRadius={82}
          startAngle={90}
          endAngle={-270}
        >
          <PolarAngleAxis
            type="number"
            domain={[0, max]}
            tick={false}
            axisLine={false}
          />
          <ChartTooltip
            cursor={false}
            content={<ChartTooltipContent nameKey="name" indicator="dot" />}
          />
          <RadialBar dataKey="clicks" background cornerRadius={4}>
            {slices.map((slice) => (
              <Cell key={slice.name} fill={slice.fill} />
            ))}
          </RadialBar>
        </RadialBarChart>
      </ChartContainer>
      <RankedLegend items={slices} />
    </Panel>
  )
}
