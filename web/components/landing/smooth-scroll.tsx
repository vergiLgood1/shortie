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

      const node = event.target
      const link = node instanceof Element ? node.closest('a[href^="#"]') : null
      const hash = link?.getAttribute("href")
      if (!hash || hash === "#") return

      // `querySelector` throws on ids that are not valid selectors (a leading
      // digit, a colon), so resolve the id the way Lenis does.
      const target = document.getElementById(decodeURIComponent(hash.slice(1)))
      if (!target) return

      event.preventDefault()
      lenis.scrollTo(target)

      // Native hash navigation moves the sequential focus start and records a
      // history entry; keep both now that the default is cancelled.
      history.pushState(null, "", hash)
      if (!target.hasAttribute("tabindex"))
        target.setAttribute("tabindex", "-1")
      target.focus({ preventScroll: true })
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

    const sync = () => {
      if (query.matches) stop()
      else start()
    }

    start()
    query.addEventListener("change", sync)

    document.fonts?.ready.then(refresh)
    window.addEventListener("load", refresh, { once: true })

    return () => {
      cancelled = true
      query.removeEventListener("change", sync)
      window.removeEventListener("load", refresh)
      stop()
    }
  }, [])

  return null
}
