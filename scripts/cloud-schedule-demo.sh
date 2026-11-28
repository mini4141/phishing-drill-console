#!/usr/bin/env bash
# Create a campaign scheduled 2 minutes ahead (EventBridge Scheduler -> SQS -> worker Lambda) and capture it firing.
set -euo pipefail
source "$(dirname "$0")/lib/aws.sh"
source "$ROOT/.local/cloud.env"
P2="$ROOT/proof/phase2-cloud"
LOG="$P2/logs/eventbridge-schedule-fired.log"
GROUP="$(tfout schedule_group)"; WORKER="$(tfout worker_function)"

TOKEN="$(curl -s -XPOST "$CLOUD_URL/api/auth/login" -d "{\"email\":\"admin@corp.test\",\"password\":\"$CLOUD_ADMIN_PASSWORD\"}" | node -pe 'JSON.parse(require("fs").readFileSync(0)).token')"
AT="$(node -e 'console.log(new Date(Date.now()+120000).toISOString().replace(/\.\d+Z$/,"Z"))')"
BODY="{\"name\":\"Scheduled drill (HR)\",\"template_id\":\"t-nimbusdocs-share\",\"departments\":[\"HR\"],\"base_url\":\"$CLOUD_URL\",\"scheduled_at\":\"$AT\"}"
CMP="$(curl -s -XPOST "$CLOUD_URL/api/campaigns" -H "Authorization: Bearer $TOKEN" -d "$BODY" | node -pe 'JSON.parse(require("fs").readFileSync(0)).id')"
START="$(date +%s)000"
{
  echo "# scheduled for $AT (UTC), campaign $CMP"
  echo "## launch call"
  curl -s -XPOST "$CLOUD_URL/api/campaigns/$CMP/launch" -H "Authorization: Bearer $TOKEN"; echo
  echo "## EventBridge schedule created"
  aws scheduler get-schedule --group-name "$GROUP" --name "launch-$CMP" --query '{Name:Name,GroupName:GroupName,Expression:ScheduleExpression,State:State,Target:Target.Arn,After:ActionAfterCompletion}' --output json
} | tee "$LOG"

echo "waiting for the schedule to fire..." >&2
STATUS=""
for i in $(seq 1 60); do
  STATUS="$(curl -s "$CLOUD_URL/api/campaigns/$CMP" -H "Authorization: Bearer $TOKEN" | node -pe 'JSON.parse(require("fs").readFileSync(0)).status')"
  [ "$STATUS" = "running" ] && break
  sleep 5
done
sleep 25   # CloudWatch Logs ingestion lag
{
  echo "## campaign status after the schedule time: $STATUS"
  echo "## worker Lambda log lines for this campaign"
  MSYS_NO_PATHCONV=1 aws logs filter-log-events --log-group-name "/aws/lambda/$WORKER" --start-time "$START" --filter-pattern "\"$CMP\"" --query 'events[].message' --output text | tr '\t' '\n' | head -40
} | tee -a "$LOG"
redact "$LOG"
[ "$STATUS" = "running" ] || { echo "scheduled campaign did not run" >&2; exit 1; }
MSYS_NO_PATHCONV=1 aws logs filter-log-events --log-group-name "/aws/lambda/$WORKER" --start-time "$START" --query 'events[].message' --output text | tr '\t' '\n' | head -80 > "$P2/logs/sqs-worker.log"
redact "$P2/logs/sqs-worker.log"
