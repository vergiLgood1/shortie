"use client"

import * as React from "react"
import { toast } from "sonner"

import { Button } from "@/components/ui/button"
import { Card, CardContent, CardFooter } from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import type { Link } from "@/lib/api-client"

function matches(link: Link, query: string): boolean {
  const needle = query.trim().toLowerCase()
  if (!needle) return true
  return (
    link.slug.toLowerCase().includes(needle) ||
    link.title.toLowerCase().includes(needle) ||
    link.destination.toLowerCase().includes(needle)
  )
}

export function QrGrid({ links }: { links: Link[] }) {
  const [query, setQuery] = React.useState("")
  const visible = links.filter((link) => matches(link, query))

  async function copyShortLink(link: Link) {
    try {
      await navigator.clipboard.writeText(`${window.location.origin}/${link.slug}`)
      toast.success("Short link copied")
    } catch {
      toast.error("Could not copy the short link")
    }
  }

  if (links.length === 0) {
    return (
      <Card className="py-0">
        <CardContent className="px-6 py-10 text-center">
          <p className="text-muted-foreground text-sm">
            Create a link to get its QR code.
          </p>
        </CardContent>
      </Card>
    )
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="max-w-sm">
        <Input
          type="search"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder="Filter by slug, title, or destination"
          aria-label="Filter links"
        />
      </div>

      {visible.length === 0 ? (
        <p className="text-muted-foreground py-6 text-sm">
          No link matches that filter.
        </p>
      ) : (
        <ul className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3">
          {visible.map((link) => (
            <li key={link.id}>
              <Card className="h-full py-0">
                <CardContent className="flex flex-col items-center gap-3 px-4 py-4">
                  {/* The SVG comes from the Go origin through the BFF, so the
                      optimizer has nothing to do. */}
                  {/* eslint-disable-next-line @next/next/no-img-element */}
                  <img
                    src={`/api/links/${link.id}/qr.svg?scale=6`}
                    alt={`QR code for /${link.slug}`}
                    width={192}
                    height={192}
                    className="size-48"
                    loading="lazy"
                  />
                  <div className="flex w-full min-w-0 flex-col items-center gap-1">
                    <span className="font-mono text-sm">/{link.slug}</span>
                    <span className="text-muted-foreground w-full truncate text-center text-xs">
                      {link.destination}
                    </span>
                  </div>
                </CardContent>
                <CardFooter className="flex flex-wrap justify-center gap-2 border-t py-3">
                  <Button
                    size="sm"
                    variant="outline"
                    nativeButton={false}
                    render={
                      <a
                        href={`/api/links/${link.id}/qr.svg?scale=10`}
                        download={`${link.slug}.svg`}
                      />
                    }
                  >
                    Download SVG
                  </Button>
                  <Button size="sm" variant="ghost" onClick={() => copyShortLink(link)}>
                    Copy short link
                  </Button>
                </CardFooter>
              </Card>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
