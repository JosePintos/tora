resource "aws_db_subnet_group" "main" {
  name       = local.name
  subnet_ids = [for subnet in aws_subnet.private : subnet.id]
}

resource "aws_db_instance" "main" {
  identifier = local.name

  engine = "postgres"
  # Only the major version: AWS installs the minor ones by itself.
  engine_version             = "17"
  auto_minor_version_upgrade = true
  # Without this, AWS charges extra once Postgres 17 is out of support.
  engine_lifecycle_support = "open-source-rds-extended-support-disabled"
  instance_class           = "db.t4g.micro"

  # max_allocated_storage is left out, so the disk (and its cost) never grows.
  allocated_storage = 20
  storage_type      = "gp3"
  storage_encrypted = true

  db_name  = "tora"
  username = "tora_owner"
  password = local.secrets["db-owner-password"]

  multi_az               = false
  publicly_accessible    = false
  db_subnet_group_name   = aws_db_subnet_group.main.name
  vpc_security_group_ids = [aws_security_group.database.id]
  ca_cert_identifier     = "rds-ca-rsa2048-g1"

  # Seven days of backups, restorable to any moment in them.
  backup_retention_period   = 7
  copy_tags_to_snapshot     = true
  deletion_protection       = true
  skip_final_snapshot       = false
  final_snapshot_identifier = "${local.name}-final"
}
