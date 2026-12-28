locals {
  name = "tora-production"

  # Zones chosen by ID, because a zone's name (us-east-1a) points to a different
  # place in each account. RDS wants subnets in two zones, even for one instance.
  subnets = {
    "use1-az1" = "10.0.0.0/24"
    "use1-az2" = "10.0.1.0/24"
  }

  # Certificates are checked against the bundle in both images (verify-full), so
  # nobody inside the network can pose as the database.
  database_address = "${aws_db_instance.main.address}:5432/${aws_db_instance.main.db_name}?sslmode=verify-full&sslrootcert=/certs/rds.pem"

  owner_database_url = "postgres://${aws_db_instance.main.username}:${local.secrets["db-owner-password"]}@${local.database_address}"
  # Each Lambda copy handles one request at a time, so two connections are plenty.
  app_database_url = "postgres://tora_app:${local.secrets["db-app-password"]}@${local.database_address}&pool_max_conns=2"

  secrets = { for name, parameter in data.aws_ssm_parameter.secret : name => parameter.value }

  functions = {
    api        = "${local.name}-api"
    dictionary = "${local.name}-dictionary"
    download   = "${local.name}-download"
    migrate    = "${local.name}-migrate"
    operator   = "${local.name}-operator"
  }

  # The licence of JMdict asks for an update once a month. This leaves about a week
  # to find out why there was none.
  dictionary_max_age_days = 21
}
