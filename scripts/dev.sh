#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."

export JWT_SECRET="${JWT_SECRET:-$(openssl rand -hex 32)}"
export AUTH_PORT="${AUTH_PORT:-8081}" BASKET_PORT="${BASKET_PORT:-8084}"
export CATALOG_PORT="${CATALOG_PORT:-8083}" OPTIMIZATION_PORT="${OPTIMIZATION_PORT:-8085}"
export GATEWAY_PORT="${GATEWAY_PORT:-8080}"
export AUTH_URL="${AUTH_URL:-http://127.0.0.1:$AUTH_PORT}"
export CATALOG_URL="${CATALOG_URL:-http://127.0.0.1:$CATALOG_PORT}"
export BASKET_URL="${BASKET_URL:-http://127.0.0.1:$BASKET_PORT}"
export OPTIMIZATION_URL="${OPTIMIZATION_URL:-http://127.0.0.1:$OPTIMIZATION_PORT}"

db_url() {
  printf 'postgres://%s:%s/%s?sslmode=disable\n' "${PGHOST:-localhost}" "${PGPORT:-5432}" "${PARALLEL_DB_PREFIX:-parallel_}$1"
}
export AUTH_DATABASE_URL="${AUTH_DATABASE_URL:-$(db_url auth)}"
export CATALOG_DATABASE_URL="${CATALOG_DATABASE_URL:-$(db_url catalog)}"
export BASKET_DATABASE_URL="${BASKET_DATABASE_URL:-$(db_url basket)}"
export OPTIMIZATION_DATABASE_URL="${OPTIMIZATION_DATABASE_URL:-$(db_url optimization)}"

runtime=$(mktemp -d "${TMPDIR:-/tmp}/parallel-run.XXXXXX")
pids=()
cleanup() {
  for pid in "${pids[@]}"; do kill "$pid" 2>/dev/null || true; done
  for pid in "${pids[@]}"; do wait "$pid" 2>/dev/null || true; done
  rm -rf "$runtime"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

for name in auth catalog basket optimization gateway; do
  go build -o "$runtime/$name" "./services/$name/cmd/server"
  "$runtime/$name" >"$runtime/$name.log" 2>&1 &
  pid=$!
  pids+=("$pid")
  port_var="$(printf '%s' "$name" | tr '[:lower:]' '[:upper:]')_PORT"
  ready=false
  for _ in {1..120}; do
    if ! kill -0 "$pid" 2>/dev/null; then break; fi
    if curl -fsS --max-time 1 "http://127.0.0.1:${!port_var}/healthz" >/dev/null 2>&1; then
      ready=true
      break
    fi
    sleep 0.25
  done
  if [[ "$ready" != true ]]; then
    cat "$runtime/$name.log" >&2
    exit 1
  fi
  printf '%s: http://127.0.0.1:%s (лог %s/%s.log)\n' "$name" "${!port_var}" "$runtime" "$name"
done

while :; do
  for pid in "${pids[@]}"; do
    if ! kill -0 "$pid" 2>/dev/null; then
      tail -n 12 "$runtime"/*.log >&2
      exit 1
    fi
  done
  sleep 2
done
