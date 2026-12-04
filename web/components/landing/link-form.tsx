"use client"

import { useId, useState } from "react"
import { useRouter } from "next/navigation"
import { ArrowRightIcon, Link2Icon } from "lucide-react"

// Redirects are public, so the hero can do something real without an account:
// paste a short link, get sent to it. Creating one is the part that needs a login.
function shortPath(input: string): string | null {
  let candidate = input.trim()
  if (!candidate) return null
  if (/^https?:\/\//i.test(candidate)) {
    try {
      candidate = new URL(candidate).pathname
    } catch {
      return null
    }
  }
  const withoutQuery = candidate.split(/[?#]/)[0]
  const slug = withoutQuery.split("/").filter(Boolean).pop() ?? ""
  if (!/^[a-z0-9_-]{1,64}$/i.test(slug)) return null
  return `/${slug}`
}

export function LinkForm({
  microcopy,
  autoFocus = false,
}: {
  microcopy: React.ReactNode
  autoFocus?: boolean
}) {
  const router = useRouter()
  const errorId = useId()
  const [value, setValue] = useState("")
  const [error, setError] = useState("")

  function submit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const path = shortPath(value)
    if (!path) {
      setError("That does not look like a short link. Try /spring-sale.")
      return
    }
    setError("")
    router.push(path)
  }

  return (
    <form onSubmit={submit} noValidate className="mx-auto w-full max-w-[600px]">
      <div className="relative">
        <Link2Icon
          aria-hidden="true"
          className="pointer-events-none absolute top-1/2 left-5 size-[18px] -translate-y-1/2 text-[#6b665f]"
        />
        <input
          name="shortLink"
          autoFocus={autoFocus}
          value={value}
          onChange={(event) => {
            setValue(event.target.value)
            if (error) setError("")
          }}
          placeholder="Paste a short link"
          aria-label="Short link to open"
          aria-invalid={error ? true : undefined}
          aria-describedby={errorId}
          className="h-14 w-full rounded-lg bg-[#fcfbf4] pr-[61px] pl-[52px] text-[16px] text-[#2b2927] shadow-[0_14px_40px_-30px_rgba(43,41,39,0.55)] outline-none ring-1 ring-[#2b2927]/10 transition-shadow placeholder:text-[#6b665f]/80 focus-visible:ring-2 focus-visible:ring-primary/60 sm:text-[17px]"
        />
        <button
          type="submit"
          aria-label="Open link"
          className="absolute top-1.5 right-1.5 flex size-11 items-center justify-center rounded-md bg-primary text-primary-foreground transition-colors hover:bg-primary/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[#2b2927] focus-visible:ring-offset-2 focus-visible:ring-offset-[#fcfbf4]"
        >
          <ArrowRightIcon className="size-[18px]" aria-hidden="true" />
        </button>
      </div>

      <p
        id={errorId}
        role="alert"
        className="min-h-5 pt-1.5 text-center text-[13px] text-[#a13524]"
      >
        {error}
      </p>

      <p className="mt-1 text-center text-[14px] leading-5 text-[#6b665f]">{microcopy}</p>
    </form>
  )
}
