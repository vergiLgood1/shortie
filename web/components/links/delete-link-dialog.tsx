"use client"

import { useState } from "react"
import { useRouter } from "next/navigation"

import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { ApiClientError, deleteLink, type Link } from "@/lib/api-client"

export function DeleteLinkDialog({
  link,
  open,
  onOpenChange,
}: {
  link: Link | null
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  const router = useRouter()
  const [pending, setPending] = useState(false)
  const [error, setError] = useState("")

  async function onDelete() {
    if (!link) return
    setPending(true)
    setError("")
    try {
      await deleteLink(link.id)
      onOpenChange(false)
      router.refresh()
    } catch (err) {
      if (err instanceof ApiClientError && err.code === "not_found") {
        onOpenChange(false)
        router.refresh()
        return
      }
      setError(err instanceof ApiClientError ? err.message : "Could not delete the link.")
    } finally {
      setPending(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Delete /{link?.slug}?</DialogTitle>
          <DialogDescription>
            The short link stops working immediately and its click history is removed.
            This cannot be undone.
          </DialogDescription>
        </DialogHeader>

        {link ? (
          <p className="truncate text-sm text-muted-foreground" title={link.destination}>
            {link.destination}
          </p>
        ) : null}

        {error ? (
          <p role="alert" className="text-destructive text-sm">
            {error}
          </p>
        ) : null}

        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)} disabled={pending}>
            Cancel
          </Button>
          <Button variant="destructive" onClick={onDelete} disabled={pending || !link}>
            {pending ? "Deleting…" : "Delete link"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}