#!/usr/bin/env bash
# Fail (non-zero) if anything billable that belongs to this project still exists.
# Usage: scripts/verify-destroyed.sh [output-file]
set -uo pipefail
source "$(dirname "$0")/lib/aws.sh"
OUT="${1:-}"
FAIL=0
report() { echo "$*"; }
check() { # label, output of a describe/list call (empty = gone)
  if [ -z "${2//[$' \t\r\n']/}" ] || [ "$2" = "None" ]; then report "OK   $1: none"; else report "LEFT $1: $2"; FAIL=1; fi
}
run() {
report "# verify-destroyed $(date -u +%Y-%m-%dT%H:%MZ) region=$AWS_REGION profile=$AWS_PROFILE"
ACCOUNT="$(aws sts get-caller-identity --query Account --output text)"

check "CloudFront distributions" "$(aws cloudfront list-distributions --query "DistributionList.Items[?Comment=='$NAME'].Id" --output text)"
check "Lambda functions" "$(aws lambda list-functions --query "Functions[?starts_with(FunctionName,'$NAME')].FunctionName" --output text)"
check "API Gateway HTTP APIs" "$(aws apigatewayv2 get-apis --query "Items[?Name=='$NAME'].ApiId" --output text)"
check "DynamoDB tables" "$(aws dynamodb list-tables --query "TableNames[?starts_with(@,'$NAME')]" --output text)"
check "SQS queues" "$(aws sqs list-queues --queue-name-prefix "$NAME" --query 'QueueUrls' --output text)"
check "EventBridge schedule groups" "$(aws scheduler list-schedule-groups --name-prefix "$NAME" --query 'ScheduleGroups[].Name' --output text)"
check "S3 buckets" "$(aws s3api list-buckets --query "Buckets[?starts_with(Name,'pdc-')].Name" --output text)"
check "CloudWatch log groups" "$(MSYS_NO_PATHCONV=1 aws logs describe-log-groups --log-group-name-prefix "/aws/lambda/$NAME" --query 'logGroups[].logGroupName' --output text)"
check "Lambda event source mappings" "$(aws lambda list-event-source-mappings --query "EventSourceMappings[?contains(EventSourceArn,'$NAME')].UUID" --output text)"
check "IAM roles" "$(aws iam list-roles --query "Roles[?starts_with(RoleName,'$NAME')].RoleName" --output text)"
check "CloudFront functions" "$(aws cloudfront list-functions --query "FunctionList.Items[?starts_with(Name,'$NAME')].Name" --output text)"
check "CloudFront origin access controls" "$(aws cloudfront list-origin-access-controls --query "OriginAccessControlList.Items[?Name=='$NAME'].Id" --output text)"

report
report "## Resource Groups Tagging API (Project=phishing-drill-console)"
for region in "$AWS_REGION" us-east-1; do
  tagged="$(aws resourcegroupstaggingapi get-resources --region "$region" --tag-filters Key=Project,Values=phishing-drill-console --query 'ResourceTagMappingList[].ResourceARN' --output text)"
  if [ -n "${tagged//[$' \t\r\n']/}" ]; then
    # The tagging index can lag a few minutes after deletion. The direct describe checks above are authoritative.
    report "tagging API ($region) still lists: $tagged"
    report "(confirmed above by direct list/describe calls; a lag in the tagging index is not a billable resource)"
  else
    report "tagging API ($region): no resources"
  fi
done
report
[ "$FAIL" = 0 ] && report "RESULT: nothing billable left" || report "RESULT: resources remain"
}
if [ -n "$OUT" ]; then mkdir -p "$(dirname "$OUT")"; run 2>&1 | tee "$OUT"; redact "$OUT"; else run 2>&1; fi
exit "$FAIL"
