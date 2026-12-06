"use client"

import { useGSAP } from "@gsap/react"
import { gsap } from "gsap"
import { ScrollTrigger } from "gsap/ScrollTrigger"
import Image from "next/image"
import { Fragment, useRef } from "react"

import {
  DESKTOP_QUERY,
  MOBILE_QUERY,
  REDUCED_MOTION_QUERY,
  SCRUB,
} from "@/lib/motion"

gsap.registerPlugin(ScrollTrigger, useGSAP)

const TEXT =
  "We read the click while the redirect is already moving, and tie every one to the link it came from. Nothing is added to the page you send people to."

const words = TEXT.split(" ")

export function BannerScroll() {
  const sectionRef = useRef<HTMLElement>(null)
  const imageRef = useRef<HTMLDivElement>(null)
  const textRef = useRef<HTMLParagraphElement>(null)

  useGSAP(
    () => {
      const mm = gsap.matchMedia()

      mm.add(
        {
          desktop: DESKTOP_QUERY,
          mobile: MOBILE_QUERY,
          reduce: REDUCED_MOTION_QUERY,
        },
        (ctx) => {
          const { desktop, reduce } = ctx.conditions as {
            desktop: boolean
            mobile: boolean
            reduce: boolean
          }

          if (reduce) return

          const nodes = gsap.utils.toArray<HTMLElement>(
            "[data-word]",
            textRef.current
          )

          // Each word has its own short animation interval.
          const wordStep = desktop ? 0.035 : 0.04

          // Total duration = number of words × interval.
          const revealDuration = wordStep * nodes.length

          // Every word starts dim before the scrub runs. Lazy fromTo start
          // values leave words ahead of the playhead fully lit on first pass.
          gsap.set(nodes, { opacity: 0.18 })

          if (desktop) {
            const timeline = gsap.timeline({
              scrollTrigger: {
                trigger: sectionRef.current,
                start: "top top",
                end: "bottom bottom",
                scrub: SCRUB,
                invalidateOnRefresh: true,
              },
            })

            // Background image zoom.
            timeline.fromTo(
              imageRef.current,
              { scale: 1 },
              {
                scale: 1.12,
                duration: revealDuration,
                ease: "none",
              },
              0
            )

            // True sequential word reveal.
            timeline.to(
              nodes,
              {
                opacity: 1,
                duration: wordStep,
                stagger: {
                  each: wordStep,
                  from: "start",
                },
                ease: "none",
              },
              0
            )
          } else {
            // Mobile word reveal.
            gsap.to(nodes, {
              opacity: 1,
              duration: wordStep,
              stagger: {
                each: wordStep,
                from: "start",
              },
              ease: "none",
              scrollTrigger: {
                trigger: textRef.current,
                start: "top 78%",
                end: "bottom 45%",
                scrub: SCRUB,
              },
            })
          }
        }
      )

      return () => mm.revert()
    },
    { scope: sectionRef }
  )

  return (
    <section
      ref={sectionRef}
      className="relative z-10 px-4 pt-16 sm:px-8 sm:pt-24 lg:mt-40 lg:pt-0 lg:motion-safe:h-[170svh]"
    >
      <div className="lg:motion-safe:sticky lg:motion-safe:top-0 lg:motion-safe:flex lg:motion-safe:h-svh lg:motion-safe:items-center lg:motion-safe:pt-[84px] lg:motion-safe:pb-6">
        <div className="relative mx-auto h-[480px] w-full max-w-7xl overflow-hidden rounded-[20px] bg-[#2a3b2f] sm:h-[680px] lg:h-[912px] lg:motion-safe:h-full lg:motion-safe:max-h-[912px]">
          {/* Background image */}
          <div ref={imageRef} className="absolute inset-0">
            <Image
              src="/pen.png"
              alt=""
              fill
              sizes="(min-width: 1233px) 1201px, 100vw"
              className="object-cover"
            />
          </div>

          {/* Dark overlay */}
          <div
            aria-hidden="true"
            className="absolute inset-0 bg-[#1b2820]/64"
          />

          {/* Word reveal */}
          <div className="relative flex size-full items-center justify-center px-6 sm:px-10">
            <p
              ref={textRef}
              className="landing-display max-w-[920px] text-center text-[26px] leading-[1.22] tracking-[-0.02em] text-balance text-[#d8d4c6] sm:text-[36px] lg:text-[64px] lg:leading-[78px]"
            >
              {words.map((word, index) => (
                <Fragment key={`${word}-${index}`}>
                  <span data-word>{word}</span>
                  {index < words.length - 1 ? " " : null}
                </Fragment>
              ))}
            </p>
          </div>
        </div>
      </div>
    </section>
  )
}
