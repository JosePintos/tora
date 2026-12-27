# The JMdict files that the operator loads into the database. You upload them by
# hand (infrastructure/README.md, Load the dictionary). Nothing here is secret, but
# a file decides what every user sees, so only you can add one.

resource "aws_s3_bucket" "dictionary" {
  bucket_prefix = "tora-dictionary-"
}

# With S3's own key, which is enough here. A key of ours in KMS would cost money and
# need one more right for the operator.
resource "aws_s3_bucket_server_side_encryption_configuration" "dictionary" {
  bucket = aws_s3_bucket.dictionary.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "AES256"
    }
  }
}

resource "aws_s3_bucket_public_access_block" "dictionary" {
  bucket = aws_s3_bucket.dictionary.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}
