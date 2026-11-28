#!/usr/bin/env bash
# Cloud environment: always the dedicated deployer profile, never the local emulator settings.
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
unset AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_SESSION_TOKEN AWS_ENDPOINT_URL AWS_ENDPOINT_URL_DYNAMODB AWS_ENDPOINT_URL_SQS DDB_AUTOCREATE
export AWS_PROFILE="phishing-drill-console-deployer"
export AWS_REGION="ap-southeast-2"
export AWS_DEFAULT_REGION="ap-southeast-2"
export AWS_PAGER=""
export NAME="phishing-drill-console"
TF="terraform -chdir=$ROOT/infra"

tfout() { $TF output -raw "$1" 2>/dev/null; }

# Make aws CLI output safe to store: redact account ids etc.
source "$ROOT/scripts/lib/redact.sh"
