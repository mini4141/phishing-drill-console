#!/usr/bin/env bash
# Tear everything down. Idempotent: safe to re-run, also after a partial deploy.
set -uo pipefail
source "$(dirname "$0")/lib/aws.sh"
cd "$ROOT"
ACCOUNT="$(aws sts get-caller-identity --query Account --output text)" || { echo "cannot reach AWS with profile $AWS_PROFILE" >&2; exit 1; }

echo "==> delete EventBridge schedules"
for g in $(aws scheduler list-schedule-groups --name-prefix "$NAME" --query 'ScheduleGroups[].Name' --output text); do
  for s in $(aws scheduler list-schedules --group-name "$g" --query 'Schedules[].Name' --output text); do
    aws scheduler delete-schedule --group-name "$g" --name "$s" && echo "deleted schedule $g/$s"
  done
done

echo "==> empty S3 buckets"
for b in "pdc-site-$ACCOUNT" "pdc-mailbox-$ACCOUNT"; do
  if aws s3api head-bucket --bucket "$b" 2>/dev/null; then aws s3 rm "s3://$b" --recursive --only-show-errors && echo "emptied $b"; fi
done

echo "==> terraform destroy"
mkdir -p "$ROOT/api/build/api" "$ROOT/api/build/worker"
[ -f "$ROOT/api/build/api/bootstrap" ] || touch "$ROOT/api/build/api/bootstrap"      # placeholders so the plan can be evaluated
[ -f "$ROOT/api/build/worker/bootstrap" ] || touch "$ROOT/api/build/worker/bootstrap"
$TF init -input=false >/dev/null
$TF destroy -input=false -auto-approve
rc=$?
rm -f "$ROOT/.local/cloud.env"
echo "destroy exit code: $rc"
exit $rc
