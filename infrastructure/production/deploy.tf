# What .github/workflows/deploy.yml may do. GitHub proves who it is with a short
# lived token (OIDC), so no AWS key is stored there.

locals {
  github_repository = "JosePintos/tora"
}

data "aws_caller_identity" "current" {}

# An AWS account can hold only one of these for each address.
resource "aws_iam_openid_connect_provider" "github" {
  url            = "https://token.actions.githubusercontent.com"
  client_id_list = ["sts.amazonaws.com"]
}

data "aws_iam_policy_document" "deploy_assume" {
  statement {
    actions = ["sts:AssumeRoleWithWebIdentity"]

    principals {
      type        = "Federated"
      identifiers = [aws_iam_openid_connect_provider.github.arn]
    }

    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:aud"
      values   = ["sts.amazonaws.com"]
    }

    # Every repository on GitHub gets its tokens from the same address, so this
    # line is what keeps the others out. The environment accepts only main.
    condition {
      test     = "StringEquals"
      variable = "token.actions.githubusercontent.com:sub"
      values   = ["repo:${local.github_repository}:environment:production"]
    }
  }
}

resource "aws_iam_role" "deploy" {
  name               = "${local.name}-deploy"
  description        = "Used by the deploy workflow on GitHub"
  assume_role_policy = data.aws_iam_policy_document.deploy_assume.json
}

data "aws_iam_policy_document" "deploy" {
  # Signing in to the image registry can't be limited to one repository.
  statement {
    sid       = "SignInToRegistry"
    actions   = ["ecr:GetAuthorizationToken"]
    resources = ["*"]
  }

  statement {
    sid = "PushImages"
    actions = [
      "ecr:BatchCheckLayerAvailability",
      "ecr:BatchGetImage",
      "ecr:CompleteLayerUpload",
      "ecr:GetDownloadUrlForLayer",
      "ecr:InitiateLayerUpload",
      "ecr:PutImage",
      "ecr:UploadLayerPart",
    ]
    resources = [for repository in data.aws_ecr_repository.main : repository.arn]
  }

  # Both actions answer with the function's settings, secrets included, and AWS
  # has no way to allow one without the other. So the workflow must never print
  # a whole reply: every call picks one field with --query.
  statement {
    sid     = "UpdateFunctions"
    actions = ["lambda:GetFunction", "lambda:UpdateFunctionCode"]
    resources = concat(
      [aws_lambda_function.api.arn, "${aws_lambda_function.api.arn}:*", aws_lambda_function.download.arn],
      [for task in aws_lambda_function.database_task : task.arn],
    )
  }

  statement {
    sid       = "ReleaseApi"
    actions   = ["lambda:GetAlias", "lambda:PublishVersion", "lambda:UpdateAlias"]
    resources = [aws_lambda_function.api.arn, "${aws_lambda_function.api.arn}:*"]
  }

  # Not operator: its commands create accounts and repair the database. Not download
  # or dictionary either: a deploy has no reason to update the dictionary.
  statement {
    sid       = "RunMigrations"
    actions   = ["lambda:InvokeFunction"]
    resources = [aws_lambda_function.database_task["migrate"].arn]
  }

  statement {
    sid       = "UploadWebFiles"
    actions   = ["s3:PutObject"]
    resources = ["${aws_s3_bucket.web.arn}/*"]
  }

  statement {
    sid       = "ClearWebCache"
    actions   = ["cloudfront:CreateInvalidation"]
    resources = [aws_cloudfront_distribution.main.arn]
  }
}

resource "aws_iam_role_policy" "deploy" {
  name   = "deploy"
  role   = aws_iam_role.deploy.id
  policy = data.aws_iam_policy_document.deploy.json
}
