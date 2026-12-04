"use client"

import { useState } from "react"
import Link from "next/link"

import { Button } from "@/components/ui/button"

type Outcome = "verified" | "expired" | "error"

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
}

export function VerifyEmailForm({ token }: { token: string }) {
  const [pending, setPending] = useState(false)
  const [outcome, setOutcome] = useState<Outcome | null>(null)

  async function confirm() {
    setPending(true)

    const res = await fetch(
      "/api/auth/verify?token=" + encodeURIComponent(token),
      {
        headers: { accept: "application/json" },
      }
    )

    if (res.ok) {
      setOutcome("verified")
      setPending(false)
      return
    }

    try {
      const body = (await res.json()) as { error?: { code?: string } }
      setOutcome(body.error?.code === "invalid_token" ? "expired" : "error")
    } catch {
      setOutcome("error")
    }
    setPending(false)
  }

  if (outcome) {
    const { title, body } = copy[outcome]
    return (
      <div className="flex flex-col gap-4">
        <div className="flex flex-col items-center gap-2 text-center">
          <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
          <p className="text-sm text-muted-foreground">{body}</p>
        </div>
        {outcome === "verified" ? (
          <Button nativeButton={false} render={<Link href="/dashboard" />}>
            Go to the dashboard
          </Button>
        ) : (
          <Button
            variant="outline"
            nativeButton={false}
            render={<Link href="/login" />}
          >
            Sign in
          </Button>
        )}
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-col items-center gap-2 text-center">
        <h1 className="text-2xl font-semibold tracking-tight">
          Confirm your email
        </h1>
        <p className="text-sm text-muted-foreground">
          One click and this address is confirmed. The link works once.
        </p>
      </div>
      <Button onClick={confirm} disabled={pending}>
        {pending ? "Confirming..." : "Confirm this address"}
      </Button>
      <p className="text-center text-xs text-muted-foreground">
        Link already used or expired?{" "}
        <Link
          href="/login"
          className="text-foreground underline underline-offset-4"
        >
          Sign in
        </Link>{" "}
        and request a new one from the dashboard.
      </p>
    </div>
  )
}
