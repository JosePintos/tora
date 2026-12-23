# You create these four by hand (infrastructure/README.md). Terraform reads them
# and hands them to the functions, so they also end up in the Terraform state:
# keep the state bucket private.
data "aws_ssm_parameter" "secret" {
  for_each = toset(["jwt-secret", "origin-secret", "db-owner-password", "db-app-password"])

  name = "/tora/production/${each.key}"
}
