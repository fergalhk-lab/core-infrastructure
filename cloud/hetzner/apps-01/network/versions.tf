terraform {
  required_version = "1.17.3"

  required_providers {
    hcloud = {
      source  = "hetznercloud/hcloud"
      version = "1.71.0"
    }
    aws = {
      source  = "hashicorp/aws"
      version = "6.75.0"
    }
  }
}
