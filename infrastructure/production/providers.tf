provider "aws" {
  region = "us-east-1"

  default_tags {
    tags = {
      Project     = "tora"
      Environment = "production"
      ManagedBy   = "Terraform"
    }
  }
}
