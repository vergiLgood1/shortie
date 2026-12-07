import * as React from "react"

import { REDUCED_MOTION_QUERY } from "@/lib/motion"

function subscribe(onChange: () => void) {
  const mql = window.matchMedia(REDUCED_MOTION_QUERY)
  mql.addEventListener("change", onChange)
  return () => mql.removeEventListener("change", onChange)
}

const getSnapshot = () => window.matchMedia(REDUCED_MOTION_QUERY).matches

export function usePrefersReducedMotion() {
  return React.useSyncExternalStore(subscribe, getSnapshot, () => false)
}
