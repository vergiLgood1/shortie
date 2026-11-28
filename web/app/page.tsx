import Link from "next/link"

import { Button } from "@/components/ui/button"

export default function Page() {
  return (
    <main className="flex min-h-svh items-center justify-center p-6">
      <div className="flex w-full max-w-lg flex-col gap-6">
        <div className="flex flex-col gap-3">
          <p className="text-sm font-medium tracking-wide text-muted-foreground uppercase">
            Shortie
          </p>
          <h1 className="text-3xl font-semibold tracking-tight text-balance">
            Short links, with the clicks that come back.
          </h1>
          <p className="text-muted-foreground text-pretty">
            Make a link that fits in a message. Then see how many people followed it, on
            which device, and which links earned their keep.
          </p>
        </div>
        <div className="flex flex-wrap gap-3">
          <Button render={<Link href="/signup" />}>Create account</Button>
          <Button variant="outline" render={<Link href="/login" />}>
            Sign in
          </Button>
        </div>
      </div>
    </main>
  )
}