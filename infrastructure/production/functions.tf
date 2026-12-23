data "aws_ecr_repository" "main" {
  for_each = toset(["api", "migrate"])

  name = "tora-${each.key}"
}

data "aws_iam_policy_document" "lambda_assume" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["lambda.amazonaws.com"]
    }
  }
}

# One role for the three functions: each only writes logs and joins the network.
# What sets them apart, the database user, comes from their settings.
resource "aws_iam_role" "functions" {
  name               = "${local.name}-functions"
  assume_role_policy = data.aws_iam_policy_document.lambda_assume.json
}

resource "aws_iam_role_policy_attachment" "functions" {
  role       = aws_iam_role.functions.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaVPCAccessExecutionRole"
}

# Created here, because Lambda would otherwise create them and keep logs forever.
resource "aws_cloudwatch_log_group" "functions" {
  for_each = local.functions

  name              = "/aws/lambda/${each.value}"
  retention_in_days = 30
}

resource "aws_lambda_function" "api" {
  function_name = local.functions.api
  description   = "Tora GraphQL API"
  role          = aws_iam_role.functions.arn
  package_type  = "Image"
  image_uri     = "${data.aws_ecr_repository.main["api"].repository_url}:${var.image_tag}"
  architectures = ["arm64"]
  # Lambda gives CPU in proportion to memory, and password hashing needs CPU.
  memory_size                    = 1024
  timeout                        = 20
  reserved_concurrent_executions = var.api_reserved_concurrency
  # Publishes a fixed version on every change. Users reach it only when the
  # deploy workflow moves the "live" alias to it.
  publish = true

  environment {
    variables = {
      APP_ENV              = "production"
      DATABASE_URL         = local.app_database_url
      JWT_SECRET           = local.secrets["jwt-secret"]
      ORIGIN_SECRET        = local.secrets["origin-secret"]
      REGISTRATION_ENABLED = tostring(var.registration_enabled)
    }
  }

  vpc_config {
    subnet_ids         = [for subnet in aws_subnet.private : subnet.id]
    security_group_ids = [aws_security_group.functions.id]
  }

  depends_on = [
    aws_cloudwatch_log_group.functions,
    aws_iam_role_policy_attachment.functions,
  ]

  # The deploy workflow owns the image.
  lifecycle {
    ignore_changes = [image_uri]
  }
}

resource "aws_lambda_alias" "live" {
  name             = "live"
  description      = "The version that users reach"
  function_name    = aws_lambda_function.api.function_name
  function_version = aws_lambda_function.api.version

  # The deploy workflow owns the version.
  lifecycle {
    ignore_changes = [function_version]
  }
}

# Both run the migrate image as the database owner. The deploy workflow may call
# migrate, which can only move the schema forward. Only you may call operator.
resource "aws_lambda_function" "database_task" {
  for_each = {
    migrate = {
      description = "Applies the Tora database migrations"
      environment = { APP_DB_PASSWORD = local.secrets["db-app-password"] }
    }
    operator = {
      description = "Private Tora commands: status, force, verify, create_user"
      environment = { OPERATOR_ACTIONS = "true" }
    }
  }

  function_name = local.functions[each.key]
  description   = each.value.description
  role          = aws_iam_role.functions.arn
  package_type  = "Image"
  image_uri     = "${data.aws_ecr_repository.main["migrate"].repository_url}:${var.image_tag}"
  architectures = ["arm64"]
  memory_size   = 512
  timeout       = 300

  environment {
    variables = merge(each.value.environment, { DATABASE_URL = local.owner_database_url })
  }

  vpc_config {
    subnet_ids         = [for subnet in aws_subnet.private : subnet.id]
    security_group_ids = [aws_security_group.functions.id]
  }

  depends_on = [
    aws_cloudwatch_log_group.functions,
    aws_iam_role_policy_attachment.functions,
  ]

  lifecycle {
    ignore_changes = [image_uri]
  }
}
