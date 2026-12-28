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

# One role for api and migrate: each only writes logs and joins the network. What
# sets them apart, the database user, comes from their settings.
resource "aws_iam_role" "functions" {
  name               = "${local.name}-functions"
  assume_role_policy = data.aws_iam_policy_document.lambda_assume.json
}

resource "aws_iam_role_policy_attachment" "functions" {
  role       = aws_iam_role.functions.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaVPCAccessExecutionRole"
}

# The operator has its own role, because it may read all the dictionary files. The
# roles of download and dictionary are in dictionary_update.tf.
resource "aws_iam_role" "operator" {
  name               = "${local.name}-operator"
  assume_role_policy = data.aws_iam_policy_document.lambda_assume.json
}

resource "aws_iam_role_policy_attachment" "operator" {
  role       = aws_iam_role.operator.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaVPCAccessExecutionRole"
}

data "aws_iam_policy_document" "operator" {
  statement {
    sid       = "ReadDictionaryFiles"
    actions   = ["s3:GetObject"]
    resources = ["${aws_s3_bucket.dictionary.arn}/*"]
  }
}

resource "aws_iam_role_policy" "operator" {
  name   = "read-dictionary"
  role   = aws_iam_role.operator.id
  policy = data.aws_iam_policy_document.operator.json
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

# All run the migrate image as the database owner. The deploy workflow may call
# migrate, which can only move the schema forward. The weekly update may call
# dictionary, which can only replace the dictionary. Only you may call operator.
# A Go test checks these settings: apps/api/cmd/migrate/workflow_test.go.
resource "aws_lambda_function" "database_task" {
  for_each = {
    migrate = {
      description = "Applies the Tora database migrations"
      role        = aws_iam_role.functions.arn
      timeout     = 300
      environment = { APP_DB_PASSWORD = local.secrets["db-app-password"] }
    }
    operator = {
      description = "Private Tora commands, listed in infrastructure/README.md"
      role        = aws_iam_role.operator.arn
      # The longest that Lambda allows, for loading the dictionary.
      timeout = 900
      environment = {
        OPERATOR_ACTIONS  = "true"
        DICTIONARY_BUCKET = aws_s3_bucket.dictionary.bucket
      }
    }
    dictionary = {
      description = "Loads the weekly dictionary update, and checks its age"
      role        = aws_iam_role.dictionary.arn
      timeout     = 900
      environment = {
        DICTIONARY_ACTIONS = "true"
        DICTIONARY_BUCKET  = aws_s3_bucket.dictionary.bucket
      }
    }
  }

  function_name = local.functions[each.key]
  description   = each.value.description
  role          = each.value.role
  package_type  = "Image"
  image_uri     = "${data.aws_ecr_repository.main["migrate"].repository_url}:${var.image_tag}"
  architectures = ["arm64"]
  memory_size   = 512
  timeout       = each.value.timeout

  environment {
    variables = merge(each.value.environment, { DATABASE_URL = local.owner_database_url })
  }

  vpc_config {
    subnet_ids         = [for subnet in aws_subnet.private : subnet.id]
    security_group_ids = [aws_security_group.functions.id]
  }

  depends_on = [
    aws_cloudwatch_log_group.functions,
    aws_iam_role_policy.dictionary,
    aws_iam_role_policy.operator,
    aws_iam_role_policy_attachment.dictionary,
    aws_iam_role_policy_attachment.functions,
    aws_iam_role_policy_attachment.operator,
  ]

  lifecycle {
    ignore_changes = [image_uri]
  }
}

# Outside the private network, so it has internet. That is why it must never get
# the address or the password of the database.
# A Go test checks its setting and entry point: apps/api/cmd/download/main_test.go.
resource "aws_lambda_function" "download" {
  function_name = local.functions.download
  description   = "Downloads the newest dictionary file into the bucket"
  role          = aws_iam_role.download.arn
  package_type  = "Image"
  image_uri     = "${data.aws_ecr_repository.main["migrate"].repository_url}:${var.image_tag}"
  architectures = ["arm64"]
  memory_size   = 256
  timeout       = 300

  # The image starts /migrate by itself.
  image_config {
    entry_point = ["/download"]
  }

  environment {
    variables = { DICTIONARY_BUCKET = aws_s3_bucket.dictionary.bucket }
  }

  depends_on = [
    aws_cloudwatch_log_group.functions,
    aws_iam_role_policy.download,
    aws_iam_role_policy_attachment.download,
  ]

  lifecycle {
    ignore_changes = [image_uri]
  }
}
