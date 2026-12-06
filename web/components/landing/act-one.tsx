"use client"

import { GaugeIcon } from "lucide-react"
import Image from "next/image"
import Link from "next/link"
import { useEffect, useRef } from "react"
import { gsap } from "gsap"
import { ScrollTrigger } from "gsap/ScrollTrigger"

import { ClickDial, DIAL_TOTAL } from "@/components/landing/click-dial"
import { focus, primaryCta, quietCta } from "@/components/landing/landing-styles"
import { LinkForm } from "@/components/landing/link-form"
import { DESKTOP_QUERY, REDUCED_MOTION_QUERY, REVEAL, SCRUB } from "@/lib/motion"
import { cn } from "@/lib/utils"

gsap.registerPlugin(ScrollTrigger)

const recordRows = [
  {
    title: "Clicks",
    body: "Every redirect writes one row. Crawlers are filtered before they reach the count.",
    status: "Live",
  },
  {
    title: "Devices",
    body: "Mobile 61%, desktop 39%, read from the user agent on the way through.",
    status: "Split",
  },
  {
    title: "Countries",
    body: "Resolved at the edge, so the page you link to sets no cookie of its own.",
    status: "Edge",
  },
  {
    title: "Referrers",
    body: "news.ycombinator.com sent 214 of them. The rest arrived with no referrer at all.",
    status: "Top",
  },
  {
    title: "Bots",
    body: "31 preview crawlers filtered out before the row was written.",
    status: "Filtered",
  },
  {
    title: "Cache",
    body: "A repeat click answers in 8 ms, straight from the redirect cache.",
    status: "Fast",
  },
]

export function ActOne() {
  const rootRef = useRef<HTMLDivElement>(null)
  const stageRef = useRef<HTMLElement>(null)
  const copyRef = useRef<HTMLDivElement>(null)
  const formRef = useRef<HTMLDivElement>(null)
  const showcaseRef = useRef<HTMLElement>(null)
  const slugRef = useRef<HTMLParagraphElement>(null)
  const cloneRef = useRef<HTMLDivElement>(null)
  const dialRef = useRef<HTMLDivElement>(null)
  const rowsRef = useRef<HTMLUListElement>(null)

  useEffect(() => {
    const mm = gsap.matchMedia()

    mm.add(
      {
        desktop: DESKTOP_QUERY,
        mobile: "(max-width: 1023.98px)",
        reduce: REDUCED_MOTION_QUERY,
      },
      (ctx) => {
        const { desktop, reduce } = ctx.conditions as {
          desktop: boolean
          reduce: boolean
        }
        if (reduce) return

        const dial = dialRef.current
        const totalEl = dial?.querySelector<HTMLElement>("[data-dial-total]")
        const lines = dial ? gsap.utils.toArray<SVGLineElement>("[data-dial-line]", dial) : []

        lines.forEach((line) => {
          const length = line.getTotalLength()
          gsap.set(line, { strokeDasharray: length, strokeDashoffset: length })
        })

        const counter = { value: 0 }
        if (totalEl) totalEl.textContent = "0"

        const countTo = (duration: number) => ({
          value: DIAL_TOTAL,
          snap: { value: 1 },
          ease: "none",
          duration,
          onUpdate: () => {
            if (totalEl) totalEl.textContent = Math.round(counter.value).toLocaleString("en-US")
          },
        })

        if (desktop) {
          const rows = Array.from(rowsRef.current?.children ?? [])
          gsap.set(rows, { opacity: 0, y: REVEAL.distance })

          const placeClone = (progress: number) => {
            if (!formRef.current || !slugRef.current || !cloneRef.current) return
            const from = formRef.current.getBoundingClientRect()
            const to = slugRef.current.getBoundingClientRect()
            const sx = from.left + from.width / 2
            const sy = from.top + from.height / 2
            const tx = to.left + to.width / 2
            const ty = to.top + to.height / 2
            const arc = Math.sin(progress * Math.PI) * 60
            gsap.set(cloneRef.current, {
              x: sx + (tx - sx) * progress,
              y: sy + (ty - sy) * progress - arc,
              opacity: progress > 0.03 && progress < 0.94 ? 1 : 0,
            })
          }

          const tl = gsap.timeline({
            scrollTrigger: {
              trigger: showcaseRef.current,
              start: "top 75%",
              end: "top 20%",
              scrub: SCRUB,
              invalidateOnRefresh: true,
              onUpdate: (self) => placeClone(self.progress),
            },
          })

          tl.to(copyRef.current, { y: -32, opacity: 0, ease: "none", duration: 0.55 }, 0)
          tl.to(
            lines,
            { strokeDashoffset: 0, stagger: 0.01, ease: "none", duration: 0.15 },
            0.55
          )
          tl.to(counter, countTo(0.45), 0.55)
          tl.to(
            rows,
            {
              y: 0,
              opacity: 1,
              stagger: 0.05,
              ease: "none",
              duration: 0.3,
            },
            0.45
          )
        } else {
          const tl = gsap.timeline({
            scrollTrigger: {
              trigger: showcaseRef.current,
              start: "top 85%",
              once: true,
            },
          })

          tl.from(showcaseRef.current, {
            y: REVEAL.distance,
            opacity: 0,
            duration: REVEAL.duration,
            ease: REVEAL.ease,
          })
            .to(lines, { strokeDashoffset: 0, stagger: 0.015, ease: "none", duration: 0.35 }, 0)
            .to(counter, countTo(0.8), 0)
            .from(
              Array.from(rowsRef.current?.children ?? []),
              {
                y: REVEAL.distance,
                opacity: 0,
                stagger: REVEAL.stagger,
                duration: 0.4,
                ease: REVEAL.ease,
              },
              0.2
            )
        }
      }
    )

    document.fonts?.ready.then(() => ScrollTrigger.refresh())

    return () => mm.revert()
  }, [])

  return (
    <div ref={rootRef} className="relative">
      {/* HERO SECTION */}
      <section
        ref={stageRef}
        data-hero-stage
        className="relative pt-10 sm:pt-14 lg:sticky lg:top-0 lg:z-0 lg:pt-[62px]"
      >
        <Image
          src="/left-tree.png"
          alt=""
          aria-hidden="true"
          width={416}
          height={874}
          loading="eager"
          className="pointer-events-none absolute -bottom-24 -left-10 z-0 block w-[125px] opacity-75 select-none sm:-bottom-40 sm:-left-12 sm:w-[190px] sm:opacity-90 lg:-bottom-100 lg:-left-14 lg:w-[300px] lg:opacity-100 xl:left-0 xl:w-[340px]"
        />
        <Image
          src="/right-tree.png"
          alt=""
          aria-hidden="true"
          width={416}
          height={874}
          loading="eager"
          className="pointer-events-none absolute -bottom-20 -right-10 z-0 block w-[130px] opacity-75 select-none sm:-bottom-36 sm:-right-12 sm:w-[195px] sm:opacity-90 lg:-bottom-80 lg:-right-14 lg:w-[310px] lg:opacity-100 xl:right-0 xl:w-[350px]"
        />

        <div
          ref={copyRef}
          data-hero-copy
          className="relative z-10 mx-auto flex w-full max-w-[920px] flex-col items-center px-5 pb-16 text-center sm:pb-20 lg:pb-[104px]"
        >
          <p className="inline-flex h-9 items-center gap-2 rounded-md bg-[#ebe7da] px-3.5 text-[13px] text-[#2b2927]">
            <GaugeIcon className="size-3.5 text-[#6b665f]" aria-hidden="true" />
            Fast redirects, quiet analytics
          </p>

          <h1 className="landing-display mt-8 text-[50px] leading-[1.04] tracking-[-0.03em] text-balance sm:text-[72px] sm:leading-[1.02] lg:mt-[34px] lg:text-[96px] lg:leading-[96px]">
            Short links, with
            <br />
            <em className="italic">the clicks that come back.</em>
          </h1>

          <p className="mt-6 max-w-[640px] text-[15px] leading-[1.6] text-pretty text-[#6b665f] sm:mt-[30px] sm:text-[20px] sm:leading-7">
            A short link hides where it goes and who followed it. Shortie shows the count, the
            device, and the country, read once at the redirect, with no script on the page you send
            people to.
          </p>

          <div ref={formRef} data-hero-form className="mt-8 w-full sm:mt-[34px]">
            <LinkForm
              microcopy="Takes a second. Opening a link needs no account."
              autoFocus={false}
            />
          </div>
        </div>
      </section>

      {/* LINKS SHOWCASE SECTION */}
      <section
        ref={showcaseRef}
        data-showcase
        id="links"
        className="relative z-10 scroll-mt-24 px-3 sm:px-4"
      >
        <div className="relative mx-auto w-full max-w-7xl overflow-hidden rounded-[20px]">
          <Image
            src="/hero.png"
            alt=""
            fill
            sizes="(min-width: 1280px) 1280px, 100vw"
            loading="eager"
            className="object-cover object-top"
          />
          <div
            aria-hidden="true"
            className="absolute inset-0 bg-[linear-gradient(180deg,rgba(242,239,229,0.05)_0%,rgba(242,239,229,0.14)_55%,rgba(242,239,229,0.32)_100%)]"
          />

          <div className="relative p-4 sm:p-8 lg:grid lg:grid-cols-2 lg:gap-5 lg:px-8 lg:pt-10 lg:pb-9">
            <div className="flex flex-col rounded-[24px] bg-[#fcfbf4] p-6 shadow-[0_30px_80px_-30px_rgba(43,41,39,0.4)] sm:p-[28px_30px_26px]">
              <div className="flex items-center justify-between gap-4">
                <p className="text-[13.5px] text-[#6b665f]">Sample link</p>
                <p ref={slugRef} data-slug-target className="font-mono text-[13px] text-[#2b2927]">
                  /spring-sale
                </p>
              </div>

              <div ref={dialRef} className="mt-4 flex flex-1 items-center justify-center lg:mt-0">
                <ClickDial />
              </div>

              <div className="mt-6 border-t border-[#2b2927]/10 pt-5">
                <p className="text-[15px] font-medium tabular-nums">
                  3 countries, 2 devices, 8 referrers.
                </p>
                <p className="mt-1 text-[13px] text-[#6b665f]">
                  Counts update as the redirect runs.
                </p>
                <Link
                  href="/signup"
                  className={cn(
                    "mt-3 inline-flex items-center gap-1.5 text-[14px] font-semibold text-primary underline-offset-4 hover:underline",
                    focus
                  )}
                >
                  See it on your own link
                  <span aria-hidden="true">→</span>
                </Link>
              </div>
            </div>

            <ul ref={rowsRef} className="mt-4 flex flex-col gap-2.5 lg:mt-0">
              {recordRows.map((row) => (
                <li
                  key={row.title}
                  data-record-row
                  className="flex items-start justify-between gap-4 rounded-2xl bg-[#fcfbf4] px-[22px] py-[17px] shadow-[0_14px_40px_-22px_rgba(43,41,39,0.45)] lg:flex-1"
                >
                  <div className="min-w-0 flex-1">
                    <p className="text-[15px] font-medium">{row.title}</p>
                    <p className="mt-1 text-[13px] leading-[18px] text-[#6b665f]">{row.body}</p>
                  </div>
                  <p className="shrink-0 pt-0.5 text-[10px] font-medium tracking-[0.12em] text-[#6b665f] uppercase">
                    {row.status}
                  </p>
                </li>
              ))}
            </ul>

            <div className="mt-7 flex flex-col gap-5 sm:flex-row sm:items-center sm:justify-between lg:col-span-2 lg:mt-2">
              <div>
                <p className="text-[18px] font-medium">Want the same for your links?</p>
                <p className="mt-1 text-[14px] leading-5 text-[#6b665f]">
                  Create an account, pick a slug, and the table fills in.
                </p>
              </div>
              <div className="flex flex-wrap items-center gap-3">
                <Link href="/signup" className={cn(primaryCta, focus)}>
                  Create account
                </Link>
                <Link href="#how" className={quietCta}>
                  How it works
                </Link>
              </div>
            </div>
          </div>
        </div>
      </section>

      <div
        ref={cloneRef}
        data-slug-clone
        aria-hidden="true"
        className="pointer-events-none fixed top-0 left-0 z-40 rounded-lg bg-[#fcfbf4] px-2.5 py-1 font-mono text-[13px] text-[#2b2927] opacity-0 shadow-[0_14px_40px_-22px_rgba(43,41,39,0.45)] ring-1 ring-[#2b2927]/10 select-none"
      >
        /spring-sale
      </div>
    </div>
  )
}