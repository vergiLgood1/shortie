import type { Metadata } from "next"
import Link from "next/link"

import { BrandMark } from "@/components/brand/mark"

import { ReportForm } from "./report-form"

export const metadata: Metadata = {
  title: "Report a link · Shortie",
  robots: { index: false },
}

export default function ReportPage() {
  return (
    <main className="flex min-h-svh flex-col items-center justify-center gap-6 p-6">
      <div className="flex w-full max-w-md flex-col gap-6">
        <div className="flex flex-col gap-1">
          <BrandMark className="mb-3 size-10" />
          <p className="text-sm font-medium tracking-wide text-muted-foreground uppercase">
            Shortie
          </p>
          <h1 className="text-2xl font-semibold tracking-tight">Report a link</h1>
          <p className="text-muted-foreground text-sm">
            If a short link points to malware, phishing, or anything else that should not
            be public, say so here.
          </p>
        </div>
        <ReportForm />
        <p className="text-muted-foreground text-xs">
          Signed in?{" "}
          <Link href="/dashboard" className="text-foreground underline underline-offset-4">
            Back to the dashboard
          </Link>
          .
        </p>
      </div>
    </main>
  )
}