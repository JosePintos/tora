terraform {
  required_version = ">= 1.14"

  # The bucket name has a random suffix, so it comes from backend.hcl, which git
  # ignores: terraform init -backend-config=backend.hcl
  backend "s3" {
    key          = "production/terraform.tfstate"
    region       = "us-east-1"
    encrypt      = true
    use_lockfile = true
  }

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.0"
    }
  }
}
