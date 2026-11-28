import Link from "next/link"
import { redirect } from "next/navigation"

import { getSession } from "@/lib/session"

import { SignupForm } from "./signup-form"

export default async function SignupPage() {
  if (await getSession()) redirect("/dashboard")

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-col gap-1">
        <h1 className="text-2xl font-semibold tracking-tight">Create an account</h1>
        <p className="text-muted-foreground text-sm">
          You can look around right away. Confirm your email before creating links.
        </p>
      </div>
      <SignupForm />
      <p className="text-muted-foreground text-sm">
        Already have one?{" "}
        <Link href="/login" className="text-foreground underline underline-offset-4">
          Sign in
        </Link>
        .
      </p>
    </div>
  )
}