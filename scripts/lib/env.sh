#!/usr/bin/env bash
# Local environment (emulators only; dummy AWS keys). Never source this for cloud scripts.
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
set -a
# shellcheck disable=SC1091
source "$ROOT/.env.example"
[ -f "$ROOT/.env" ] && source "$ROOT/.env"
set +a
export DDB_AUTOCREATE=1
mkdir -p "$ROOT/.local/logs" "$ROOT/.local/bin" "$ROOT/.local/pids"

wait_http() { # url name [seconds]
  local i; for i in $(seq 1 "${3:-60}"); do
    curl -s -o /dev/null "$1" && return 0; sleep 1
  done
  echo "timeout waiting for $2 ($1)" >&2; return 1
}

stop_pid() { # name
  local f="$ROOT/.local/pids/$1.pid"
  [ -f "$f" ] || return 0
  kill "$(cat "$f")" 2>/dev/null || kill -f "$(cat "$f")" 2>/dev/null || true
  rm -f "$f"
}

start_bg() { # name logfile cmd...
  local name="$1" log="$2"; shift 2
  stop_pid "$name"
  nohup "$@" >"$log" 2>&1 &
  echo $! >"$ROOT/.local/pids/$name.pid"
}
