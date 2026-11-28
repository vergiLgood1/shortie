import Link from "next/link"

import { Button } from "@/components/ui/button"
import { goFetch } from "@/lib/api-server"

type Outcome = "verified" | "expired" | "error" | "incomplete"

async function verify(token: string): Promise<Outcome> {
  const res = await goFetch("/api/auth/verify?token=" + encodeURIComponent(token), {
    headers: { accept: "application/json" },
  })

  if (res.ok) return "verified"

  try {
    const body = (await res.json()) as { error?: { code?: string } }
    if (body.error?.code === "invalid_token") return "expired"
  } catch {
    // Non-JSON answer: fall through to the generic state.
  }
  return "error"
}

const copy: Record<Outcome, { title: string; body: string }> = {
  verified: {
    title: "Email confirmed",
    body: "Your address is confirmed. You can create links now.",
  },
  expired: {
    title: "This link is expired or already used",
    body: "Sign in and request a new confirmation email from the banner on the dashboard.",
  },
  error: {
    title: "Could not confirm the email",
    body: "Something went wrong on our side. Try the link again in a minute.",
  },
  incomplete: {
    title: "This link is incomplete",
    body: "The confirmation link is missing its token. Open the link from the email again.",
  },
}

export default async function VerifyEmailPage({
  searchParams,
}: {
  searchParams: Promise<{ token?: string }>
}) {
  const { token } = await searchParams
  const outcome: Outcome = token ? await verify(token) : "incomplete"
  const { title, body } = copy[outcome]

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-col gap-1">
        <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
        <p className="text-muted-foreground text-sm">{body}</p>
      </div>
      {outcome === "verified" ? (
        <Button render={<Link href="/dashboard" />}>Go to the dashboard</Button>
      ) : (
        <Button variant="outline" render={<Link href="/login" />}>
          Sign in
        </Button>
      )}
    </div>
  )
}