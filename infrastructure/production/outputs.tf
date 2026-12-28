output "api_gateway_url" {
  description = "Direct address of the API. A /query request sent here must get HTTP 403"
  value       = aws_apigatewayv2_api.main.api_endpoint
}

# In NAME=value lines, ready for gh secret set (infrastructure/README.md). GitHub
# hides secrets in the logs, which are public. None of these gives access alone.
output "deploy_secrets" {
  description = "Secrets for the production environment on GitHub"
  value = join("\n", [
    for name, value in {
      API_FUNCTION        = local.functions.api
      AWS_ACCOUNT_ID      = data.aws_caller_identity.current.account_id
      AWS_DEPLOY_ROLE     = aws_iam_role.deploy.arn
      DICTIONARY_FUNCTION = local.functions.dictionary
      DISTRIBUTION_ID     = aws_cloudfront_distribution.main.id
      DOWNLOAD_FUNCTION   = local.functions.download
      MIGRATE_FUNCTION    = local.functions.migrate
      OPERATOR_FUNCTION   = local.functions.operator
      SITE_URL            = "https://${aws_cloudfront_distribution.main.domain_name}"
      WEB_BUCKET          = aws_s3_bucket.web.bucket
    } : "${name}=${value}"
  ])
}

output "dictionary_bucket" {
  description = "Bucket for the dictionary files"
  value       = aws_s3_bucket.dictionary.bucket
}

output "dictionary_update_arn" {
  description = "Workflow that updates the dictionary, to start it or list its runs"
  value       = aws_sfn_state_machine.dictionary_update.arn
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
