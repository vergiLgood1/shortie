import * as React from "react"

function subscribe() {
  return () => {}
}

const getSnapshot = () => true
const getServerSnapshot = () => false

// False during SSR and the hydration pass, true afterwards. Lets a component
// keep server-rendered markup until the browser can take over.
export function useHydrated() {
  return React.useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot)
}
