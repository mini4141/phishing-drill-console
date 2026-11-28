#!/usr/bin/env bash
# Capture proof for a phase: scripts/capture-proof.sh phase1 | phase2
# phase1: needs the local stack (scripts/dev-up.sh) and a built Storybook (web/storybook-static).
# phase2: needs a deployed stack (scripts/deploy.sh writes .local/cloud.env).
set -euo pipefail
PHASE="${1:?usage: capture-proof.sh phase1|phase2}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
source "$ROOT/scripts/lib/redact.sh"
cd "$ROOT"

case "$PHASE" in
phase1)
  source "$ROOT/scripts/lib/env.sh"
  OUT="$ROOT/proof/phase1-local"
  curl -sf localhost:8080/healthz >/dev/null || bash scripts/dev-up.sh
  start_bg storybook "$ROOT/.local/logs/storybook.log" node web/tests/serve-static.mjs web/storybook-static 6006
  sleep 2
  (cd web && ADMIN_PASSWORD="$ADMIN_PASSWORD" node tests/capture-proof.mjs phase1 "$OUT")
  stop_pid storybook
  mkdir -p "$OUT/logs"
  cp .local/logs/worker.log "$OUT/logs/delivery-worker.log"
  cp .local/logs/api.log "$OUT/logs/api.log"
  redact "$OUT"/logs/*.log
  ;;
phase2)
  [ -f "$ROOT/.local/cloud.env" ] || { echo "no .local/cloud.env: run scripts/deploy.sh first" >&2; exit 1; }
  # shellcheck disable=SC1091
  source "$ROOT/.local/cloud.env"   # CLOUD_URL, CLOUD_ADMIN_PASSWORD
  OUT="$ROOT/proof/phase2-cloud"
  (cd web && E2E_BASE_URL="$CLOUD_URL" ADMIN_PASSWORD="$CLOUD_ADMIN_PASSWORD" node tests/capture-proof.mjs phase2 "$OUT")
  redact "$OUT"/logs/*.json 2>/dev/null || true
  ;;
*) echo "unknown phase $PHASE" >&2; exit 2 ;;
esac
echo "proof captured in $OUT"
