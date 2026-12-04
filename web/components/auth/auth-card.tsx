import { AuthPanel } from "@/components/auth/auth-panel"
import { Card, CardContent } from "@/components/ui/card"
import { cn } from "@/lib/utils"

/**
 * The card every auth screen sits in. Pass `panel` to add the illustration
 * column on the right once there is room for two columns; without it the card
 * stays single column.
 */
export function AuthCard({
  className,
  panel = false,
  children,
}: {
  className?: string
  panel?: boolean
  children: React.ReactNode
}) {
  return (
    <Card className="overflow-hidden p-0">
      <CardContent className={cn("grid p-0", panel && "md:grid-cols-2")}>
        <div className={cn("flex flex-col gap-4 p-6 md:p-8", className)}>
          {children}
        </div>
        {panel ? <AuthPanel /> : null}
      </CardContent>
    </Card>
  )
}
