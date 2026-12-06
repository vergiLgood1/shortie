export const REDUCED_MOTION_QUERY = "(prefers-reduced-motion: reduce)"
export const DESKTOP_QUERY = "(min-width: 1024px)"
export const MOBILE_QUERY = "(max-width: 1023.98px)"

export const REVEAL = {
  duration: 0.6,
  ease: "power2.out",
  stagger: 0.06,
  distance: 24,
} as const

export const SCRUB = 1