"use client"

import { useGSAP } from "@gsap/react"
import { gsap } from "gsap"
import { ScrollTrigger } from "gsap/ScrollTrigger"
import Lenis from "lenis"
import Image from "next/image"
import Link from "next/link"
import { useId, useRef, useState } from "react"

import { DESKTOP_QUERY, REDUCED_MOTION_QUERY, REVEAL } from "@/lib/motion"
import { cn } from "@/lib/utils"

gsap.registerPlugin(ScrollTrigger, useGSAP)

const items = [
  {
    question: "Do I need an account?",
    answer:
      "Not to open a link. Redirects are public. Creating and managing links needs an account, because someone has to own the click count.",
  },
  {
    question: "Why verify my email?",
    answer:
      "Once, before your first link. It keeps the redirect service from becoming an anonymous spam relay, and it is the only thing standing between a stranger and your slug.",
  },
  {
    question: "Can I change a destination?",
    answer:
      "Yes. Edit the destination from the table and the short link stays the same. The clicks that already happened keep their record.",
  },
  {
    question: "What does disabling do?",
    answer:
      "The link answers 404 instead of redirecting, and the redirect cache drops it within a minute. The record stays, so you can turn it back on.",
  },
  {
    question: "Are bots counted?",
    answer:
      "No. Crawlers and link previewers are filtered before the click is written, so the number you see is people who actually followed the link.",
  },
  {
    question: "Can I delete everything?",
    answer:
      "Deleting your account removes your links, their clicks, and your sessions. There is no export left behind to clean up afterwards.",
  },
]

function Answer({ index }: { index: number }) {
  return (
    <div>
      <p className="max-w-[440px] text-[17px] leading-[1.55] text-[#2b2927] lg:text-[24px] lg:leading-[36px]">
        {items[index].answer}
      </p>
      <Link
        href="#how"
        className="mt-5 inline-flex items-center gap-1.5 text-[15px] font-semibold text-primary underline-offset-4 hover:underline focus-visible:rounded-sm focus-visible:ring-2 focus-visible:ring-primary/50 focus-visible:outline-none lg:text-[16px] lg:leading-[21px]"
      >
        See how the record works
        <span aria-hidden="true">→</span>
      </Link>
    </div>
  )
}

export function Faq() {
  const [active, setActive] = useState(0)
  const base = useId()
  const rootRef = useRef<HTMLDivElement>(null)
  const headingRef = useRef<HTMLHeadingElement>(null)
  const subtitleRef = useRef<HTMLParagraphElement>(null)
  const locked = useRef(false)
  const lockTarget = useRef<number | null>(null)
  const lockCleanup = useRef<(() => void) | null>(null)

  useGSAP(
    () => {
      const mm = gsap.matchMedia()

      mm.add("(prefers-reduced-motion: no-preference)", () => {
        const nodes = gsap.utils.toArray<HTMLElement>(
          "[data-faq-item]",
          rootRef.current
        )

        const timeline = gsap.timeline({
          scrollTrigger: {
            trigger: rootRef.current,
            start: "top 75%",
            once: true,
          },
        })

        timeline.from(headingRef.current, {
          autoAlpha: 0,
          y: 20,
          duration: REVEAL.duration,
          ease: REVEAL.ease,
        })
        timeline.from(
          subtitleRef.current,
          { autoAlpha: 0, y: 20, duration: REVEAL.duration, ease: REVEAL.ease },
          0.08
        )
        timeline.from(
          nodes,
          {
            autoAlpha: 0,
            y: REVEAL.distance,
            duration: REVEAL.duration,
            ease: REVEAL.ease,
            stagger: REVEAL.stagger,
          },
          0.16
        )
      })

      let cancelled = false
      const refresh = () => {
        if (!cancelled) ScrollTrigger.refresh()
      }

      document.fonts?.ready.then(refresh)
      window.addEventListener("load", refresh, { once: true })

      return () => {
        cancelled = true
        window.removeEventListener("load", refresh)
        mm.revert()
      }
    },
    { scope: rootRef }
  )

  const releaseLock = () => {
    locked.current = false
    lockTarget.current = null
    const cleanup = lockCleanup.current
    lockCleanup.current = null
    cleanup?.()
  }

  useGSAP(
    () => {
      const mm = gsap.matchMedia()

      mm.add(
        { desktop: DESKTOP_QUERY, reduce: REDUCED_MOTION_QUERY },
        (ctx) => {
          const { desktop, reduce } = ctx.conditions as {
            desktop: boolean
            reduce: boolean
          }
          if (!desktop || reduce) return

          const stepAt = (progress: number) =>
            Math.min(items.length - 1, Math.floor(progress * items.length))

          const trigger = ScrollTrigger.create({
            trigger: rootRef.current,
            start: "top top",
            end: "bottom bottom",
            onRefresh: (self) => {
              if (locked.current) return
              setActive(stepAt(self.progress))
            },
            onUpdate: (self) => {
              if (locked.current) {
                const target = lockTarget.current
                if (target !== null && Math.abs(window.scrollY - target) < 4) {
                  releaseLock()
                }
                return
              }
              setActive(stepAt(self.progress))
            },
          })

          return () => trigger.kill()
        }
      )

      return () => mm.revert()
    },
    { scope: rootRef }
  )

  const jumpTo = (index: number) => {
    setActive(index)

    const root = rootRef.current
    const pinLive =
      !!root &&
      window.matchMedia(DESKTOP_QUERY).matches &&
      !window.matchMedia(REDUCED_MOTION_QUERY).matches
    if (!pinLive || !root) return

    const travel = root.offsetHeight - window.innerHeight
    if (travel <= 0 || index === active) return

    // offsetTop is relative to the nearest positioned ancestor, so measure the
    // root in document space instead.
    const rootTop = root.getBoundingClientRect().top + window.scrollY
    const maxScroll = document.documentElement.scrollHeight - window.innerHeight
    const target = Math.min(
      maxScroll,
      rootTop + (index / items.length) * travel + 1
    )

    releaseLock()
    locked.current = true
    lockTarget.current = target

    // `scrollend` fires before a smooth scroll has moved, so the lock is
    // released when the scroll completes, when the reader takes over, or after
    // a timeout as a backstop. The cleanup is swapped in only after the new
    // listeners exist, so a superseded lock removes exactly its own pair.
    const release = () => releaseLock()
    window.addEventListener("wheel", release, { once: true, passive: true })
    window.addEventListener("touchmove", release, { once: true, passive: true })
    const timer = window.setTimeout(release, 1200)
    lockCleanup.current = () => {
      window.removeEventListener("wheel", release)
      window.removeEventListener("touchmove", release)
      window.clearTimeout(timer)
    }

    // Lenis owns the scroll while it runs on the landing page; a native smooth
    // scroll would fight its frame loop. Fall back where no instance exists.
    const scroller = Lenis.get(document.documentElement)
    if (scroller) {
      scroller.scrollTo(target, { duration: 0.8, onComplete: release })
    } else {
      window.scrollTo({ top: target, behavior: "smooth" })
    }
  }

  return (
    <div
      ref={rootRef}
      className="relative [@media(scripting:enabled)]:lg:motion-safe:h-[420svh]"
    >
      <div className="relative lg:flex lg:flex-col lg:justify-center lg:pt-[77px] [@media(scripting:enabled)]:lg:motion-safe:sticky [@media(scripting:enabled)]:lg:motion-safe:top-0 [@media(scripting:enabled)]:lg:motion-safe:h-svh">
        <div className="relative z-10 mx-auto w-full max-w-[1201px]">
          <Image
            src="/left-tree.png"
            alt=""
            aria-hidden="true"
            width={416}
            height={874}
            className="pointer-events-none absolute -bottom-44 -z-10 hidden w-[285px] select-none 2xl:-left-[300px] 2xl:block 2xl:w-[320px]"
          />
          <Image
            src="/right-tree.png"
            alt=""
            aria-hidden="true"
            width={416}
            height={874}
            className="pointer-events-none absolute -bottom-16 -z-10 hidden w-[225px] rotate-2 opacity-85 select-none 2xl:-right-[234px] 2xl:block 2xl:w-[250px]"
          />

          <h2
            ref={headingRef}
            className="landing-display text-[40px] leading-[1.05] tracking-[-0.02em] sm:text-[48px] lg:text-[56px] lg:leading-[60px]"
          >
            Frequently asked questions
          </h2>
          <p
            ref={subtitleRef}
            className="mt-3 text-[17px] leading-7 text-[#6b665f] lg:text-[19px]"
          >
            What link owners ask us.
          </p>

          <div className="mt-12 lg:mt-[56px] lg:grid lg:grid-cols-[560px_1fr] lg:items-start lg:gap-[60px]">
            <ul className="flex flex-col lg:gap-4">
              {items.map((item, index) => {
                const open = index === active
                return (
                  <li key={item.question} data-faq-item>
                    <button
                      type="button"
                      aria-expanded={open}
                      aria-controls={`${base}-answer-${index}`}
                      onClick={() => jumpTo(index)}
                      className={cn(
                        "landing-display block w-full py-[9px] text-left text-[28px] leading-[1.12] tracking-[-0.02em] transition-colors focus-visible:rounded-sm focus-visible:ring-2 focus-visible:ring-primary/50 focus-visible:outline-none sm:text-[36px] lg:py-0 lg:text-[44px] lg:leading-[48px] lg:whitespace-nowrap",
                        open
                          ? "text-[#2b2927]"
                          : "text-[#8b857d] hover:text-[#6b665f]"
                      )}
                    >
                      {item.question}
                    </button>

                    <div
                      className={cn(
                        "grid overflow-hidden motion-safe:transition-[grid-template-rows,opacity] motion-safe:duration-150 lg:hidden",
                        open
                          ? "grid-rows-[1fr] opacity-100"
                          : "grid-rows-[0fr] opacity-0"
                      )}
                    >
                      <div className="min-h-0">
                        <div
                          id={`${base}-answer-${index}`}
                          aria-hidden={!open}
                          inert={!open}
                          className="pt-2 pb-4"
                        >
                          <Answer index={index} />
                        </div>
                      </div>
                    </div>
                  </li>
                )
              })}
            </ul>

            <div className="hidden lg:grid">
              {items.map((item, index) => {
                const current = index === active
                return (
                  <div
                    key={item.question}
                    id={`${base}-panel-${index}`}
                    aria-hidden={!current}
                    inert={!current}
                    className={cn(
                      "pointer-events-none col-start-1 row-start-1 opacity-0 motion-safe:transition-opacity motion-safe:duration-100",
                      current &&
                        "pointer-events-auto opacity-100 motion-safe:delay-100 motion-safe:duration-150"
                    )}
                  >
                    <Answer index={index} />
                  </div>
                )
              })}
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
