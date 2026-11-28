#!/usr/bin/env bash
# Start everything locally: Docker stand-ins, Go API + worker, add-in build, SvelteKit dev server, seed.
set -euo pipefail
source "$(dirname "$0")/lib/env.sh"
cd "$ROOT"

docker compose -f local/docker-compose.yml up -d
wait_http http://localhost:8025/api/v1/info mailpit
wait_http http://localhost:8000 dynamodb
wait_http http://localhost:9324/?Action=ListQueues elasticmq

(cd api && go build -o ../.local/bin/api.exe ./cmd/api && go build -o ../.local/bin/worker.exe ./cmd/worker)
start_bg api "$ROOT/.local/logs/api.log" "$ROOT/.local/bin/api.exe"
wait_http http://localhost:8080/healthz api 30
start_bg worker "$ROOT/.local/logs/worker.log" "$ROOT/.local/bin/worker.exe"
bash scripts/seed.sh

if [ -f web/package.json ]; then
  (cd addin && pnpm install --frozen-lockfile >/dev/null && pnpm build >/dev/null)
  (cd web && pnpm install --frozen-lockfile >/dev/null)
  start_bg web "$ROOT/.local/logs/web.log" bash -c "cd web && exec node node_modules/vite/bin/vite.js dev --port 5173 --strictPort"
  wait_http http://localhost:5173/ web 60
fi
echo "up: console http://localhost:5173  mailpit http://localhost:8025  api http://localhost:8080"
