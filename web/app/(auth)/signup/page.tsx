import { redirect } from "next/navigation"

import { getSession } from "@/lib/session"

import { SignupForm } from "./signup-form"

export default async function SignupPage() {
  if (await getSession()) redirect("/dashboard")

  return (
    <div className="w-full max-w-sm md:max-w-4xl">
      <SignupForm />
    </div>
  )
}
