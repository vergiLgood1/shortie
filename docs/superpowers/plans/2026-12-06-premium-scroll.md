# Premium Landing Scroll Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Give the landing page three scroll set-pieces (hero handoff, banner word reveal, footer parallax) plus a 400ms brand preloader, without changing any copy, route, or product screen.

**Architecture:** `app/page.tsx` stays a server component. Three client islands under `components/landing/` own the motion: `act-one.tsx` (hero + showcase, CSS sticky stage + one ScrollTrigger scrub), `scroll/word-reveal.tsx` (scrubbed word opacity), `scroll/footer-parallax.tsx` (scrubbed image translate). `scroll/preloader.tsx` is server markup plus a blocking-free inline script. `gsap` is the only new dependency; Lenis and `@gsap/react` are intentionally absent.

**Tech Stack:** Next 16.4.6 (App Router), React 19.3.1, Tailwind 4, bun, `next/image`, GSAP 3 + ScrollTrigger.

**Spec:** `docs/superpowers/specs/2026-12-06-premium-scroll-design.md`

## Global Constraints

- One new dependency: `gsap`. Install with `bun add gsap`, never npm/pnpm. No Lenis, no `@gsap/react`, no Three.js.
- Only the landing page changes. `DESIGN.md:145` still governs product UI: 150ms colour/opacity, 100ms popovers.
- No copy changes and no new routes. `app/[slug]/route.ts` owns every unmatched single-segment path.
- `.landing` keeps its fixed cream world in both themes. Motion must not branch on theme.
- Above `lg` (1024px) the hero is a CSS sticky stage. Below `lg` there is no sticky and every effect degrades to a one-time reveal.
- Markup ships in its final state. GSAP only ever animates *from* a hidden state, so no-JS and reduced motion both show the finished page.
- `prefers-reduced-motion: reduce` registers no timeline, shows no clone, and hides the preloader.
- Anchors `#links`, `#how`, `#faq` must keep landing on their own section.
- `web/` has no JS test runner. Each task's gate is `bun run typecheck`, `bun run lint`, `bun run build`, plus the browser assertions written into that task.
- No element gets a hand-written `will-change`; GSAP's transform hints are enough (spec decision 11).
- Commit only the paths each task lists. The working tree has unrelated user changes (`web/app/(auth)/layout.tsx`, the spec file) — never `git add -A`.
- Copy source of truth for act 1 is the current `app/page.tsx` lines 110-243; move it verbatim.

## Review Focus

- `prefers-reduced-motion: reduce`: the page is complete and still. No clone, no preloader, no half-faded words.
- JavaScript disabled or hydration failed: headline, form, showcase, dial total (`1,059`), banner sentence and footer are all visible.
- `#links`, `#how`, `#faq` and a direct `/#faq` load: the target sits below the sticky header, not behind the sticky hero.
- Resizing across 1024px: the sticky stage appears/disappears and ScrollTriggers are rebuilt, never duplicated or left with a stale opacity.
- Session reload: the preloader plays once per session, never on the dashboard, never twice.

---

### Task 1: Motion foundation

**Files:**
- Modify: `web/package.json`, `web/bun.lock`
- Create: `web/lib/motion.ts`
- Create: `web/components/landing/landing-styles.ts`
- Modify: `web/app/page.tsx` (remove local class constants, import them)
- Modify: `web/components/landing/click-dial.tsx` (data hooks, exported total)

**Interfaces:**
- Produces: `REDUCED_MOTION_QUERY`, `DESKTOP_QUERY` (string literals), `REVEAL` (`{ duration: number; ease: string; stagger: number; distance: number }`), `SCRUB = 1` from `@/lib/motion`.
- Produces: `focus`, `primaryCta`, `quietCta` (strings) from `@/components/landing/landing-styles`.
- Produces: `DIAL_TOTAL: number` from `@/components/landing/click-dial`; DOM contract `[data-dial-line]` on every tick, `[data-dial-total]` on the number span.

- [ ] **Step 1: Install GSAP**

Run: `cd web && bun add gsap`
Expected: `gsap` appears in `dependencies`, `bun.lock` updates, no peer warnings.

- [ ] **Step 2: Create `web/lib/motion.ts`**

```ts
export const REDUCED_MOTION_QUERY = "(prefers-reduced-motion: reduce)"
export const DESKTOP_QUERY = "(min-width: 1024px)"

export const REVEAL = {
  duration: 0.6,
  ease: "power2.out",
  stagger: 0.06,
  distance: 24,
} as const

export const SCRUB = 1
```

- [ ] **Step 3: Create `web/components/landing/landing-styles.ts`**

Move the three constants from `app/page.tsx:24-31` verbatim:

```ts
export const focus = "focus-visible:outline-none ..." // exact string from page.tsx
export const primaryCta = "inline-flex h-[42px] ..." // exact string from page.tsx
export const quietCta = "inline-flex h-[50px] ..." // exact string from page.tsx
```

Then in `app/page.tsx` delete the local definitions and add `import { focus, primaryCta, quietCta } from "@/components/landing/landing-styles"`.

- [ ] **Step 4: Add the dial hooks**

In `click-dial.tsx`:
- add `data-dial-line` to each `<line>`,
- wrap the rendered total in `<span data-dial-total>{total.toLocaleString("en-US")}</span>` (the `<p>` keeps its classes),
- export `const DIAL_TOTAL = total`.

Nothing else changes; the component stays hook-free.

- [ ] **Step 5: Gate the task**

Run: `cd web && bun run typecheck && bun run lint && bun run build`
Expected: all exit 0. Open `/` in the browser: identical to before, dial still reads `1,059`, no console error.

- [ ] **Step 6: Commit**

```bash
git add web/package.json web/bun.lock web/lib/motion.ts \
  web/components/landing/landing-styles.ts web/app/page.tsx \
  web/components/landing/click-dial.tsx
git commit -m "chore(web): add gsap and motion primitives for the landing"
```

---

### Task 2: Act 1, the hero handoff

**Files:**
- Create: `web/components/landing/act-one.tsx`
- Modify: `web/app/page.tsx` (hero + showcase replaced by `<ActOne />`)

**Interfaces:**
- Consumes: `focus`, `primaryCta`, `quietCta`; `DIAL_TOTAL`; `REDUCED_MOTION_QUERY`, `DESKTOP_QUERY`, `REVEAL`, `SCRUB`; existing `ClickDial`, `LinkForm`.
- Produces: `ActOne(): JSX.Element`, no props.

Markup contract inside `ActOne` (selectors the effect uses):
`[data-hero-stage]` on the hero `<section>`, `[data-hero-copy]` on the hero content column, `[data-hero-form]` on the wrapper around `<LinkForm>`, `[data-showcase]` on the showcase `<section>` (keeps `id="links"`), `[data-slug-target]` on the `/spring-sale` `<p>`, `[data-slug-clone]` on the fixed clone, `[data-record-row]` on each `<li>`.

- [ ] **Step 1: Move the markup verbatim into `act-one.tsx`**

`"use client"` at the top. Copy `app/page.tsx:110-243` (hero section + showcase section) unchanged except: add the data attributes above, wrap both sections in `<div className="relative">`, give the hero `lg:sticky lg:top-0 lg:z-0` and the showcase `relative z-10`, and wrap `<LinkForm>` in `<div ref={formRef} data-hero-form>`.

Declare the nine refs next to each other: `rootRef` on the wrapper, `stageRef` on the hero section, `copyRef` on the hero content column, `formRef` on the form wrapper, `showcaseRef` on the showcase section, `slugRef` on the `/spring-sale` paragraph, `cloneRef` on the clone, `dialRef` on a wrapper around `<ClickDial />`, `rowsRef` on the `<ul>`.

Render the clone as the last child of the wrapper, outside both sections:

```tsx
<div
  ref={cloneRef}
  data-slug-clone
  aria-hidden="true"
  className="pointer-events-none fixed top-0 left-0 z-40 rounded-lg bg-[#fcfbf4] px-2.5 py-1 font-mono text-[13px] text-[#2b2927] opacity-0 shadow-[0_14px_40px_-22px_rgba(43,41,39,0.45)] ring-1 ring-[#2b2927]/10 select-none"
>
  /spring-sale
</div>
```

In `app/page.tsx`, import `ActOne` and delete both sections; `main` becomes `<ActOne />` followed by the unchanged how-it-works, banner and FAQ sections. Remove the now-unused `GaugeIcon` and `ClickDial` imports and the `recordRows` array. Keep `Image`, `Link`, `cn`, `LinkForm` (still used by the footer), `steps`, and `footerColumns`.

- [ ] **Step 2: Build the effect**

Inside `act-one.tsx`, one `useEffect`, one `gsap.matchMedia()`:

```ts
gsap.registerPlugin(ScrollTrigger)

const mm = gsap.matchMedia()

mm.add(
  { desktop: DESKTOP_QUERY, mobile: "(max-width: 1023.98px)", reduce: REDUCED_MOTION_QUERY },
  (ctx) => {
    const { desktop, reduce } = ctx.conditions as { desktop: boolean; reduce: boolean }
    if (reduce) return
    if (desktop) {
      // scrubbed timeline (below)
    } else {
      // one-time reveal (below)
    }
  }
)

document.fonts?.ready.then(() => ScrollTrigger.refresh())

return () => mm.revert()
```

Desktop branch (all inside the same timeline unless noted):

```ts
const lines = gsap.utils.toArray<SVGLineElement>("[data-dial-line]", dialRef.current)
lines.forEach((line) => {
  const length = line.getTotalLength()
  gsap.set(line, { strokeDasharray: length, strokeDashoffset: length })
})

const totalEl = dialRef.current!.querySelector<HTMLElement>("[data-dial-total]")
const counter = { value: 0 }
const placeClone = (p: number) => { /* step 3 */ }

const tl = gsap.timeline({
  scrollTrigger: {
    trigger: showcaseRef.current,
    start: "top bottom",
    end: "top 20%",
    scrub: SCRUB,
    invalidateOnRefresh: true,
    onUpdate: (self) => placeClone(self.progress),
  },
})

tl.to(copyRef.current, { y: -32, opacity: 0, ease: "none", duration: 0.55 }, 0)
tl.to(lines, { strokeDashoffset: 0, stagger: 0.02, ease: "none", duration: 0.4 }, 0.55)
tl.to(counter, {
  value: DIAL_TOTAL,
  snap: { value: 1 },
  ease: "none",
  duration: 0.45,
  onUpdate: () => {
    if (totalEl) totalEl.textContent = Math.round(counter.value).toLocaleString("en-US")
  },
}, 0.55)
tl.from(
  rowsRef.current!.children,
  { y: REVEAL.distance, opacity: 0, stagger: 0.05, ease: "none", duration: 0.35 },
  0.62
)
```

Mobile branch: no clone and no hero fade; one timeline with `scrollTrigger: { trigger: showcaseRef.current, start: "top 85%", once: true }` that runs `gsap.from(showcaseRef.current, { y: REVEAL.distance, opacity: 0, duration: REVEAL.duration, ease: REVEAL.ease })`, the same dial draw/count with `duration: 0.8` and no stagger cap, and the row stagger with `REVEAL.stagger`.

- [ ] **Step 3: Implement `placeClone(p)`**

```ts
const from = formRef.current!.getBoundingClientRect()
const to = slugRef.current!.getBoundingClientRect()
const sx = from.left + from.width / 2
const sy = from.top + from.height / 2
const tx = to.left + to.width / 2
const ty = to.top + to.height / 2
const arc = Math.sin(p * Math.PI) * 60
gsap.set(cloneRef.current, {
  x: sx + (tx - sx) * p,
  y: sy + (ty - sy) * p - arc,
  xPercent: -50,
  yPercent: -50,
  opacity: p > 0.03 && p < 0.94 ? 1 : 0,
})
```

`placeClone` must early-return when not desktop. It must not read rects while `cloneRef` is null.

- [ ] **Step 4: Gate the task**

Run: `cd web && bun run typecheck && bun run lint && bun run build`
Expected: exit 0.

Browser, 1280×900:
- scroll from the top: hero content fades, `/spring-sale` clone arcs from the form into the card header and disappears, dial draws and lands on `1,059`, rows stagger in;
- `getScrollY` at the end is not needed; assert `ScrollTrigger.getAll().length === 1` in the console;
- click `Links` in the header and `#links` in the page: the card is at the top, not the hero;
- load `/#faq` directly: the FAQ heading is visible below the header;
- toggle DevTools "Emulate prefers-reduced-motion: reduce" and reload: static page, no clone;
- disable JavaScript and reload: headline, form, card, `1,059` all visible.

Browser, 390×844: no sticky, the showcase reveals once, dial still counts, no horizontal scrollbar (`document.documentElement.scrollWidth === window.innerWidth`).

Resize 1023 → 1024 with the page open: no duplicate clone, no stuck `opacity: 0`, console shows one ScrollTrigger.

- [ ] **Step 5: Commit**

```bash
git add web/components/landing/act-one.tsx web/app/page.tsx
git commit -m "feat(web): add the landing hero handoff"
```

---

### Task 3: Act 2, the banner word reveal

**Files:**
- Create: `web/components/landing/scroll/word-reveal.tsx`
- Modify: `web/app/page.tsx` (banner `<p>` becomes `<WordReveal>`)

**Interfaces:**
- Produces: `WordReveal({ text, className }: { text: string; className?: string }): JSX.Element`. Renders `<p className={className}>` with one inline `<span data-word>` per word and real space text nodes between them.

- [ ] **Step 1: Write the component**

```tsx
"use client"

export function WordReveal({ text, className }: { text: string; className?: string }) {
  const ref = useRef<HTMLParagraphElement>(null)
  const words = text.split(" ")

  useEffect(() => {
    const mm = gsap.matchMedia()
    mm.add("(prefers-reduced-motion: no-preference)", () => {
      const nodes = gsap.utils.toArray<HTMLElement>("[data-word]", ref.current)
      gsap.fromTo(nodes, { opacity: 0.18 }, {
        opacity: 1,
        ease: "none",
        stagger: 0.05,
        scrollTrigger: {
          trigger: ref.current,
          start: "top 78%",
          end: "bottom 45%",
          scrub: SCRUB,
        },
      })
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
```

`Fragment` is imported from `react`. Spaces must be `" "` text nodes between spans, not inside them, so `text-balance` wraps exactly as today. No `display: inline-block`, no transform.

- [ ] **Step 2: Replace the banner paragraph**

In `app/page.tsx`, the banner `<p className="landing-display max-w-[920px] ...">` becomes:

```tsx
<WordReveal
  className="landing-display max-w-[920px] text-center text-[26px] leading-[1.22] tracking-[-0.02em] text-balance text-[#d8d4c6] sm:text-[36px] lg:text-[64px] lg:leading-[78px]"
  text="We read the click while the redirect is already moving, and tie every one to the link it came from. Nothing is added to the page you send people to."
/>
```

- [ ] **Step 3: Gate the task**

`typecheck`, `lint`, `build` exit 0. Browser 1280×900: scrolling into the banner fades words in left-to-right-to-bottom; scrolling back up reverses. 390×844: line breaks match the previous render (compare screenshots), no word clipped. Reduced motion: all words fully opaque. JS off: sentence visible.

- [ ] **Step 4: Commit**

```bash
git add web/components/landing/scroll/word-reveal.tsx web/app/page.tsx
git commit -m "feat(web): add the landing banner word reveal"
```

---

### Task 4: Act 3, the footer parallax

**Files:**
- Create: `web/public/footer.jpg`
- Delete: `web/public/footer.png`
- Create: `web/components/landing/scroll/footer-parallax.tsx`
- Modify: `web/app/page.tsx` (footer wrapper)
- Modify: `web/app/globals.css` (`.footer-image-mask`)

**Interfaces:**
- Produces: `FooterParallax({ children }: { children: React.ReactNode }): JSX.Element`. Renders the image stage and the children above it.

- [ ] **Step 1: Re-export the image**

```bash
cd web && magick public/footer.png -resize 1600x -strip -quality 82 public/footer.jpg && rm public/footer.png
```

Expected: `footer.jpg` under 400KB (`ls -lh public/footer.jpg`). If over, drop to `-resize 1440x -quality 78`.

- [ ] **Step 2: Write the component**

```tsx
"use client"

<Image src="/footer.jpg" alt="" fill sizes="100vw"
  className="footer-image-mask object-cover object-bottom" />

// wrapper: <div ref={stageRef} className="relative min-h-[1020px] overflow-hidden sm:min-h-[1200px] lg:min-h-[1420px]">
// image box: <div ref={imageRef} className="absolute inset-0 scale-[1.12]">
// children render after the image box, unchanged
```

Effect:

```ts
mm.add("(prefers-reduced-motion: no-preference)", () => {
  gsap.fromTo(imageRef.current, { yPercent: -4 }, {
    yPercent: 4,
    ease: "none",
    scrollTrigger: {
      trigger: stageRef.current,
      start: "top bottom",
      end: "bottom top",
      scrub: SCRUB,
    },
  })
})
```

The `scale-[1.12]` is what keeps a ±4% translate from exposing an edge; do not animate scale. Tailwind 4 emits it as the standalone `scale` CSS property, so GSAP's `transform: translate` does not overwrite it.

- [ ] **Step 3: Add the mask**

```css
.footer-image-mask {
  -webkit-mask-image: linear-gradient(to bottom, transparent 0%, #000 18%);
  mask-image: linear-gradient(to bottom, transparent 0%, #000 18%);
}
```

- [ ] **Step 4: Swap the footer wrapper in `page.tsx`**

Keep the `<footer>` classes. Inside, replace the current image + gradient with:

```tsx
<FooterParallax>
  {/* the gradient overlay and the full content div stay exactly as they are */}
</FooterParallax>
```

`FooterParallax` owns the old `relative min-h-[1020px] overflow-hidden ...` div; delete that div from `page.tsx` so it is not nested twice.

- [ ] **Step 5: Gate the task**

`typecheck`, `lint`, `build` exit 0; build still logs `/footer.jpg` and no `/footer.png`. Browser: the image drifts slowly against the copy while scrolling through the footer and reverses on scroll up; no cream gap appears at the top or bottom edge. Reduced motion: still image, mask still soft. 390×844: no gap, no layout shift.

- [ ] **Step 6: Commit**

```bash
git add web/public/footer.jpg web/components/landing/scroll/footer-parallax.tsx \
  web/app/page.tsx web/app/globals.css
git rm web/public/footer.png
git commit -m "feat(web): add the landing footer parallax"
```

---

### Task 5: The preloader

**Files:**
- Create: `web/components/landing/scroll/preloader.tsx`
- Modify: `web/app/globals.css`
- Modify: `web/app/page.tsx` (mount before `SiteHeader`)

**Interfaces:**
- Consumes: `BrandMark` from `@/components/brand/mark`.
- Produces: `Preloader(): JSX.Element`, server-rendered, no props.

- [ ] **Step 1: Write the component**

```tsx
export function Preloader() {
  return (
    <>
      <script
        dangerouslySetInnerHTML={{
          __html:
            'try{if(!sessionStorage.getItem("shortie:preload")&&!matchMedia("(prefers-reduced-motion: reduce)").matches){document.documentElement.dataset.preload="run";sessionStorage.setItem("shortie:preload","1")}}catch(e){}',
        }}
      />
      <div className="preloader" aria-hidden="true">
        <BrandMark className="size-12" />
      </div>
    </>
  )
}
```

No `"use client"`. The script runs during parse, before the overlay is painted; it is the only JS involved.

- [ ] **Step 2: Add the CSS**

```css
.preloader {
  display: none;
}

html[data-preload="run"] .preloader {
  position: fixed;
  inset: 0;
  z-index: 100;
  display: grid;
  place-items: center;
  background: var(--landing-cream);
  animation: preloader-out 320ms 80ms cubic-bezier(0.4, 0, 0.2, 1) forwards;
}

@keyframes preloader-out {
  to {
    clip-path: inset(0 0 100% 0);
    visibility: hidden;
  }
}
```

- [ ] **Step 3: Mount it**

In `app/page.tsx`, `<Preloader />` becomes the first child of the `.landing` div, before `<SiteHeader />`.

- [ ] **Step 4: Gate the task**

`typecheck`, `lint`, `build` exit 0.

Browser, fresh session (`sessionStorage.clear()` then reload): cream overlay with the mark covers the page for ~400ms, then wipes upward. Reload again in the same tab: no overlay at all. Open `/dashboard`: no overlay. Reduced motion: no overlay on a fresh session. JS off: no overlay, page visible.

- [ ] **Step 5: Commit**

```bash
git add web/components/landing/scroll/preloader.tsx web/app/globals.css web/app/page.tsx
git commit -m "feat(web): add the landing preloader"
```

---

### Task 6: The written exception and the final audit

**Files:**
- Modify: `web/DESIGN.md`
- Modify: `docs/superpowers/specs/2026-12-06-premium-scroll-design.md` (status line only)

- [ ] **Step 1: Add the landing-motion exception**

Immediately after the "Motion is limited to state feedback" sentence in the north-star paragraph, add:

> The marketing landing page is the one exception, and only there: it may scrub three short set-pieces to the scroll position (hero handoff, banner word reveal, footer parallax) plus a 400ms preloader. Every one of them ends in the final state, honours `prefers-reduced-motion`, and never gates the server-rendered copy. Product UI keeps the 150ms rule.

- [ ] **Step 2: Set the spec status**

Change `Status: awaiting approval` to `Status: implemented`.

- [ ] **Step 3: Full gate**

```bash
cd web && bun run typecheck && bun run lint && bun run build
```

Expected: exit 0. Record the JS delta from the build output.

- [ ] **Step 4: Run the Review Focus sweep one last time**

- reduced motion on, fresh session, reload: static complete page, no preloader, no clone;
- JS off: hero, form, showcase, `1,059`, banner, footer visible;
- `#links`, `#how`, `#faq`, and a direct `/#faq` load all land below the header;
- resize 1023 ↔ 1024 with the page open twice: one ScrollTrigger, nothing stuck invisible;
- keyboard: space, page-down and end scroll normally (no wheel hijack).

- [ ] **Step 5: Commit**

```bash
git add web/DESIGN.md docs/superpowers/specs/2026-12-06-premium-scroll-design.md
git commit -m "docs: record the landing motion exception"
```