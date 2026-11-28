#!/usr/bin/env bash
# Run every local test layer against a fresh local stack. Exits non-zero on any failure.
# Reports go to $OUT (default proof/phase1-local/tests).
set -uo pipefail
source "$(dirname "$0")/lib/env.sh"
cd "$ROOT"
OUT="${OUT:-$ROOT/proof/phase1-local/tests}"
mkdir -p "$OUT"
export STORYBOOK_DISABLE_TELEMETRY=1
FAILED=()
run() { # name cmd...
  local name="$1"; shift
  echo "==> $name"
  if "$@"; then echo "PASS $name"; else echo "FAIL $name"; FAILED+=("$name"); fi
}

# Fresh containers so dashboards start from the seed (the e2e flow adds data).
bash scripts/dev-down.sh >/dev/null 2>&1
bash scripts/dev-up.sh || { echo "dev-up failed"; exit 1; }

run go-vet bash -c "cd api && go vet ./..."
run go-unit bash -c "cd api && go test ./... -v 2>&1 | tee '$OUT/go-test.log'"
run svelte-check bash -c "cd web && pnpm check 2>&1 | tee '$OUT/svelte-check.log'"
run lint bash -c "cd web && pnpm lint 2>&1 | tee '$OUT/lint.log'"
run vitest bash -c "cd web && pnpm exec vitest run --reporter=default --reporter=junit --outputFile.junit='$OUT/vitest-junit.xml' 2>&1 | tee '$OUT/vitest.log'"
run web-build bash -c "cd web && pnpm build > '$OUT/web-build.log' 2>&1 && node tests/bundle-report.mjs '$OUT/bundle-report.txt'"
run storybook-build bash -c "cd web && pnpm build-storybook > '$OUT/storybook-build.log' 2>&1"
run playwright-e2e bash -c "cd web && PW_JUNIT='$OUT/playwright-e2e-junit.xml' PW_REPORT_DIR='$OUT/playwright-report' pnpm exec playwright test --project=e2e 2>&1 | tee '$OUT/playwright-e2e.log'; exit \${PIPESTATUS[0]}"
run playwright-visual bash -c "cd web && PW_JUNIT='$OUT/playwright-visual-junit.xml' PW_REPORT_DIR='$OUT/playwright-visual-report' pnpm exec playwright test --project=visual --project=storybook 2>&1 | tee '$OUT/playwright-visual.log'; exit \${PIPESTATUS[0]}"
run lighthouse bash -c "cd web && node tests/lighthouse.mjs '$OUT/lighthouse' 2>&1 | tee '$OUT/lighthouse.log'; exit \${PIPESTATUS[0]}"

echo
if [ ${#FAILED[@]} -gt 0 ]; then echo "FAILED: ${FAILED[*]}"; exit 1; fi
echo "ALL TESTS PASSED"
