import Link from "next/link"

import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { requireSession } from "@/lib/session"

export const metadata = { title: "Get Help" }

const starters = [
  {
    title: "Create your first link",
    body: "Confirm your email, then paste a destination. The slug is yours to choose.",
    href: "/dashboard",
    action: "Open the overview",
  },
  {
    title: "Read a report",
    body: "Pick a range, then compare human clicks with bot traffic and the breakdowns.",
    href: "/dashboard/analytics",
    action: "Open analytics",
  },
  {
    title: "Find a broken link",
    body: "Reported, duplicate, and silent links are collected in one table.",
    href: "/dashboard/link-health",
    action: "Open link health",
  },
]

const questions = [
  {
    question: "Why can't I create a link?",
    answer:
      "An unverified email blocks link creation. Use the button in the banner at the top of the dashboard, or the one on your account page, and open the message it sends you.",
  },
  {
    question: "What counts as a human click?",
    answer:
      "Every redirect is recorded. A visitor whose user agent announces itself as a bot or a script is counted separately and left out of the human totals, so the headline number stays honest.",
  },
  {
    question: "Why do the chart days not match my calendar range?",
    answer:
      "The window starts at UTC midnight, so every bucket is a whole day. That is why the series adds up to the total instead of stopping mid-day.",
  },
  {
    question: "Why is a domain blocked?",
    answer:
      "The safety page lists every blocked domain and the reason it was blocked. A blocked domain also blocks its subdomains. Links you already created keep working.",
  },
  {
    question: "Can I change a link's slug?",
    answer:
      "No. The destination, the title, and whether the link is enabled can change; the slug is permanent, so a link already in the world never starts pointing somewhere else.",
  },
  {
    question: "Why did my link stop working?",
    answer:
      "It was disabled from the links table, deleted, or never created. A disabled link answers visitors with a 404. The link health page shows which state it is in.",
  },
  {
    question: "How much history can I see?",
    answer:
      "One report per link, over 7 days, 30 days, or 3 months, with bot clicks counted beside human ones.",
  },
]

const limits = [
  ["Destination", "http or https, at most 2048 characters"],
  ["Slug", "3 to 32 characters of a-z, 0-9, dash, underscore"],
  ["Title", "at most 200 characters"],
  ["Link password", "at least 12 characters"],
  ["Links per page", "50"],
  ["Rate limits", "3 sign-ups, 10 sign-ins, 5 password resets, 5 reports, 3 verification emails"],
]

export default async function GetHelpPage() {
  await requireSession()

  return (
    <div className="mx-auto flex w-full max-w-3xl flex-col gap-4 px-4 lg:px-6">
      <div className="grid gap-4 md:grid-cols-3">
        {starters.map((item) => (
          <Card key={item.title}>
            <CardHeader>
              <CardTitle>{item.title}</CardTitle>
              <CardDescription>{item.body}</CardDescription>
            </CardHeader>
            <CardContent>
              <Button
                variant="outline"
                nativeButton={false}
                render={<Link href={item.href} />}
              >
                {item.action}
              </Button>
            </CardContent>
          </Card>
        ))}
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Questions</CardTitle>
          <CardDescription>Answers taken from how the product behaves.</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="flex flex-col">
            {questions.map((item) => (
              <details key={item.question} className="border-b border-border/60 last:border-b-0">
                <summary className="cursor-pointer py-3 text-sm font-medium">
                  {item.question}
                </summary>
                <p className="text-muted-foreground pb-3 text-sm">{item.answer}</p>
              </details>
            ))}
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Limits</CardTitle>
          <CardDescription>What the form and the API accept.</CardDescription>
        </CardHeader>
        <CardContent>
          <dl className="grid grid-cols-1 gap-x-6 gap-y-2 text-sm sm:grid-cols-2">
            {limits.map(([term, detail]) => (
              <div key={term} className="flex flex-col">
                <dt className="font-medium">{term}</dt>
                <dd className="text-muted-foreground">{detail}</dd>
              </div>
            ))}
          </dl>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Still stuck</CardTitle>
          <CardDescription>Write to a person, or report a link.</CardDescription>
        </CardHeader>
        <CardContent>
          <dl className="flex flex-col gap-3 text-sm">
            <div className="flex flex-col gap-1">
              <dt>
                <a href="mailto:support@itsdiyo.my.id" className="font-medium underline underline-offset-4">
                  support@itsdiyo.my.id
                </a>
              </dt>
              <dd className="text-muted-foreground">
                Report a problem, ask about an account, or suggest a change.
              </dd>
            </div>
            <div className="flex flex-col gap-1">
              <dt>
                <Link href="/report" className="font-medium underline underline-offset-4">
                  Report abuse
                </Link>
              </dt>
              <dd className="text-muted-foreground">
                Report a link that abuses Shortie. No account needed.
              </dd>
            </div>
          </dl>
        </CardContent>
      </Card>
    </div>
  )
}
