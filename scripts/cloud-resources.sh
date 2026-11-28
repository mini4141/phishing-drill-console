#!/usr/bin/env bash
# Record the deployed AWS resources (from IaC outputs and describe calls) into proof/phase2-cloud/resources.txt.
set -euo pipefail
source "$(dirname "$0")/lib/aws.sh"
OUT="$ROOT/proof/phase2-cloud/resources.txt"
{
  echo "# Deployed resources ($(date -u +%Y-%m-%dT%H:%MZ)), region $AWS_REGION"
  echo; echo "## terraform outputs"
  $TF output | grep -v admin_password
  echo; echo "## CloudFront"
  aws cloudfront get-distribution --id "$(tfout cloudfront_id)" --query 'Distribution.{Status:Status,Domain:DomainName,PriceClass:DistributionConfig.PriceClass,Origins:DistributionConfig.Origins.Items[].Id,Behaviors:DistributionConfig.CacheBehaviors.Items[].PathPattern}' --output json
  echo; echo "## Lambda"
  aws lambda list-functions --query "Functions[?starts_with(FunctionName,'$NAME')].{Name:FunctionName,Runtime:Runtime,Arch:Architectures[0],Memory:MemorySize}" --output table
  echo; echo "## API Gateway"
  aws apigatewayv2 get-apis --query "Items[?Name=='$NAME'].{Name:Name,Endpoint:ApiEndpoint,Protocol:ProtocolType}" --output table
  echo; echo "## DynamoDB"
  aws dynamodb describe-table --table-name "$(tfout table)" --query 'Table.{Name:TableName,Billing:BillingModeSummary.BillingMode,Items:ItemCount,GSI:GlobalSecondaryIndexes[].IndexName}' --output json
  echo; echo "## SQS"
  aws sqs get-queue-attributes --queue-url "$(tfout queue_url)" --attribute-names QueueArn VisibilityTimeout --output json
  echo; echo "## EventBridge Scheduler"
  aws scheduler list-schedule-groups --name-prefix "$NAME" --query 'ScheduleGroups[].Name' --output json
  echo; echo "## S3"
  aws s3api list-buckets --query "Buckets[?starts_with(Name,'pdc-')].Name" --output json
  echo; echo "## CloudWatch log groups"
  MSYS_NO_PATHCONV=1 aws logs describe-log-groups --log-group-name-prefix "/aws/lambda/$NAME" --query 'logGroups[].{Name:logGroupName,Retention:retentionInDays}' --output table
  echo; echo "## CloudWatch metric (worker invocations)"
} > "$OUT"
# Render the metric graph as an image (no console login needed).
aws cloudwatch get-metric-widget-image --output json --metric-widget "{\"metrics\":[[\"AWS/Lambda\",\"Invocations\",\"FunctionName\",\"$(tfout worker_function)\"],[\"AWS/Lambda\",\"Invocations\",\"FunctionName\",\"$(tfout api_function)\"]],\"view\":\"timeSeries\",\"stat\":\"Sum\",\"period\":60,\"start\":\"-PT1H\",\"width\":900,\"height\":300,\"title\":\"Lambda invocations\",\"region\":\"$AWS_REGION\"}" | node -e 'const j=JSON.parse(require("fs").readFileSync(0));require("fs").writeFileSync(process.argv[1],Buffer.from(j.MetricWidgetImage,"base64"))' "$ROOT/proof/phase2-cloud/screenshots/05-cloudwatch-lambda-invocations.png" || echo "metric image unavailable" >> "$OUT"
redact "$OUT"
