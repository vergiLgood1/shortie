"use client"

import { Fragment, useEffect, useRef } from "react"
import { gsap } from "gsap"
import { ScrollTrigger } from "gsap/ScrollTrigger"

import { SCRUB } from "@/lib/motion"

gsap.registerPlugin(ScrollTrigger)

export function WordReveal({ text, className }: { text: string; className?: string }) {
  const ref = useRef<HTMLParagraphElement>(null)
  const words = text.split(" ")

  useEffect(() => {
    const mm = gsap.matchMedia()

    mm.add("(prefers-reduced-motion: no-preference)", () => {
      const nodes = gsap.utils.toArray<HTMLElement>("[data-word]", ref.current)
      gsap.fromTo(
        nodes,
        { opacity: 0.18 },
        {
          opacity: 1,
          ease: "none",
          stagger: 0.05,
          scrollTrigger: {
            trigger: ref.current,
            start: "top 78%",
            end: "bottom 45%",
            scrub: SCRUB,
          },
        }
      )
    })

    return () => mm.revert()
  }, [])

  return (
    <p ref={ref} className={className}>
      {words.map((word, index) => (
        <Fragment key={`${word}-${index}`}>
          <span data-word>{word}</span>
          {index < words.length - 1 ? " " : null}
        </Fragment>
      ))}
    </p>
  )
}