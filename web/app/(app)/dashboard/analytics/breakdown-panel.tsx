import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"

const number = new Intl.NumberFormat("en-US")

export function BreakdownPanel({
  title,
  rows,
  renderName,
}: {
  title: string
  rows: { name: string; clicks: number }[]
  renderName: (name: string) => string
}) {
  // The bar is a share of the biggest row, not of the total, so the top row
  // always spans the track and the ranking reads at a glance.
  const max = rows.reduce((top, row) => Math.max(top, row.clicks), 0)

  return (
    <Card className="@container/card">
      <CardHeader>
        <CardTitle>{title}</CardTitle>
        <CardDescription>Clicks by {title.toLowerCase()}</CardDescription>
      </CardHeader>
      <CardContent>
        {rows.length === 0 ? (
          <p className="text-muted-foreground text-sm">No clicks in this range.</p>
        ) : (
          <ul className="flex flex-col gap-3">
            {rows.map((row) => (
              <li key={row.name} className="flex flex-col gap-1">
                <div className="flex items-baseline justify-between gap-3">
                  <span className="truncate text-sm" title={row.name}>
                    {renderName(row.name)}
                  </span>
                  <span className="shrink-0 text-sm tabular-nums">
                    {number.format(row.clicks)}
                  </span>
                </div>
                <span
                  aria-hidden
                  className="bg-foreground/10 h-1.5 w-full overflow-hidden rounded-full"
                >
                  <span
                    className="bg-foreground/30 block h-full rounded-full"
                    style={{ width: `${(row.clicks / max) * 100}%` }}
                  />
                </span>
              </li>
            ))}
          </ul>
        )}
      </CardContent>
    </Card>
  )
}
