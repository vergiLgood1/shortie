import { cookies } from "next/headers"

import { RANGE_COOKIE, parseRange } from "@/lib/ranges"
import { requireSession } from "@/lib/session"

import { SettingsForm } from "./settings-form"

export const metadata = { title: "Settings" }

export default async function SettingsPage() {
  await requireSession()
  const stored = (await cookies()).get(RANGE_COOKIE)?.value

  return (
    <div className="mx-auto flex w-full max-w-2xl flex-col gap-4 px-4 lg:px-6">
      <SettingsForm initialRange={parseRange(stored)} />
    </div>
  )
}
