"use client"

import { useEffect } from "react"
import Lenis from "lenis"
import { ScrollTrigger } from "gsap/ScrollTrigger"

import "lenis/dist/lenis.css"

import { REDUCED_MOTION_QUERY } from "@/lib/motion"

export function SmoothScroll() {
  useEffect(() => {
    const query = window.matchMedia(REDUCED_MOTION_QUERY)
    let lenis: Lenis | null = null
    let cancelled = false

    const scrollToAnchor = (event: MouseEvent) => {
      if (!lenis || event.defaultPrevented || event.button !== 0) return
      if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey)
        return

      const link = (event.target as Element | null)?.closest?.('a[href^="#"]')
      const hash = link?.getAttribute("href")
      if (!hash || hash === "#") return

      const target = document.querySelector(hash)
      if (!target) return

      event.preventDefault()
      lenis.scrollTo(target as HTMLElement)
    }

    const stop = () => {
      document.removeEventListener("click", scrollToAnchor, true)
      lenis?.destroy()
      lenis = null
    }

    const start = () => {
      if (lenis || query.matches) return

      lenis = new Lenis({ autoRaf: true, smoothWheel: true })
      lenis.on("scroll", ScrollTrigger.update)
      document.addEventListener("click", scrollToAnchor, true)

      ScrollTrigger.refresh()
    }

    const refresh = () => {
      if (!cancelled) ScrollTrigger.refresh()
    }

    start()
    query.addEventListener("change", start)
    query.addEventListener("change", stop)

    document.fonts?.ready.then(refresh)
    window.addEventListener("load", refresh, { once: true })

    return () => {
      cancelled = true
      query.removeEventListener("change", start)
      query.removeEventListener("change", stop)
      window.removeEventListener("load", refresh)
      stop()
    }
  }, [])

  return null
}
