data "aws_caller_identity" "current" {}

# --- Terraform state bucket ---

# Bucket names are shared by all of AWS, so this one ends in a random suffix.
resource "random_id" "state_bucket" {
  byte_length = 4
}

resource "aws_s3_bucket" "state" {
  bucket = "tora-terraform-state-${random_id.state_bucket.hex}"

  # Losing the state means Terraform no longer knows what it created.
  lifecycle {
    prevent_destroy = true
  }
}

resource "aws_s3_bucket_versioning" "state" {
  bucket = aws_s3_bucket.state.id

  versioning_configuration {
    status = "Enabled"
  }
}

resource "aws_s3_bucket_server_side_encryption_configuration" "state" {
  bucket = aws_s3_bucket.state.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "AES256"
    }
  }
}

resource "aws_s3_bucket_public_access_block" "state" {
  bucket = aws_s3_bucket.state.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

# --- Image repositories ---

resource "aws_ecr_repository" "main" {
  for_each = toset(["api", "migrate"])

  name = "tora-${each.key}"
  # Tags can be pushed again, so a failed deploy of a commit can be repeated.
  # Lambda stores the digest it resolved, not the tag, so nothing running moves.
  image_tag_mutability = "MUTABLE"

  image_scanning_configuration {
    scan_on_push = true
  }
}

resource "aws_ecr_lifecycle_policy" "main" {
  for_each = aws_ecr_repository.main

  repository = each.value.name
  policy = jsonencode({
    rules = [{
      rulePriority = 1
      description  = "Keep the last 10 images"
      selection = {
        tagStatus   = "any"
        countType   = "imageCountMoreThan"
        countNumber = 10
      }
      action = { type = "expire" }
    }]
  })
}

# Lambda needs its own permission to pull the images. If it is missing, Lambda
# tries to add it with the rights of whoever deploys, which would force the
# deploy role to be allowed to edit repository policies.
data "aws_iam_policy_document" "lambda_pull" {
  statement {
    actions = ["ecr:BatchGetImage", "ecr:GetDownloadUrlForLayer"]

    principals {
      type        = "Service"
      identifiers = ["lambda.amazonaws.com"]
    }

    condition {
      test     = "ArnLike"
      variable = "aws:SourceArn"
      values   = ["arn:aws:lambda:us-east-1:${data.aws_caller_identity.current.account_id}:function:*"]
    }
  }
}

resource "aws_ecr_repository_policy" "main" {
  for_each = aws_ecr_repository.main

  repository = each.value.name
  policy     = data.aws_iam_policy_document.lambda_pull.json
}
