import { Card, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { getAllLinks } from "@/lib/api-server"
import { requireSession, sessionCookieHeader } from "@/lib/session"

import { QrGrid } from "./qr-grid"

export const metadata = { title: "QR codes" }

export default async function QrCodesPage() {
  await requireSession()
  const cookie = await sessionCookieHeader()
  const links = await getAllLinks(cookie).catch(() => null)

  if (!links) {
    return (
      <div className="px-4 lg:px-6">
        <Card>
          <CardHeader>
            <CardTitle>Could not load your links</CardTitle>
            <CardDescription>
              The API did not answer. Reload the page to try again.
            </CardDescription>
          </CardHeader>
        </Card>
      </div>
    )
  }

  // A disabled link redirects nowhere, so its code would be a dead end.
  const enabled = links.filter((link) => !link.disabled)

  return (
    <div className="flex flex-col gap-4 px-4 lg:px-6">
      <p className="text-muted-foreground text-sm">
        One code per enabled link. Disabled links are hidden because their
        redirect is off.
      </p>
      <QrGrid links={enabled} />
    </div>
  )
}
