terraform {
  required_version = "1.17.3"

  required_providers {
    github = {
      source  = "integrations/github"
      version = "6.13.0"
    }
    aws = {
      source  = "hashicorp/aws"
      version = "6.75.0"
    }
    random = {
      source  = "hashicorp/random"
      version = "3.9.1"
    }
  }
}
