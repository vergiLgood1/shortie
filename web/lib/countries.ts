// Intl.DisplayNames throws RangeError on a structurally invalid region such as
// "unknown" or Tor's "T1", so every lookup falls back to the same word.
const regions = new Intl.DisplayNames(["en"], { type: "region" })

export function countryName(code: string): string {
  if (!/^[A-Za-z]{2}$/.test(code)) return "Unknown"
  try {
    return regions.of(code.toUpperCase()) ?? "Unknown"
  } catch {
    return "Unknown"
  }
}
