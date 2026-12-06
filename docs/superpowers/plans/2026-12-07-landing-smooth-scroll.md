# Landing Smooth Scroll Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Give the landing page one smooth wheel scroll with Lenis, so the four scroll set-pieces read at the pace they were designed for.

**Architecture:** A single client component starts a Lenis instance against `window` (no wrapper, no `scrollerProxy`) and forwards every scroll to `ScrollTrigger.update`. Anchor links get a capture-phase handler because Lenis' own `anchors` option cannot cancel the browser jump. The pinned FAQ's programmatic scroll asks Lenis for the instance instead of animating `window` behind its back.

**Tech Stack:** Next.js 16 (App Router), React 19, GSAP 3.15 + `@gsap/react`, Lenis 1.3.30, Tailwind 4.

**Spec:** `docs/superpowers/specs/2026-12-07-landing-smooth-scroll-design.md`

## Global Constraints

- Landing only. `app/layout.tsx`, dashboard, auth, and settings are untouched and keep native scroll.
- No `scrollerProxy`, no `gsap.ticker` driving Lenis; Lenis keeps the real window scroll.
- No touch smoothing (`smoothTouch`/`syncTouch`): the mobile accordion keeps native momentum.
- Reduced motion: no instance at all, and a mid-session switch tears it down.
- Only `web/components/landing/smooth-scroll.tsx` is created; `app/page.tsx` and `components/landing/faq.tsx` are edited; `web/DESIGN.md` gets one sentence.
- `components/data-table.tsx`, `components/landing/link-form.tsx`, `app/[slug]/route.ts` must not be touched, and no copy changes.
- Receipts: `bun run typecheck && bun run lint && bun run build`, plus scripted browser checks at 1280×900 and 390×844.

## Review Focus

- **Two writers on one scroll position:** the FAQ click must not fight Lenis; verify the pin still steps 1 → 6 and releases with Lenis running.
- **Sticky integrity:** the FAQ stage and the banner stay at `top: 0` for the whole hold; a `scrollerProxy` or a ticker race would tear them.
- **Reduced motion:** no `html.lenis` class, no instance, everything already in its final state.
- **Scope:** `/dashboard` must not have `html.lenis`.
- **Anchor clicks:** eased, land on the block, and a browser with no JS/instance falls back to the native jump.
- **Cleanup:** `lenis.destroy()` on unmount removes the class and the listeners; StrictMode's double-invoke must not leave two instances.

---

### Task 1: Start Lenis on the landing page

**Files:**
- Create: `web/components/landing/smooth-scroll.tsx`
- Modify: `web/app/page.tsx` (render the component once)
- Modify: `web/DESIGN.md` (one sentence in the landing exception)

**Interfaces:**
- Consumes: `REDUCED_MOTION_QUERY` from `@/lib/motion`; `Lenis` from `lenis`; `ScrollTrigger` and `gsap` already registered by the landing set-pieces.
- Produces: a mounted Lenis instance registered at `Lenis.get(document.documentElement)` for Task 2 to reuse; the `html.lenis` class on `/`; eased `a[href^="#"]` clicks.

- [ ] **Step 1: Create the component**

```tsx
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
      if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return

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
```

- [ ] **Step 2: Render it once, last in the landing tree**

In `web/app/page.tsx`, add the import next to the other landing imports:

```tsx
import { SmoothScroll } from "@/components/landing/smooth-scroll"
```

Render it as the last child inside the root `<div>`, after `</footer>`:

```tsx
      <footer>
        <FooterParallax>
          ...
        </FooterParallax>
      </footer>
      <SmoothScroll />
    </div>
```

Last in document order means its effect runs after the set-pieces have created
their triggers, so the `ScrollTrigger.refresh()` on start mints their correct
positions in one pass.

- [ ] **Step 3: Name Lenis in the design contract**

In `web/DESIGN.md`, extend the landing exception sentence that lists the
set-pieces. After the clause describing the FAQ hold, add:

```
On the landing page the wheel is driven by Lenis, so those set-pieces move at
one authored pace; no other route is smoothed.
```

- [ ] **Step 4: Gate**

```bash
cd web && bun run typecheck && bun run lint && bun run build
```

Expected: clean; the build log may keep the pre-existing `Google Sans Flex`
warning.

- [ ] **Step 5: Verify in the browser at 1280×900**

```bash
cd web && bun run build && (bun run start -p 3100 &) ; sleep 4
```

Drive Chrome (viewport `1280x900x1`, `prefers-reduced-motion: no-preference`):

- `document.documentElement.classList.contains("lenis")` is `true` on `/`.
- One wheel notch moves the page, and the page stops with the wheel (scrollY
  stable after ~1s with no further input).
- The FAQ pin still steps 1 → 6: the ink question equals the visible panel at
  each of six scroll positions, stage height constant, and the stage releases
  past the block.
- The banner hold still scales its image and finishes its sentence.
- Clicking a nav anchor lands on its block without an instant jump; measure
  `window.scrollY` after ~1.2s against the element's document position.

- [ ] **Step 6: Commit**

```bash
git add web/components/landing/smooth-scroll.tsx web/app/page.tsx web/DESIGN.md
git commit -m "feat(web): smooth the landing scroll with Lenis"
```

---

### Task 2: Let the FAQ click through Lenis, then verify the whole page

**Files:**
- Modify: `web/components/landing/faq.tsx`

**Interfaces:**
- Consumes: `Lenis.get(document.documentElement)` (the instance Task 1 mounts, or `null`).
- Produces: one click path that eases through the active scroller.

- [ ] **Step 1: Branch the programmatic scroll**

In `web/components/landing/faq.tsx`, add the import:

```tsx
import Lenis from "lenis"
```

Replace the native scroll inside `jumpTo`:

```tsx
    releaseLock()
    locked.current = true
    lockTarget.current = target

    // Lenis owns the scroll while it runs on the landing page; a native smooth
    // scroll would fight its frame loop. Fall back where no instance exists.
    const scroller = Lenis.get(document.documentElement)
    if (scroller) {
      scroller.scrollTo(target, { duration: 0.8 })
    } else {
      window.scrollTo({ top: target, behavior: "smooth" })
    }
```

The lock still releases on arrival (within 4px of `target`), on `wheel`/
`touchmove`, or after 1200ms, because Lenis' scroll callback drives
`ScrollTrigger.update`, which drives the driver's `onUpdate`.

- [ ] **Step 2: Gate**

```bash
cd web && bun run typecheck && bun run lint && bun run build
```

- [ ] **Step 3: Verify the FAQ click with Lenis running**

At 1280×900 with Lenis active, from step 1, click question 5:

- The active question and visible panel reach 5 immediately, and stay 5.
- No intermediate answer lights up during the flight (sample each frame; never
  two answers above 0.25 opacity, never answer 2/3/4 at 1).
- `window.scrollY` lands within a few pixels of `rootTop + (5 / 6) × travel`
  (clamped to max scroll).
- Clicking the already-active question does not move the page.
- Two clicks in quick succession settle on the second target.

- [ ] **Step 4: Verify reduced motion, mobile, and the dashboard**

- `prefers-reduced-motion: reduce` at 1280×900: no `html.lenis` class, FAQ is
  `position: relative` with instant swaps, a question click does not scroll, and
  a nav anchor jumps natively.
- Mobile 390×844: no `html.lenis` (touch is not smoothed — confirm the class is
  present but `scrollTo` behaviour is native), the accordion opens one answer,
  no horizontal overflow, and a question click does not scroll the page.
- `/dashboard` at 1280×900: no `html.lenis` class; the page scrolls natively and
  the data table is unchanged.

- [ ] **Step 5: Commit**

```bash
git add web/components/landing/faq.tsx
git commit -m "fix(web): ease the FAQ click through the smooth scroller"
```
