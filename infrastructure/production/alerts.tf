# Everything here ends in an email to var.alert_email. AWS sends one message to
# confirm the address first, and no alarm arrives before you accept it.

resource "aws_sns_topic" "alerts" {
  name = "${local.name}-alerts"
  # Not encrypted with the AWS managed key: alarms can't publish to a topic that
  # is, and they would fail in silence. The messages hold no user data.
}

resource "aws_sns_topic_subscription" "alert_email" {
  topic_arn = aws_sns_topic.alerts.arn
  protocol  = "email"
  endpoint  = var.alert_email
}

# --- Errors ---

# The API logs one JSON line at level ERROR for each internal error. The visitor
# only sees INTERNAL_SERVER_ERROR with HTTP 200, so nothing else notices these.
resource "aws_cloudwatch_log_metric_filter" "api_error_logs" {
  name           = "${local.name}-api-error-logs"
  log_group_name = aws_cloudwatch_log_group.functions["api"].name
  pattern        = "{ $.level = \"ERROR\" }"

  metric_transformation {
    namespace = "Tora/Production"
    name      = "ApiErrorLogs"
    value     = "1"
  }
}

resource "aws_cloudwatch_metric_alarm" "api_error_logs" {
  alarm_name        = "${local.name}-api-error-logs"
  alarm_description = "The API logged an internal error. What to do: infrastructure/README.md, Alerts"
  namespace         = aws_cloudwatch_log_metric_filter.api_error_logs.metric_transformation[0].namespace
  metric_name       = aws_cloudwatch_log_metric_filter.api_error_logs.metric_transformation[0].name

  statistic           = "Sum"
  period              = 300
  evaluation_periods  = 1
  comparison_operator = "GreaterThanOrEqualToThreshold"
  threshold           = 1
  # No errors means no data, which is the good case.
  treat_missing_data = "notBreaching"

  alarm_actions = [aws_sns_topic.alerts.arn]
}

# The other half: a crash or a timeout stops the API before it can log an error.
resource "aws_cloudwatch_metric_alarm" "api_failed_invocations" {
  alarm_name        = "${local.name}-api-failed-invocations"
  alarm_description = "The API function crashed or ran out of time. What to do: infrastructure/README.md, Alerts"
  namespace         = "AWS/Lambda"
  metric_name       = "Errors"
  dimensions        = { FunctionName = aws_lambda_function.api.function_name }

  statistic           = "Sum"
  period              = 300
  evaluation_periods  = 1
  comparison_operator = "GreaterThanOrEqualToThreshold"
  threshold           = 1
  treat_missing_data  = "notBreaching"

  alarm_actions = [aws_sns_topic.alerts.arn]
}

# --- Database disk ---

# The disk never grows by itself (database.tf), and Postgres stops accepting
# writes when it is full.
resource "aws_cloudwatch_metric_alarm" "database_disk" {
  alarm_name        = "${local.name}-database-disk"
  alarm_description = "Less than 2 GB of database disk is free. What to do: infrastructure/README.md, Alerts"
  namespace         = "AWS/RDS"
  metric_name       = "FreeStorageSpace"
  dimensions        = { DBInstanceIdentifier = aws_db_instance.main.identifier }

  statistic           = "Minimum"
  period              = 300
  evaluation_periods  = 1
  comparison_operator = "LessThanThreshold"
  threshold           = 2 * 1024 * 1024 * 1024 # the metric is in bytes

  alarm_actions = [aws_sns_topic.alerts.arn]
}

# --- Cost ---

# Covers the whole AWS account, not only Tora. AWS updates the numbers a few
# times a day, so this warns you, it doesn't stop anything.
resource "aws_budgets_budget" "monthly" {
  name         = "${local.name}-monthly"
  budget_type  = "COST"
  time_unit    = "MONTHLY"
  limit_amount = "15"
  limit_unit   = "USD"

  # Otherwise the starting credits would hide the real cost until they run out.
  cost_types {
    include_credit = false
  }

  # At 100% and not earlier: the normal bill is already above 80% of the limit.
  # Budgets writes to the address itself, so this one needs no confirmation.
  dynamic "notification" {
    for_each = toset(["ACTUAL", "FORECASTED"])

    content {
      notification_type          = notification.value
      comparison_operator        = "GREATER_THAN"
      threshold                  = 100
      threshold_type             = "PERCENTAGE"
      subscriber_email_addresses = [var.alert_email]
    }
  }
}
