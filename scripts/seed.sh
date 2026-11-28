#!/usr/bin/env bash
# Load demo data (50 employees, 4 templates, 3 past campaigns). Safe to re-run.
set -euo pipefail
source "$(dirname "$0")/lib/env.sh"
cd "$ROOT/api"
go run ./cmd/seed -csv "$ROOT/local/seed/employees.csv"
