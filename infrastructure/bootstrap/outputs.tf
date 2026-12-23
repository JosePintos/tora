output "image_repository_urls" {
  description = "Where to push the api and migrate images"
  value       = { for name, repository in aws_ecr_repository.main : name => repository.repository_url }
}

output "state_bucket" {
  description = "Bucket for the production state. Goes into production/backend.hcl"
  value       = aws_s3_bucket.state.bucket
}
