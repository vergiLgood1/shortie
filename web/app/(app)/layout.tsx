import { AppSidebar } from "@/components/app-sidebar"
import { CommandPalette } from "@/components/command-palette"
import { SiteHeader } from "@/components/site-header"
import { UnverifiedBanner } from "@/components/unverified-banner"
import { SidebarInset, SidebarProvider } from "@/components/ui/sidebar"
import { requireSession } from "@/lib/session"

// The signed-in shell. requireSession() runs on the server before any child
// renders, so an expired cookie redirects without a client-side flash.
export default async function AppLayout({ children }: { children: React.ReactNode }) {
  const user = await requireSession()

  return (
    <SidebarProvider
      style={
        {
          "--sidebar-width": "calc(var(--spacing) * 72)",
          "--header-height": "calc(var(--spacing) * 12)",
        } as React.CSSProperties
      }
    >
      <AppSidebar variant="inset" user={user} />
      <SidebarInset>
        <SiteHeader />
        {user.email_verified ? null : <UnverifiedBanner email={user.email} />}
        <div className="flex flex-1 flex-col">
          <div className="@container/main flex flex-1 flex-col gap-2">
            <div className="flex flex-col gap-4 py-4 md:gap-6 md:py-6">{children}</div>
          </div>
        </div>
      </SidebarInset>
      <CommandPalette />
    </SidebarProvider>
  )
}