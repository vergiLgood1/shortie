import Link from "next/link"
import {
  ArrowRightIcon,
  ArrowUpRightIcon,
  CircleCheckIcon,
  Globe2Icon,
  Link2Icon,
  MonitorSmartphoneIcon,
  MousePointerClickIcon,
  PlusIcon,
  QrCodeIcon,
  ShieldCheckIcon,
  WaypointsIcon,
} from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"

const facts = [
  "Bot clicks filtered",
  "No script on the linked page",
  "Custom slugs",
  "QR and UTM tools",
]

const recordRows = [
  {
    title: "Clicks",
    body: "Every redirect writes one row. Bots are sorted out before they reach the count.",
    tag: "Humans only",
    icon: MousePointerClickIcon,
  },
  {
    title: "Devices",
    body: "Mobile or desktop, read from the user agent on the way through.",
    tag: "Split",
    icon: MonitorSmartphoneIcon,
  },
  {
    title: "Referrers",
    body: "Where the click came from, when the browser chooses to send it.",
    tag: "Logged",
    icon: WaypointsIcon,
  },
  {
    title: "Countries",
    body: "Resolved at the edge. No cookie banner, no consent prompt on your site.",
    tag: "Edge",
    icon: Globe2Icon,
  },
]

const steps = [
  {
    n: "01",
    title: "Paste the destination",
    body: "Any public http or https address. Domains blocked for abuse are refused at save time.",
  },
  {
    n: "02",
    title: "Pick a slug",
    body: "Three to thirty-two characters of a-z, 0-9, dash, or underscore. Leave it empty and Shortie makes one.",
  },
  {
    n: "03",
    title: "Watch the clicks",
    body: "The table fills in as people follow the link. Open a link to see its last thirty days.",
  },
]

const features = [
  {
    title: "Slugs you can say out loud",
    body: "Name a link after the campaign, not after a database row.",
  },
  {
    title: "QR codes",
    body: "Download the same link as an SVG for print, slides, or a shop window.",
  },
  {
    title: "UTM builder",
    body: "Compose campaign URLs with the parameters in the right order, every time.",
  },
  {
    title: "Link health",
    body: "See which destinations stopped answering before your audience finds out.",
  },
  {
    title: "Abuse reports",
    body: "Anyone can report a link without an account. Reports land in one queue.",
  },
  {
    title: "Kill switch",
    body: "Disable a link and it stops redirecting within a minute, cache included.",
  },
]

const faqs = [
  {
    q: "Do I need an account to open a short link?",
    a: "No. Redirects are public. Only creating and managing links needs an account.",
  },
  {
    q: "Do I need to verify my email?",
    a: "Yes, once, before your first link. It keeps the redirect service from being an anonymous spam relay.",
  },
  {
    q: "Can I change where a link points?",
    a: "Yes. Edit the destination from the table and the short link stays the same.",
  },
  {
    q: "What happens when I disable a link?",
    a: "It answers 404 instead of redirecting. The redirect cache drops it within a minute.",
  },
  {
    q: "Are bots counted?",
    a: "No. Crawlers and link previewers are filtered before the click is recorded, so the numbers you see are people.",
  },
  {
    q: "Can I leave without a trace?",
    a: "Deleting your account removes your links, their clicks, and your sessions. There is no export to clean up afterwards.",
  },
]

const footerColumns = [
  {
    title: "Product",
    links: [
      { label: "Dashboard", href: "/dashboard" },
      { label: "Links", href: "/dashboard/links" },
      { label: "Analytics", href: "/dashboard/analytics" },
      { label: "Link health", href: "/dashboard/link-health" },
    ],
  },
  {
    title: "Tools",
    links: [
      { label: "QR codes", href: "/dashboard/qr-codes" },
      { label: "UTM builder", href: "/dashboard/utm-builder" },
      { label: "Safety", href: "/dashboard/safety" },
      { label: "Report abuse", href: "/report" },
    ],
  },
  {
    title: "Account",
    links: [
      { label: "Sign in", href: "/login" },
      { label: "Create account", href: "/signup" },
      { label: "Settings", href: "/dashboard/settings" },
      { label: "Get help", href: "/dashboard/get-help" },
    ],
  },
]

export default function Page() {
  return (
    <div className="flex min-h-svh flex-col bg-background text-foreground">
      <header className="border-b border-border">
        <div className="mx-auto flex w-full max-w-6xl items-center justify-between gap-6 px-6 py-4 lg:px-8">
          <Link
            href="/"
            className="flex items-center gap-2 rounded-lg font-heading text-base font-semibold focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:outline-none"
          >
            <span className="flex size-7 items-center justify-center rounded-md bg-primary text-primary-foreground">
              <Link2Icon className="size-4" />
            </span>
            Shortie
          </Link>

          <nav
            aria-label="Sections"
            className="hidden items-center gap-6 text-sm text-muted-foreground md:flex"
          >
            <Link className="transition-colors hover:text-foreground" href="#how-it-works">
              How it works
            </Link>
            <Link className="transition-colors hover:text-foreground" href="#features">
              Features
            </Link>
            <Link className="transition-colors hover:text-foreground" href="#faq">
              FAQ
            </Link>
            <Link className="transition-colors hover:text-foreground" href="/report">
              Report abuse
            </Link>
          </nav>

          <div className="flex items-center gap-2">
            <Button variant="ghost" nativeButton={false} render={<Link href="/login" />}>
              Sign in
            </Button>
            <Button nativeButton={false} render={<Link href="/signup" />}>Create account</Button>
          </div>
        </div>
      </header>

      <main className="flex-1">
        <section className="mx-auto grid w-full max-w-6xl items-center gap-14 px-6 py-16 lg:grid-cols-[1.05fr_0.95fr] lg:px-8 lg:py-24">
          <div>
            <h1 className="max-w-2xl font-heading text-[2.6rem] leading-[1.04] font-semibold tracking-[-0.03em] text-balance sm:text-6xl lg:text-[4rem]">
              Short links, with the clicks that come back.
            </h1>
            <p className="mt-6 max-w-xl text-lg/8 text-pretty text-muted-foreground">
              Make a link that fits in a message. Then see how many people followed
              it, on which device, and which links earned their keep.
            </p>
            <div className="mt-8 flex flex-wrap items-center gap-3">
              <Button nativeButton={false} render={<Link href="/signup" />}>Create account</Button>
              <Button variant="outline" nativeButton={false} render={<Link href="/login" />}>
                Sign in
              </Button>
            </div>
            <p className="mt-6 max-w-md text-sm text-muted-foreground">
              Verify your email once. After that, every link you make is yours.
            </p>
          </div>

          <figure className="w-full rounded-xl bg-card ring-1 ring-border">
            <div className="flex items-center justify-between gap-4 border-b border-border px-5 py-3">
              <figcaption className="text-xs font-medium text-muted-foreground">
                A Shortie link
              </figcaption>
              <Badge variant="outline" className="gap-1">
                <CircleCheckIcon className="fill-muted-foreground" />
                Active
              </Badge>
            </div>
            <div className="px-5 py-7">
              <p className="font-mono text-2xl tracking-tight sm:text-3xl">/spring-sale</p>
              <p className="mt-2 flex items-center gap-1.5 text-sm text-muted-foreground">
                <ArrowRightIcon className="size-3.5 shrink-0" />
                <span className="truncate">example.com/spring-sale</span>
              </p>
            </div>
            <dl className="border-t border-border">
              {[
                ["Clicks", "People, not crawlers"],
                ["Devices", "Mobile and desktop"],
                ["Countries", "Read at the edge"],
              ].map(([term, detail]) => (
                <div
                  key={term}
                  className="flex items-baseline justify-between gap-6 border-b border-border px-5 py-3 last:border-0"
                >
                  <dt className="text-xs font-medium text-muted-foreground">{term}</dt>
                  <dd className="text-right text-sm">{detail}</dd>
                </div>
              ))}
            </dl>
          </figure>
        </section>

        <section className="border-y border-border">
          <ul className="mx-auto flex w-full max-w-6xl flex-wrap items-center gap-x-8 gap-y-2 px-6 py-4 text-xs text-muted-foreground lg:px-8">
            {facts.map((fact) => (
              <li key={fact} className="flex items-center gap-2">
                <CircleCheckIcon className="size-3.5 shrink-0" />
                {fact}
              </li>
            ))}
          </ul>
        </section>

        <section className="mx-auto grid w-full max-w-6xl gap-12 px-6 py-20 lg:grid-cols-[0.9fr_1.1fr] lg:px-8">
          <div className="lg:sticky lg:top-24 lg:self-start">
            <h2 className="max-w-md font-heading text-3xl font-semibold tracking-[-0.02em] text-balance sm:text-4xl">
              Every link keeps its own record.
            </h2>
            <p className="mt-4 max-w-md text-pretty text-muted-foreground">
              The redirect is the only place the click is read. No tracking pixel on
              the page you send people to, and nothing to install.
            </p>
          </div>

          <ul className="divide-y divide-border rounded-xl bg-card ring-1 ring-border">
            {recordRows.map((row) => (
              <li key={row.title} className="flex items-start justify-between gap-6 p-5">
                <div className="flex items-start gap-3">
                  <row.icon className="mt-0.5 size-4 shrink-0 text-muted-foreground" />
                  <div>
                    <p className="font-medium">{row.title}</p>
                    <p className="mt-1 max-w-md text-sm text-pretty text-muted-foreground">
                      {row.body}
                    </p>
                  </div>
                </div>
                <Badge variant="secondary" className="shrink-0">
                  {row.tag}
                </Badge>
              </li>
            ))}
          </ul>
        </section>

        <section className="bg-muted">
          <div className="mx-auto w-full max-w-6xl px-6 py-20 lg:px-8">
            <p className="max-w-4xl font-heading text-3xl leading-[1.15] font-medium tracking-[-0.02em] text-balance sm:text-4xl lg:text-5xl">
              Shortie writes the click down once, while the request is already
              moving.{" "}
              <span className="text-muted-foreground">
                Nothing is added to the page you link to.
              </span>
            </p>
          </div>
        </section>

        <section
          id="how-it-works"
          className="mx-auto w-full max-w-6xl scroll-mt-24 px-6 py-20 lg:px-8"
        >
          <h2 className="font-heading text-3xl font-semibold tracking-[-0.02em] text-balance sm:text-4xl">
            Three steps, then it runs itself.
          </h2>
          <ol className="mt-10 border-t border-border">
            {steps.map((step) => (
              <li
                key={step.n}
                className="grid gap-3 border-b border-border py-8 md:grid-cols-[3rem_1fr_1.1fr] md:items-baseline md:gap-8"
              >
                <span className="font-mono text-xs text-muted-foreground tabular-nums">
                  {step.n}
                </span>
                <h3 className="font-heading text-xl font-medium">{step.title}</h3>
                <p className="max-w-lg text-sm text-pretty text-muted-foreground">
                  {step.body}
                </p>
              </li>
            ))}
          </ol>
        </section>

        <section
          id="features"
          className="scroll-mt-24 border-t border-border bg-card"
        >
          <div className="mx-auto w-full max-w-6xl px-6 py-20 lg:px-8">
            <div className="flex flex-wrap items-end justify-between gap-6">
              <h2 className="max-w-xl font-heading text-3xl font-semibold tracking-[-0.02em] text-balance sm:text-4xl">
                Small tools for the parts after the click.
              </h2>
              <Link
                className="inline-flex items-center gap-1.5 text-sm font-medium underline-offset-4 hover:underline"
                href="/signup"
              >
                Start with an account
                <ArrowUpRightIcon className="size-4" />
              </Link>
            </div>

            <dl className="mt-12 grid gap-x-12 gap-y-8 sm:grid-cols-2">
              {features.map((feature) => (
                <div key={feature.title} className="border-t border-border pt-5">
                  <dt className="font-heading text-base font-medium">{feature.title}</dt>
                  <dd className="mt-1.5 max-w-md text-sm text-pretty text-muted-foreground">
                    {feature.body}
                  </dd>
                </div>
              ))}
            </dl>
          </div>
        </section>

        <section
          id="faq"
          className="mx-auto grid w-full max-w-6xl gap-12 px-6 py-20 lg:grid-cols-[0.8fr_1.2fr] lg:px-8"
        >
          <div>
            <h2 className="font-heading text-3xl font-semibold tracking-[-0.02em] text-balance sm:text-4xl">
              What people ask before signing up.
            </h2>
            <p className="mt-4 max-w-sm text-pretty text-muted-foreground">
              Anything missing? Sign in and open Get help, or report a link you think
              is abusive.
            </p>
          </div>

          <div className="border-t border-border">
            {faqs.map((item) => (
              <details key={item.q} className="group border-b border-border">
                <summary className="flex cursor-pointer list-none items-center justify-between gap-6 py-5 font-medium [&::-webkit-details-marker]:hidden">
                  {item.q}
                  <PlusIcon className="size-4 shrink-0 text-muted-foreground transition-transform group-open:rotate-45" />
                </summary>
                <p className="max-w-prose pb-5 text-sm text-pretty text-muted-foreground">
                  {item.a}
                </p>
              </details>
            ))}
          </div>
        </section>

        <section className="mx-auto w-full max-w-6xl px-6 pb-20 lg:px-8">
          <div className="flex flex-col gap-6 rounded-xl bg-accent px-8 py-10 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <h2 className="font-heading text-2xl font-semibold tracking-[-0.01em]">
                Start with one link.
              </h2>
              <p className="mt-1 text-sm text-accent-foreground/80">
                Confirm your email, paste a destination, choose a slug.
              </p>
            </div>
            <div className="flex flex-wrap items-center gap-3">
              <Button nativeButton={false} render={<Link href="/signup" />}>Create account</Button>
              <Button variant="outline" nativeButton={false} render={<Link href="/login" />}>
                Sign in
              </Button>
            </div>
          </div>
        </section>
      </main>

      <footer className="border-t border-border">
        <div className="mx-auto w-full max-w-6xl px-6 py-12 lg:px-8">
          <div className="grid gap-10 sm:grid-cols-2 lg:grid-cols-[1.4fr_repeat(3,1fr)]">
            <div>
              <Link href="/" className="flex items-center gap-2 font-heading font-semibold">
                <span className="flex size-6 items-center justify-center rounded-md bg-primary text-primary-foreground">
                  <Link2Icon className="size-3.5" />
                </span>
                Shortie
              </Link>
              <p className="mt-3 max-w-xs text-sm text-pretty text-muted-foreground">
                Short links with click analytics. Built on Go and Postgres, with no
                tracking script to install.
              </p>
              <p className="mt-4 flex items-center gap-1.5 text-xs text-muted-foreground">
                <ShieldCheckIcon className="size-3.5" />
                Reports reviewed by a human
              </p>
            </div>

            {footerColumns.map((column) => (
              <nav key={column.title} aria-label={column.title}>
                <p className="text-xs font-medium text-muted-foreground">
                  {column.title}
                </p>
                <ul className="mt-3 space-y-2 text-sm">
                  {column.links.map((link) => (
                    <li key={link.href}>
                      <Link
                        href={link.href}
                        className="text-muted-foreground transition-colors hover:text-foreground"
                      >
                        {link.label}
                      </Link>
                    </li>
                  ))}
                </ul>
              </nav>
            ))}
          </div>

          <div className="mt-10 flex flex-col gap-2 border-t border-border pt-6 text-xs text-muted-foreground sm:flex-row sm:items-center sm:justify-between">
            <p>© 2026 Shortie</p>
            <p className="flex items-center gap-1.5">
              <QrCodeIcon className="size-3.5" />
              Human clicks only. Crawlers are filtered.
            </p>
          </div>
        </div>
      </footer>
    </div>
  )
}
