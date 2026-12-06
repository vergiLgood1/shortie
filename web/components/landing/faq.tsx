"use client"

import { useGSAP } from "@gsap/react"
import { gsap } from "gsap"
import { ScrollTrigger } from "gsap/ScrollTrigger"
import { useId, useRef, useState } from "react"
import Link from "next/link"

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
  const panelRef = useRef<HTMLDivElement>(null)
  const shown = useRef<number | null>(null)

  useGSAP(
    () => {
      const mm = gsap.matchMedia()

      mm.add("(prefers-reduced-motion: no-preference)", () => {
        const items = gsap.utils.toArray<HTMLElement>(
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
          items,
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

  useGSAP(
    () => {
      if (shown.current === active) return
      const first = shown.current === null
      shown.current = active
      if (first) return
      if (
        !panelRef.current ||
        !window.matchMedia(DESKTOP_QUERY).matches ||
        window.matchMedia(REDUCED_MOTION_QUERY).matches
      ) {
        return
      }
      gsap.fromTo(
        panelRef.current,
        { opacity: 0, y: 8 },
        { opacity: 1, y: 0, duration: 0.15, ease: "power2.out" }
      )
    },
    { dependencies: [active], scope: rootRef }
  )

  return (
    <div ref={rootRef}>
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
                  onClick={() => setActive(index)}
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

        <div ref={panelRef} id={`${base}-panel`} className="hidden lg:block">
          <Answer index={active} />
        </div>
      </div>
    </div>
  )
}
