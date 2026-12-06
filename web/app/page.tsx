import { Geist, Instrument_Serif } from "next/font/google"
import Image from "next/image"
import Link from "next/link"

import { ActOne } from "@/components/landing/act-one"
import { Faq } from "@/components/landing/faq"
import { focus, primaryCta } from "@/components/landing/landing-styles"
import { LinkForm } from "@/components/landing/link-form"
import { WordReveal } from "@/components/landing/scroll/word-reveal"
import { SiteHeader } from "@/components/landing/site-header"
import { cn } from "@/lib/utils"

const geist = Geist({
  subsets: ["latin"],
  variable: "--font-geist",
})

const instrument = Instrument_Serif({
  subsets: ["latin"],
  weight: "400",
  style: ["normal", "italic"],
  variable: "--font-instrument",
})

const steps = [
  {
    n: "01",
    title: "Dead links keep getting shared.",
    body: "The destination moves, the domain lapses, the page starts answering 404. Nobody tells you, and the copy you sent out is already in someone's inbox.",
  },
  {
    n: "02",
    title: "Every click is read once.",
    body: "Device, referrer, and country come off the request during the redirect. No pixel on the page you send people to, and nothing for them to accept or decline.",
  },
  {
    n: "03",
    title: "Look before the next send.",
    body: "Open the record before the next campaign. Disable a link and it stops redirecting within a minute, cache included.",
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
    <div className={cn(geist.variable, instrument.variable, "landing min-h-svh overflow-x-clip")}>
      <SiteHeader focusClass={focus} primaryCtaClass={primaryCta} />

      <main>
        <ActOne />

        {/* HOW IT WORKS SECTION */}
        <section id="how" className="relative scroll-mt-24 px-4 pt-24 sm:px-8 lg:pt-[170px]">
          <Image
            src="/left-tree.png"
            alt=""
            aria-hidden="true"
            width={416}
            height={874}
            className="pointer-events-none absolute -bottom-24 -left-20 z-0 hidden w-[230px] -rotate-3 opacity-85 select-none lg:block xl:-left-12 xl:w-[260px]"
          />
          <Image
            src="/right-tree.png"
            alt=""
            aria-hidden="true"
            width={416}
            height={874}
            className="pointer-events-none absolute -bottom-56 -right-12 z-0 hidden w-[290px] select-none lg:block xl:-right-6 xl:w-[320px]"
          />

          <div className="relative z-10 mx-auto w-full max-w-[1201px]">
            <div className="flex flex-col gap-4 lg:flex-row lg:items-start lg:gap-[60px]">
              <p className="text-[13px] leading-[18px] font-medium text-primary lg:w-[260px] lg:shrink-0 lg:pt-1">
                Know before the link goes out
              </p>
              <h2 className="landing-display max-w-[720px] text-[24px] leading-[1.24] tracking-[-0.01em] text-balance sm:text-[30px] lg:text-[34px] lg:leading-[42px]">
                A dead link does not announce itself. It sits in the message, the post, the deck,
                and quietly sends people to a 404 while you read the count. Shortie checks the
                destination and reads every click on the way through.
              </h2>
            </div>

            <ol className="mt-12 lg:mt-[84px] lg:pr-[100px]">
              {steps.map((step) => (
                <li
                  key={step.n}
                  className="border-t border-[#2b2927]/15 last:border-b"
                >
                  <div className="flex flex-col gap-2 px-1 py-6 sm:py-[34px] lg:flex-row lg:items-start lg:gap-12">
                    <div className="flex items-end gap-[18px] lg:w-[400px] lg:shrink-0">
                      <span className="landing-display pb-0.5 text-[16px] leading-5 tabular-nums text-primary/70">
                        {step.n}
                      </span>
                      <h3 className="landing-display max-w-[371px] text-[30px] leading-[1.1] tracking-[-0.02em] text-balance sm:text-[40px] sm:leading-[44px]">
                        {step.title}
                      </h3>
                    </div>
                    <p className="max-w-[380px] text-[16px] leading-[1.55] text-pretty text-[#6b665f] sm:text-[17.5px] sm:leading-[27px]">
                      {step.body}
                    </p>
                  </div>
                </li>
              ))}
            </ol>
          </div>
        </section>

        {/* BANNER PEN SECTION */}
        <section className="relative z-10 px-4 pt-16 sm:px-8 sm:pt-24 lg:pt-[160px]">
          <div className="relative mx-auto h-[480px] w-full max-w-7xl overflow-hidden rounded-[20px] bg-[#2a3b2f] sm:h-[680px] lg:h-[912px]">
            <Image
              src="/pen.png"
              alt=""
              fill
              sizes="(min-width: 1233px) 1201px, 100vw"
              className="object-cover"
            />
            <div aria-hidden="true" className="absolute inset-0 bg-[#1b2820]/64" />
            <div className="relative flex size-full items-center justify-center px-6 sm:px-10">
              <WordReveal
                className="landing-display max-w-[920px] text-center text-[26px] leading-[1.22] tracking-[-0.02em] text-balance text-[#d8d4c6] sm:text-[36px] lg:text-[64px] lg:leading-[78px]"
                text="We read the click while the redirect is already moving, and tie every one to the link it came from. Nothing is added to the page you send people to."
              />
            </div>
          </div>
        </section>

        {/* FAQ SECTION */}
        <section id="faq" className="relative scroll-mt-24 px-4 pt-24 sm:px-8 lg:pt-40">
          <Image
            src="/left-tree.png"
            alt=""
            aria-hidden="true"
            width={416}
            height={874}
            className="pointer-events-none absolute -bottom-44 -left-12 z-0 hidden w-[285px] select-none lg:block xl:-left-6 xl:w-[320px]"
          />
          <Image
            src="/right-tree.png"
            alt=""
            aria-hidden="true"
            width={416}
            height={874}
            className="pointer-events-none absolute -bottom-16 -right-20 z-0 hidden w-[225px] rotate-2 opacity-85 select-none lg:block xl:-right-12 xl:w-[250px]"
          />

          <div className="relative z-10 mx-auto w-full max-w-[1201px]">
            <h2 className="landing-display text-[40px] leading-[1.05] tracking-[-0.02em] sm:text-[48px] lg:text-[56px] lg:leading-[60px]">
              Frequently asked questions
            </h2>
            <p className="mt-3 text-[17px] leading-7 text-[#6b665f] lg:text-[19px]">
              What link owners ask us.
            </p>
            <Faq />
          </div>
        </section>
      </main>

      {/* FOOTER */}
      <footer className="relative z-10 mt-24 lg:mt-40">
        <div className="relative min-h-[1020px] overflow-hidden sm:min-h-[1200px] lg:min-h-[1420px]">
          <Image
            src="/footer.png"
            alt=""
            fill
            sizes="100vw"
            className="object-cover object-bottom"
          />
          <div
            aria-hidden="true"
            className="absolute inset-x-0 bottom-0 h-[760px] bg-[linear-gradient(180deg,rgba(27,40,32,0)_0%,rgba(27,40,32,0.45)_32%,rgba(27,40,32,0.78)_68%,rgba(27,40,32,0.9)_100%)] sm:h-[520px]"
          />

          <div className="relative flex min-h-[1020px] flex-col px-4 pt-20 pb-6 sm:min-h-[1200px] sm:px-8 sm:pt-28 lg:min-h-[1620px] lg:px-8 lg:pt-[300px] lg:pb-9">
            <div className="mx-auto flex w-full max-w-[860px] flex-col items-center text-center">
              <h2 className="landing-display text-[40px] leading-[1.05] tracking-[-0.02em] text-balance sm:text-[50px] lg:text-[60px] lg:leading-[64px]">
                See your clicks
                <br />
                <em className="italic">as soon as they land.</em>
              </h2>
              <p className="mt-7 max-w-[560px] text-[16px] leading-[1.6] text-pretty text-[#4a453d] sm:text-[18px] sm:leading-[27px]">
                Short links are public. Open one here to see where it goes. Then create your own:
                pick a destination, pick a slug, and the count starts with the first person who
                follows it. A link that misbehaves can be reported without an account.
              </p>
              <div className="mt-9 w-full">
                <LinkForm
                  microcopy={
                    <>
                      Opening a link needs no account.{" "}
                      <Link
                        href="/signup"
                        className="font-medium text-[#2b2927] underline underline-offset-2"
                      >
                        Creating one takes an email.
                      </Link>
                    </>
                  }
                />
              </div>
            </div>

            <div className="mx-auto mt-auto w-full max-w-[1201px] pt-24 lg:pt-0">
              <div className="flex flex-col gap-10 lg:flex-row lg:items-start lg:justify-between">
                <div className="lg:flex-1">
                  <p className="landing-display text-[36px] leading-none text-[#f2efe5] italic">
                    Shortie
                  </p>
                  <p className="mt-3 text-[13.5px] text-[#f2efe5]/90">
                    Short links with click analytics.
                  </p>
                </div>

                <div className="flex gap-12 sm:gap-16 lg:gap-10">
                  {footerColumns.map((column) => (
                    <nav key={column.title} aria-label={column.title} className="lg:w-[200px] lg:shrink-0">
                      <p className="landing-display text-[20px] leading-6 text-[#f2efe5]">
                        {column.title}
                      </p>
                      <ul className="mt-3 space-y-3 text-[13.5px]">
                        {column.links.map((link) => (
                          <li key={link.href}>
                            <Link
                              href={link.href}
                              className={cn(
                                "text-[#f2efe5] transition-opacity hover:opacity-70",
                                focus
                              )}
                            >
                              {link.label}
                            </Link>
                          </li>
                        ))}
                      </ul>
                    </nav>
                  ))}
                </div>
              </div>

              <div className="mt-6 flex flex-col gap-3 border-t border-[#f2efe5]/25 pt-6 text-[13.5px] text-[#f2efe5] sm:flex-row sm:items-center sm:justify-between">
                <p>© 2026 Shortie</p>
                <ul className="flex flex-wrap gap-x-5 gap-y-2">
                  <li>
                    <Link href="#how" className={cn("transition-colors hover:text-[#f2efe5]", focus)}>
                      How it works
                    </Link>
                  </li>
                  <li>
                    <Link href="/report" className={cn("transition-colors hover:text-[#f2efe5]", focus)}>
                      Report abuse
                    </Link>
                  </li>
                  <li>
                    <Link
                      href="/dashboard/safety"
                      className={cn("transition-colors hover:text-[#f2efe5]", focus)}
                    >
                      Safety
                    </Link>
                  </li>
                </ul>
              </div>
            </div>
          </div>
        </div>
      </footer>
    </div>
  )
}