"use client"

import { useState } from "react"
import Link from "next/link"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import { readError } from "@/lib/errors"

export function ReportForm() {
  const [pending, setPending] = useState(false)
  const [error, setError] = useState("")
  const [sent, setSent] = useState(false)

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const form = new FormData(event.currentTarget)
    setPending(true)
    setError("")

    const res = await fetch("/api/report", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({
        slug: String(form.get("slug") ?? "").trim(),
        reason: String(form.get("reason") ?? "").trim(),
        reporter_email: String(form.get("reporter_email") ?? "").trim(),
      }),
    })

    if (!res.ok) {
      setError((await readError(res)).error.message)
      setPending(false)
      return
    }

    setSent(true)
    setPending(false)
  }

  if (sent) {
    return (
      <p className="text-sm" role="status">
        Report received. A human reads every report before acting on it.
      </p>
    )
  }

  return (
    <form onSubmit={onSubmit} className="flex flex-col gap-4">
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="slug">Short link slug</Label>
        <Input
          id="slug"
          name="slug"
          required
          minLength={1}
          maxLength={32}
          autoComplete="off"
          autoCapitalize="none"
          spellCheck={false}
          placeholder="launch"
          aria-describedby="slug-hint"
        />
        <p id="slug-hint" className="text-muted-foreground text-xs">
          The part after the slash. For a link that ends in /launch, type launch.
        </p>
      </div>

      <div className="flex flex-col gap-1.5">
        <Label htmlFor="reason">What is wrong with it</Label>
        <Textarea
          id="reason"
          name="reason"
          required
          minLength={3}
          maxLength={1000}
          rows={5}
          placeholder="It points to a phishing page."
        />
      </div>

      <div className="flex flex-col gap-1.5">
        <Label htmlFor="reporter_email">Your email (optional)</Label>
        <Input
          id="reporter_email"
          name="reporter_email"
          type="email"
          maxLength={254}
          autoComplete="email"
          placeholder="you@example.com"
          aria-describedby="email-hint"
        />
        <p id="email-hint" className="text-muted-foreground text-xs">
          Only used if we need to ask a follow-up question.
        </p>
      </div>

      {error ? (
        <p role="alert" className="text-destructive text-sm">
          {error}
        </p>
      ) : null}

      <Button type="submit" disabled={pending}>
        {pending ? "Sending..." : "Send report"}
      </Button>
      <p className="text-muted-foreground text-xs">
        You can also read the{" "}
        <Link href="/" className="text-foreground underline underline-offset-4">
          home page
        </Link>
        .
      </p>
    </form>
  )
}