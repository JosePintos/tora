output "api_gateway_url" {
  description = "Direct address of the API. A /query request sent here must get HTTP 403"
  value       = aws_apigatewayv2_api.main.api_endpoint
}

output "distribution_id" {
  description = "CloudFront distribution, to clear index.html from its cache"
  value       = aws_cloudfront_distribution.main.id
}

output "function_names" {
  description = "Lambda functions by role"
  value       = local.functions
}

output "site_url" {
  description = "Address of the app"
  value       = "https://${aws_cloudfront_distribution.main.domain_name}"
}

output "web_bucket" {
  description = "Bucket for the web files"
  value       = aws_s3_bucket.web.bucket
}
