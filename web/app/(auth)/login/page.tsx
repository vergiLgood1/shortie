import { redirect } from "next/navigation"

import { safeNextPath } from "@/lib/next-path"
import { getSession } from "@/lib/session"

import { LoginForm } from "./login-form"

export default async function LoginPage({
  searchParams,
}: {
  searchParams: Promise<{ next?: string; account?: string }>
}) {
  if (await getSession()) redirect("/dashboard")

  const params = await searchParams
  const next = safeNextPath(params.next)

  return (
    <div className="flex w-full max-w-sm flex-col gap-4 md:max-w-4xl">
      {params.account === "deleted" ? (
        <p className="rounded-md bg-card px-3.5 py-2.5 text-sm text-muted-foreground ring-1 ring-foreground/10">
          Your account was deleted.
        </p>
      ) : null}
      <LoginForm next={next} />
    </div>
  )
}
