#!/usr/bin/env bash
# Deploy the showcase to AWS (from this PC), run the cloud e2e, capture a scheduled launch.
# Phase 3 (scripts/destroy.sh) must follow. Usage: scripts/deploy.sh
set -euo pipefail
source "$(dirname "$0")/lib/aws.sh"
cd "$ROOT"
P2="$ROOT/proof/phase2-cloud"
mkdir -p "$P2/logs" "$P2/tests" "$P2/screenshots" "$ROOT/.local"

echo "==> identity"
aws sts get-caller-identity --output json | tee "$P2/logs/sts-identity.json" >/dev/null
redact "$P2/logs/sts-identity.json"

echo "==> build Lambdas (linux/arm64)"
for svc in api worker; do
  (cd api && GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -tags lambda.norpc -ldflags "-s -w" -o "build/$svc/bootstrap" "./cmd/$svc")
done

echo "==> terraform apply"
$TF init -input=false >/dev/null
$TF apply -input=false -auto-approve | tee "$P2/logs/terraform-apply.log" | tail -5
redact "$P2/logs/terraform-apply.log"

URL="$(tfout cloudfront_url)"; SITE="$(tfout site_bucket)"; CFID="$(tfout cloudfront_id)"
TABLE="$(tfout table)"; ADMINPW="$($TF output -raw admin_password)"
printf 'CLOUD_URL=%s\nCLOUD_ADMIN_PASSWORD=%s\n' "$URL" "$ADMINPW" > "$ROOT/.local/cloud.env"

echo "==> build + upload web and add-in"
(cd addin && pnpm install --frozen-lockfile >/dev/null && pnpm build >/dev/null)
(cd web && pnpm install --frozen-lockfile >/dev/null && pnpm build >/dev/null)
aws s3 sync web/build "s3://$SITE" --delete --only-show-errors
aws cloudfront create-invalidation --distribution-id "$CFID" --paths '/*' >/dev/null
aws cloudfront wait distribution-deployed --id "$CFID"

echo "==> seed (employees, templates, history)"
(cd api && DDB_TABLE="$TABLE" go run ./cmd/seed -csv "$ROOT/local/seed/employees.csv") 2>&1 | tee "$P2/logs/seed.log" | tail -2

echo "==> smoke"
for i in $(seq 1 20); do curl -sf "$URL/api/healthz" >/dev/null && break; sleep 3; done
curl -s "$URL/api/healthz"; echo

echo "==> cloud e2e (Playwright against CloudFront, mailbox viewer instead of Mailpit)"
(cd web && E2E_CLOUD=1 E2E_BASE_URL="$URL" ADMIN_PASSWORD="$ADMINPW" \
  PW_JUNIT="$P2/tests/playwright-cloud/junit.xml" PW_REPORT_DIR="$P2/tests/playwright-cloud/report" \
  pnpm exec playwright test --project=e2e 2>&1 | tee "$P2/tests/playwright-cloud/run.log") || true
mkdir -p "$P2/tests/playwright-cloud"
grep -q "1 passed" "$P2/tests/playwright-cloud/run.log" || { echo "cloud e2e failed"; exit 1; }

echo "==> EventBridge Scheduler: launch a campaign 2 minutes ahead and capture it firing"
bash "$ROOT/scripts/cloud-schedule-demo.sh"

echo "==> proof screenshots + resources"
bash "$ROOT/scripts/capture-proof.sh" phase2
bash "$ROOT/scripts/cloud-resources.sh"
echo "deployed: $URL"
