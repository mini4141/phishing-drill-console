#!/usr/bin/env bash
# Stop the local stack.
source "$(dirname "$0")/lib/env.sh"
for n in web worker api; do stop_pid "$n"; done
docker compose -f "$ROOT/local/docker-compose.yml" down
