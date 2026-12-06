"use client"

import { useGSAP } from "@gsap/react"
import { gsap } from "gsap"
import { ScrollTrigger } from "gsap/ScrollTrigger"
import Image from "next/image"
import { useRef, type ReactNode } from "react"

import { SCRUB } from "@/lib/motion"

gsap.registerPlugin(ScrollTrigger, useGSAP)

export function FooterParallax({ children }: { children: ReactNode }) {
  const stageRef = useRef<HTMLDivElement>(null)
  const imageRef = useRef<HTMLDivElement>(null)

  useGSAP(
    () => {
      const mm = gsap.matchMedia()

      mm.add("(prefers-reduced-motion: no-preference)", () => {
        gsap.fromTo(
          imageRef.current,
          { yPercent: -4 },
          {
            yPercent: 4,
            ease: "none",
            scrollTrigger: {
              trigger: stageRef.current,
              start: "top bottom",
              end: "bottom top",
              scrub: SCRUB,
            },
          }
        )
      })

      return () => mm.revert()
    },
    { scope: stageRef }
  )

  return (
    <div
      ref={stageRef}
      className="relative min-h-[1020px] overflow-hidden sm:min-h-[1200px] lg:min-h-[1420px]"
    >
      <div ref={imageRef} className="absolute inset-0 scale-[1.12]">
        <Image
          src="/footer.png"
          alt=""
          fill
          sizes="112vw"
          quality={90}
          className="footer-image-mask object-cover object-bottom"
        />
      </div>

      {children}
    </div>
  )
}
