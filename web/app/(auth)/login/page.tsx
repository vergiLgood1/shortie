import Link from "next/link"
import { redirect } from "next/navigation"

import { getSession } from "@/lib/session"
import { safeNextPath } from "@/lib/next-path"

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
    <div className="flex flex-col gap-4">
      <div className="flex flex-col gap-1">
        <h1 className="text-2xl font-semibold tracking-tight">Sign in</h1>
        <p className="text-muted-foreground text-sm">
          Use the email and password you signed up with.
        </p>
      </div>
      {params.account === "deleted" ? (
        <p className="text-muted-foreground text-sm">Your account was deleted.</p>
      ) : null}
      <LoginForm next={next} />
      <p className="text-muted-foreground text-sm">
        No account yet?{" "}
        <Link href="/signup" className="text-foreground underline underline-offset-4">
          Create one
        </Link>
        .
      </p>
      <p className="text-muted-foreground text-sm">
        Forgot the password?{" "}
        <Link
          href="/forgot-password"
          className="text-foreground underline underline-offset-4"
        >
          Reset it
        </Link>
        .
      </p>
    </div>
  )
}