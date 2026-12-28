# The weekly update of the dictionary: a timer starts a workflow, which calls two
# functions, first for the words and then for the kanji. No function has both
# internet access and the database.
# Design: docs/specs/_root/0009-dictionary-updates and 0010-kanji-before-words

# --- What the two functions may do ---

# Has internet access, so it gets nothing from the private network. It can add a
# file, but can't read or delete one.
resource "aws_iam_role" "download" {
  name               = "${local.name}-download"
  assume_role_policy = data.aws_iam_policy_document.lambda_assume.json
}

resource "aws_iam_role_policy_attachment" "download" {
  role       = aws_iam_role.download.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

data "aws_iam_policy_document" "download" {
  statement {
    sid       = "SaveUpdates"
    actions   = ["s3:PutObject"]
    resources = ["${aws_s3_bucket.dictionary.arn}/updates/*"]
  }
}

resource "aws_iam_role_policy" "download" {
  name   = "save-updates"
  role   = aws_iam_role.download.id
  policy = data.aws_iam_policy_document.download.json
}

resource "aws_iam_role" "dictionary" {
  name               = "${local.name}-dictionary"
  assume_role_policy = data.aws_iam_policy_document.lambda_assume.json
}

resource "aws_iam_role_policy_attachment" "dictionary" {
  role       = aws_iam_role.dictionary.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaVPCAccessExecutionRole"
}

data "aws_iam_policy_document" "dictionary" {
  statement {
    sid       = "ReadUpdates"
    actions   = ["s3:GetObject"]
    resources = ["${aws_s3_bucket.dictionary.arn}/updates/*"]
  }
}

resource "aws_iam_role_policy" "dictionary" {
  name   = "read-updates"
  role   = aws_iam_role.dictionary.id
  policy = data.aws_iam_policy_document.dictionary.json
}

# --- The workflow ---

data "aws_iam_policy_document" "dictionary_update_assume" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["states.amazonaws.com"]
    }
  }
}

resource "aws_iam_role" "dictionary_update" {
  name               = "${local.name}-dictionary-update"
  description        = "Used by the workflow that updates the dictionary"
  assume_role_policy = data.aws_iam_policy_document.dictionary_update_assume.json
}

# Not operator or migrate: nothing that runs on a timer may create accounts or
# repair the database.
data "aws_iam_policy_document" "dictionary_update" {
  statement {
    sid     = "RunBothSteps"
    actions = ["lambda:InvokeFunction"]
    resources = [
      aws_lambda_function.download.arn,
      aws_lambda_function.database_task["dictionary"].arn,
    ]
  }
}

resource "aws_iam_role_policy" "dictionary_update" {
  name   = "run-both-steps"
  role   = aws_iam_role.dictionary_update.id
  policy = data.aws_iam_policy_document.dictionary_update.json
}

# Standard and not Express, because it waits up to 40 minutes between two tries,
# and keeps how each run ended for 90 days.
resource "aws_sfn_state_machine" "dictionary_update" {
  name     = "${local.name}-dictionary-update"
  role_arn = aws_iam_role.dictionary_update.arn
  type     = "STANDARD"

  # Go tests compare the names, retries and time limits in this file with the code:
  # apps/api/cmd/migrate/workflow_test.go and apps/api/cmd/download/main_test.go.
  definition = templatefile("${path.module}/dictionary_update.asl.json", {
    download_function_arn   = aws_lambda_function.download.arn
    dictionary_function_arn = aws_lambda_function.database_task["dictionary"].arn
  })

  depends_on = [aws_iam_role_policy.dictionary_update]
}

# --- The two schedules ---

# Without the condition, a schedule in another AWS account could use this role.
data "aws_iam_policy_document" "scheduler_assume" {
  statement {
    actions = ["sts:AssumeRole"]

    principals {
      type        = "Service"
      identifiers = ["scheduler.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.current.account_id]
    }
  }
}

resource "aws_iam_role" "scheduler" {
  name               = "${local.name}-scheduler"
  description        = "Used by the schedules of the dictionary"
  assume_role_policy = data.aws_iam_policy_document.scheduler_assume.json
}

data "aws_iam_policy_document" "scheduler" {
  statement {
    sid       = "StartUpdate"
    actions   = ["states:StartExecution"]
    resources = [aws_sfn_state_machine.dictionary_update.arn]
  }

  statement {
    sid       = "CheckAge"
    actions   = ["lambda:InvokeFunction"]
    resources = [aws_lambda_function.database_task["dictionary"].arn]
  }
}

resource "aws_iam_role_policy" "scheduler" {
  name   = "dictionary"
  role   = aws_iam_role.scheduler.id
  policy = data.aws_iam_policy_document.scheduler.json
}

# To stop one, set state to "DISABLED". Without the daily check, the alarm
# dictionary-age emails you after a few days (alerts.tf).
resource "aws_scheduler_schedule" "dictionary_update" {
  name                         = "${local.name}-dictionary-update"
  description                  = "Updates the dictionary every Monday"
  schedule_expression          = "cron(0 12 ? * MON *)"
  schedule_expression_timezone = "UTC"
  state                        = "ENABLED"

  flexible_time_window {
    mode = "OFF"
  }

  target {
    arn      = aws_sfn_state_machine.dictionary_update.arn
    role_arn = aws_iam_role.scheduler.arn
    input    = "{}"
  }

  depends_on = [aws_iam_role_policy.scheduler]
}

resource "aws_scheduler_schedule" "dictionary_age" {
  name                         = "${local.name}-dictionary-age"
  description                  = "Checks every day how old the dictionary is"
  schedule_expression          = "cron(0 6 * * ? *)"
  schedule_expression_timezone = "UTC"
  state                        = "ENABLED"

  flexible_time_window {
    mode = "OFF"
  }

  target {
    arn      = aws_lambda_function.database_task["dictionary"].arn
    role_arn = aws_iam_role.scheduler.arn
    # Compared with the code by apps/api/cmd/migrate/workflow_test.go.
    input = jsonencode({ action = "check_dictionary_age" })
  }

  depends_on = [aws_iam_role_policy.scheduler]
}
