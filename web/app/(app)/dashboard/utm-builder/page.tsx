import { requireSession } from "@/lib/session"

import { UtmForm } from "./utm-form"

export const metadata = { title: "UTM builder" }

export default async function UtmBuilderPage() {
  const user = await requireSession()

  return (
    <div className="flex flex-col gap-4 px-4 lg:px-6">
      <p className="text-muted-foreground max-w-2xl text-sm">
        Tag a destination before you shorten it. Existing query parameters are
        kept; a parameter you set here replaces the one already in the URL.
      </p>
      <UtmForm canCreate={user.email_verified} />
    </div>
  )
}
