#!/usr/bin/env bash
# Local Postgres for Shortie. One persistent cluster, no daemon manager.
#
#   infra/scripts/dev.sh up            # init once, start, create the databases
#   infra/scripts/dev.sh stop
#   infra/scripts/dev.sh status
#   infra/scripts/dev.sh reset --yes   # destroy the cluster and rebuild empty
#   infra/scripts/dev.sh seed [flags]  # go run ./cmd/shortie seed
#   infra/scripts/dev.sh psql [shortie|shortie_test]
#
# The cluster lives under $HOME, not /tmp, so the demo account survives a
# reboot. Override SHORTIE_PGDATA or SHORTIE_PGPORT when 55432 is taken.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
PGDATA="${SHORTIE_PGDATA:-$HOME/.local/share/shortie-pg}"
PGPORT="${SHORTIE_PGPORT:-55432}"
DATABASE_URL="postgres://postgres@127.0.0.1:$PGPORT/shortie?sslmode=disable"
TEST_DATABASE_URL="postgres://postgres@127.0.0.1:$PGPORT/shortie_test?sslmode=disable"

usage() {
  cat <<'EOF'
usage: infra/scripts/dev.sh <command>

  up            create the cluster if needed, start it, print the URLs
  stop          stop the cluster
  status        show whether the cluster is running
  reset --yes   destroy the cluster and rebuild it empty
  seed [flags]  run `shortie seed` against the local database
  psql [db]     open psql on shortie (default) or shortie_test
EOF
}

require_binaries() {
  local missing=()
  for bin in initdb pg_ctl pg_isready psql createdb; do
    command -v "$bin" >/dev/null 2>&1 || missing+=("$bin")
  done
  if [ "${#missing[@]}" -gt 0 ]; then
    echo "missing Postgres binaries: ${missing[*]}" >&2
    echo "install the Postgres server and client packages, then retry" >&2
    exit 1
  fi
}

cluster_running() {
  [ -d "$PGDATA" ] || return 1
  pg_ctl -D "$PGDATA" status >/dev/null 2>&1
}

# postmaster.pid line 4 is the port the running cluster actually listens on.
cluster_port() {
  sed -n '4p' "$PGDATA/postmaster.pid"
}

port_in_use() {
  pg_isready -h 127.0.0.1 -p "$PGPORT" >/dev/null 2>&1
}

# assert_ours refuses to work when the port belongs to some other cluster.
# Without it, `seed` would happily write the fixture into a foreign database.
assert_ours() {
  if ! cluster_running; then
    echo "cluster at $PGDATA is not running; run: infra/scripts/dev.sh up" >&2
    exit 1
  fi
  local served
  served="$(psql -h 127.0.0.1 -p "$PGPORT" -U postgres -d postgres -tAc 'SHOW data_directory' 2>/dev/null || true)"
  if [ "$(cd "$served" 2>/dev/null && pwd -P)" != "$(cd "$PGDATA" && pwd -P)" ]; then
    echo "port $PGPORT is served by '${served:-nobody}', not $PGDATA; run dev.sh up or set SHORTIE_PGPORT" >&2
    exit 1
  fi
}

print_urls() {
  echo "DATABASE_URL=$DATABASE_URL"
  echo "TEST_DATABASE_URL=$TEST_DATABASE_URL"
}

ensure_database() {
  local name="$1"
  if [ "$(psql -h 127.0.0.1 -p "$PGPORT" -U postgres -d postgres -tAc \
    "SELECT 1 FROM pg_database WHERE datname='$name'")" != "1" ]; then
    createdb -h 127.0.0.1 -p "$PGPORT" -U postgres "$name"
  fi
}

up() {
  require_binaries

  if cluster_running; then
    actual="$(cluster_port)"
    if [ "$actual" != "$PGPORT" ]; then
      echo "cluster at $PGDATA runs on port $actual; set SHORTIE_PGPORT=$actual" >&2
      exit 1
    fi
    print_urls
    return 0
  fi
  if port_in_use; then
    echo "port $PGPORT is held by another cluster; set SHORTIE_PGPORT" >&2
    exit 1
  fi

  if [ ! -d "$PGDATA" ]; then
    mkdir -p "$(dirname "$PGDATA")"
    initdb -D "$PGDATA" -U postgres --auth=trust --encoding=UTF8 --no-locale >/dev/null
  fi

  pg_ctl -D "$PGDATA" -l "$PGDATA/server.log" \
    -o "-p $PGPORT -k $PGDATA -c listen_addresses=127.0.0.1" -w start >/dev/null

  ensure_database shortie
  ensure_database shortie_test
  print_urls
}

stop() {
  if cluster_running; then
    pg_ctl -D "$PGDATA" -m fast stop
  else
    echo "no cluster running at $PGDATA"
  fi
}

status() {
  if ! cluster_running; then
    echo "cluster at $PGDATA is not running"
    exit 1
  fi
  pg_ctl -D "$PGDATA" status
  pg_isready -h 127.0.0.1 -p "$PGPORT"
}

reset() {
  if [ "${1:-}" != "--yes" ]; then
    echo "reset destroys $PGDATA; re-run with --yes" >&2
    usage >&2
    exit 2
  fi
  if [ -d "$PGDATA" ]; then
    local resolved home
    resolved="$(cd "$PGDATA" && pwd -P)"
    home="$(cd "$HOME" && pwd -P)"
    if [ "$resolved" = "/" ] || [ "$resolved" = "$home" ]; then
      echo "refusing to delete $resolved" >&2
      exit 1
    fi
    if [ ! -f "$PGDATA/PG_VERSION" ]; then
      echo "refusing: $PGDATA is not a Postgres data directory" >&2
      exit 1
    fi
  fi
  stop
  rm -rf "$PGDATA"
  up
}

seed() {
  require_binaries
  assert_ours
  ( cd "$ROOT/api" && DATABASE_URL="$DATABASE_URL" go run ./cmd/shortie seed "$@" )
}

psql_shell() {
  psql -h 127.0.0.1 -p "$PGPORT" -U postgres -d "${1:-shortie}"
}

command="${1:-}"
[ $# -gt 0 ] && shift

case "$command" in
  up) up ;;
  stop) stop ;;
  status) status ;;
  reset) reset "$@" ;;
  seed) seed "$@" ;;
  psql) psql_shell "$@" ;;
  help | -h | --help) usage ;;
  *)
    usage >&2
    exit 2
    ;;
esac
