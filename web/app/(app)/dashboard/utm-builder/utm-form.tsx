"use client"

import * as React from "react"
import { toast } from "sonner"

import { CreateLinkDialog } from "@/components/links/create-link-dialog"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"

const utmFields = [
  { key: "utm_source", label: "Source", placeholder: "newsletter" },
  { key: "utm_medium", label: "Medium", placeholder: "email" },
  { key: "utm_campaign", label: "Campaign", placeholder: "launch" },
  { key: "utm_term", label: "Term", placeholder: "url shortener" },
  { key: "utm_content", label: "Content", placeholder: "header-link" },
] as const

type UtmKey = (typeof utmFields)[number]["key"]

type Composed = {
  url: string
  error: string | null
}

// searchParams.set replaces rather than appends, so a destination that already
// carries utm_source ends up with exactly one. Non-UTM parameters survive.
function compose(destination: string, values: Record<UtmKey, string>): Composed {
  const trimmed = destination.trim()
  if (!trimmed) return { url: "", error: null }

  let parsed: URL
  try {
    parsed = new URL(trimmed)
  } catch {
    return { url: "", error: "Enter a full URL, for example https://example.com/page" }
  }
  if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
    return { url: "", error: "Only http and https addresses can be shortened" }
  }

  for (const field of utmFields) {
    const value = values[field.key].trim()
    if (value) parsed.searchParams.set(field.key, value)
  }
  return { url: parsed.toString(), error: null }
}

const emptyValues: Record<UtmKey, string> = {
  utm_source: "",
  utm_medium: "",
  utm_campaign: "",
  utm_term: "",
  utm_content: "",
}

export function UtmForm({ canCreate }: { canCreate: boolean }) {
  const [destination, setDestination] = React.useState("")
  const [values, setValues] = React.useState<Record<UtmKey, string>>(emptyValues)

  const composed = compose(destination, values)

  function setField(key: UtmKey, value: string) {
    setValues((current) => ({ ...current, [key]: value }))
  }

  async function copyURL() {
    if (!composed.url) return
    try {
      await navigator.clipboard.writeText(composed.url)
      toast.success("Tagged URL copied")
    } catch {
      toast.error("Could not copy the URL")
    }
  }

  return (
    <div className="grid grid-cols-1 gap-4 xl:grid-cols-2">
      <Card>
        <CardHeader>
          <CardTitle>Destination and tags</CardTitle>
        </CardHeader>
        <CardContent className="flex flex-col gap-4">
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="utm-destination">Destination</Label>
            <Input
              id="utm-destination"
              type="url"
              inputMode="url"
              placeholder="https://example.com/page"
              value={destination}
              onChange={(event) => setDestination(event.target.value)}
              aria-invalid={composed.error ? true : undefined}
              aria-describedby={composed.error ? "utm-destination-error" : undefined}
            />
            {composed.error ? (
              <p id="utm-destination-error" role="alert" className="text-destructive text-xs">
                {composed.error}
              </p>
            ) : null}
          </div>

          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            {utmFields.map((field) => (
              <div key={field.key} className="flex flex-col gap-1.5">
                <Label htmlFor={field.key}>{field.label}</Label>
                <Input
                  id={field.key}
                  value={values[field.key]}
                  placeholder={field.placeholder}
                  onChange={(event) => setField(field.key, event.target.value)}
                />
              </div>
            ))}
          </div>
        </CardContent>
      </Card>

      <Card className="h-fit">
        <CardHeader>
          <CardTitle>Tagged URL</CardTitle>
        </CardHeader>
        <CardContent className="flex flex-col gap-4">
          {composed.url ? (
            <p className="bg-muted rounded-xl px-3 py-2 font-mono text-xs break-all">
              {composed.url}
            </p>
          ) : (
            <p className="text-muted-foreground text-sm">
              Fill in a destination to see the tagged URL.
            </p>
          )}

          <div className="flex flex-wrap gap-2">
            <Button variant="outline" disabled={!composed.url} onClick={copyURL}>
              Copy URL
            </Button>
            <CreateLinkDialog
              disabled={!canCreate || !composed.url}
              disabledHint={
                canCreate ? "Fill in a destination first" : "Confirm your email first"
              }
              label="Create link"
              initialDestination={composed.url}
            />
          </div>
        </CardContent>
      </Card>
    </div>
  )
}
