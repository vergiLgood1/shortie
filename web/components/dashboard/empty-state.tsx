import type { ReactNode } from "react"

// A block that has nothing to plot still has to say why. An empty frame reads
// as a broken chart.
export function EmptyState({
  icon,
  title,
  children,
}: {
  icon?: ReactNode
  title: string
  children?: ReactNode
}) {
  return (
    <div className="flex min-h-48 flex-col items-center justify-center gap-2 rounded-lg border border-dashed px-6 py-10 text-center">
      {icon ? <div className="text-muted-foreground">{icon}</div> : null}
      <p className="font-medium">{title}</p>
      {children ? (
        <div className="text-muted-foreground max-w-sm text-sm">{children}</div>
      ) : null}
    </div>
  )
}