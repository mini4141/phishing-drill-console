output "cloudfront_url" {
  value = "https://${aws_cloudfront_distribution.site.domain_name}"
}

output "cloudfront_id" {
  value = aws_cloudfront_distribution.site.id
}

output "site_bucket" {
  value = aws_s3_bucket.site.bucket
}

output "mailbox_bucket" {
  value = aws_s3_bucket.mailbox.bucket
}

output "api_endpoint" {
  value = aws_apigatewayv2_api.http.api_endpoint
}

output "table" {
  value = aws_dynamodb_table.main.name
}

output "queue_url" {
  value = aws_sqs_queue.jobs.url
}

output "api_function" {
  value = aws_lambda_function.api.function_name
}

output "worker_function" {
  value = aws_lambda_function.worker.function_name
}

output "schedule_group" {
  value = aws_scheduler_schedule_group.launches.name
}

output "admin_password" {
  value     = random_password.admin.result
  sensitive = true
}
