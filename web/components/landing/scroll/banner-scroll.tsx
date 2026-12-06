"use client"

import Image from "next/image"
import { Fragment, useEffect, useRef } from "react"
import { gsap } from "gsap"
import { ScrollTrigger } from "gsap/ScrollTrigger"

import { DESKTOP_QUERY, MOBILE_QUERY, REDUCED_MOTION_QUERY, SCRUB } from "@/lib/motion"

gsap.registerPlugin(ScrollTrigger)

const TEXT =
  "We read the click while the redirect is already moving, and tie every one to the link it came from. Nothing is added to the page you send people to."

const words = TEXT.split(" ")

export function BannerScroll() {
  const sectionRef = useRef<HTMLElement>(null)
  const imageRef = useRef<HTMLDivElement>(null)
  const textRef = useRef<HTMLParagraphElement>(null)

  useEffect(() => {
    const mm = gsap.matchMedia()

    mm.add(
      { desktop: DESKTOP_QUERY, mobile: MOBILE_QUERY, reduce: REDUCED_MOTION_QUERY },
      (ctx) => {
        const { desktop, reduce } = ctx.conditions as {
          desktop: boolean
          reduce: boolean
        }
        if (reduce) return

        const nodes = gsap.utils.toArray<HTMLElement>("[data-word]", textRef.current)

        if (desktop) {
          // The words' stagger extends the timeline past one unit; the zoom uses
          // that full span so it lands on 1.12 exactly when the hold ends.
          const revealSpan = 1 + 0.02 * (nodes.length - 1)

          gsap
            .timeline({
              scrollTrigger: {
                trigger: sectionRef.current,
                start: "top top",
                end: "bottom bottom",
                scrub: SCRUB,
                invalidateOnRefresh: true,
              },
            })
            .fromTo(
              imageRef.current,
              { scale: 1 },
              { scale: 1.12, ease: "none", duration: revealSpan },
              0
            )
            .fromTo(
              nodes,
              { opacity: 0.18 },
              { opacity: 1, ease: "none", duration: 1, stagger: 0.02 },
              0
            )
        } else {
          gsap.fromTo(
            nodes,
            { opacity: 0.18 },
            {
              opacity: 1,
              ease: "none",
              stagger: 0.05,
              scrollTrigger: {
                trigger: textRef.current,
                start: "top 78%",
                end: "bottom 45%",
                scrub: SCRUB,
              },
            }
          )
        }
      }
    )

    return () => mm.revert()
  }, [])

  return (
    <section
      ref={sectionRef}
      className="relative z-10 px-4 pt-16 sm:px-8 sm:pt-24 lg:mt-40 lg:pt-0 lg:motion-safe:h-[170svh]"
    >
      <div className="lg:motion-safe:sticky lg:motion-safe:top-0 lg:motion-safe:flex lg:motion-safe:h-svh lg:motion-safe:items-center lg:motion-safe:pt-[84px] lg:motion-safe:pb-6">
        <div className="relative mx-auto h-[480px] w-full max-w-7xl overflow-hidden rounded-[20px] bg-[#2a3b2f] sm:h-[680px] lg:h-[912px] lg:motion-safe:h-full lg:motion-safe:max-h-[912px]">
          <div ref={imageRef} className="absolute inset-0">
            <Image
              src="/pen.png"
              alt=""
              fill
              sizes="(min-width: 1233px) 1201px, 100vw"
              className="object-cover"
            />
          </div>
          <div aria-hidden="true" className="absolute inset-0 bg-[#1b2820]/64" />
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