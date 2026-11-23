#!/usr/bin/env bash
# Measure redirect latency against a deployed Shortie instance.
#
#   ./infra/scripts/measure.sh https://shorte.id/demo        # 20 warm requests
#   ./infra/scripts/measure.sh --cold https://shorte.id/demo # reap after 16 min idle
#
# Prints p50 and p95 in milliseconds. Warm numbers only mean something if the
# instance has already served traffic in the last few minutes; the free tier
# sleeps after 15 minutes of inactivity.
set -euo pipefail

cold=0
if [ "${1:-}" = "--cold" ]; then
  cold=1
  shift
fi

url="${1:-}"
if [ -z "$url" ]; then
  echo "usage: $0 [--cold] <short-link-url>" >&2
  exit 2
fi

measure_once() {
  curl -sS -o /dev/null -w '%{time_total}\n' "$url"
}

if [ "$cold" = "1" ]; then
  echo "waiting 16 minutes for the free instance to sleep..." >&2
  sleep 960
  total=$(measure_once)
  awk -v t="$total" 'BEGIN { printf "cold start: %.0f ms\n", t * 1000 }'
  exit 0
fi

samples="$(mktemp)"
trap 'rm -f "$samples"' EXIT

# One untimed request so a sleeping instance is awake before the sample starts.
measure_once > /dev/null
for _ in $(seq 1 20); do
  measure_once >> "$samples"
done

sort -n "$samples" | awk '
  { v[NR] = $1 * 1000 }
  END {
    n = NR
    printf "requests: %d\n", n
    printf "p50: %.0f ms\n", v[int((n + 1) * 0.50)]
    printf "p95: %.0f ms\n", v[int((n + 1) * 0.95)]
    printf "min: %.0f ms\n", v[1]
    printf "max: %.0f ms\n", v[n]
  }
'
