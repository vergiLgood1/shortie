import { AuthPanel } from "@/components/auth/auth-panel"
import { Card, CardContent } from "@/components/ui/card"
import { cn } from "@/lib/utils"

/**
 * The card every auth screen sits in: content column on the left, illustration
 * on the right once there is room for two columns.
 */
export function AuthCard({
  className,
  children,
}: {
  className?: string
  children: React.ReactNode
}) {
  return (
    <Card className="overflow-hidden p-0">
      <CardContent className="grid p-0 md:grid-cols-2">
        <div className={cn("flex flex-col gap-4 p-6 md:p-8", className)}>
          {children}
        </div>
        <AuthPanel />
      </CardContent>
    </Card>
  )
}
