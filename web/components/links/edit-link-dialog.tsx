"use client"

import { useEffect, useState } from "react"
import { useRouter } from "next/navigation"

import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Skeleton } from "@/components/ui/skeleton"
import { ApiClientError, getLink, updateLink, type Link } from "@/lib/api-client"

type Loaded = { key: string; link: Link }
type Failure = { key: string; code: string; message: string }

export function EditLinkDialog({
  linkId,
  open,
  onOpenChange,
}: {
  linkId: number | null
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const router = useRouter()
  const requestKey = open && linkId !== null ? String(linkId) : null

  // Results are keyed by the link they describe, so opening a different link
  // never shows the previous link's values. No effect has to reset state.
  const [loaded, setLoaded] = useState<Loaded | null>(null)
  const [failure, setFailure] = useState<Failure | null>(null)
  const [disabled, setDisabled] = useState(false)
  const [pending, setPending] = useState(false)
  const [saveError, setSaveError] = useState("")

  const link = loaded?.key === requestKey ? loaded.link : null
  const missing = failure?.key === requestKey && failure.code === "not_found"
  const loadError = failure?.key === requestKey ? failure.message : ""
  const loading = requestKey !== null && link === null && !failure

  useEffect(() => {
    if (!open || linkId === null) return

    const key = String(linkId)
    let cancelled = false

    getLink(linkId)
      .then((result) => {
        if (cancelled) return
        setLoaded({ key, link: result })
        setFailure(null)
        setDisabled(result.disabled)
      })
      .catch((err: unknown) => {
        if (cancelled) return
        const body =
          err instanceof ApiClientError
            ? { code: err.code, message: err.message }
            : { code: "unknown", message: "Could not load this link." }
        setFailure({ key, ...body })
      })

    return () => {
      cancelled = true
    }
  }, [open, linkId])

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!link) return

    const form = new FormData(event.currentTarget)
    const destination = String(form.get("destination") ?? "")
    const title = String(form.get("title") ?? "")

    const patch: { destination?: string; title?: string; disabled?: boolean } = {}
    if (destination !== link.destination) patch.destination = destination
    if (title !== link.title) patch.title = title
    if (disabled !== link.disabled) patch.disabled = disabled

    if (Object.keys(patch).length === 0) {
      onOpenChange(false)
      return
    }

    setPending(true)
    setSaveError("")
    try {
      await updateLink(link.id, patch)
      onOpenChange(false)
      router.refresh()
    } catch (err) {
      if (err instanceof ApiClientError && err.code === "not_found") {
        setFailure({ key: String(link.id), code: err.code, message: err.message })
      } else {
        setSaveError(err instanceof ApiClientError ? err.message : "Could not save the link.")
      }
    } finally {
      setPending(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Edit link</DialogTitle>
          <DialogDescription>
            {link ? `/${link.slug}` : "Loading the link."} Changing the destination keeps
            the short link working.
          </DialogDescription>
        </DialogHeader>

        {loading ? (
          <div className="flex flex-col gap-3">
            <Skeleton className="h-9 w-full" />
            <Skeleton className="h-9 w-full" />
            <Skeleton className="h-6 w-40" />
          </div>
        ) : missing ? (
          <p className="text-destructive text-sm" role="alert">
            This link no longer exists. It was deleted somewhere else.
          </p>
        ) : link ? (
          <form id="edit-link" onSubmit={onSubmit} className="flex flex-col gap-4">
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="edit-destination">Destination</Label>
              <Input
                id="edit-destination"
                name="destination"
                type="url"
                required
                maxLength={2048}
                defaultValue={link.destination}
              />
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="edit-title">Title (optional)</Label>
              <Input
                id="edit-title"
                name="title"
                maxLength={200}
                defaultValue={link.title}
              />
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="edit-slug">Slug</Label>
              <Input id="edit-slug" value={link.slug} readOnly disabled />
              <p className="text-muted-foreground text-xs">
                Slugs cannot be changed. Create a new link if you need a different one.
              </p>
            </div>
            <label className="flex items-center gap-2 text-sm">
              <Checkbox
                checked={disabled}
                onCheckedChange={(checked) => setDisabled(checked === true)}
              />
              Disabled — the short link stops redirecting
            </label>

            {saveError ? (
              <p role="alert" className="text-destructive text-sm">
                {saveError}
              </p>
            ) : null}
          </form>
        ) : (
          <p className="text-destructive text-sm" role="alert">
            {loadError || "Could not load this link."}
          </p>
        )}

        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)} disabled={pending}>
            Cancel
          </Button>
          {link && !missing ? (
            <Button type="submit" form="edit-link" disabled={pending}>
              {pending ? "Saving…" : "Save changes"}
            </Button>
          ) : null}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}