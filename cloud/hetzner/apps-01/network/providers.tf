locals {
  hetzner_project = "apps-01"

  // aws account the cluster is authorized to assume roles in
  auth_aws_account = "platform"
}

module "authmeta" {
  source                   = "../../../../common/terraform-modules/authmeta"
  enabled_hetzner_projects = [local.hetzner_project]
}

provider "hcloud" {
  token = module.authmeta.hetzner_keys[local.hetzner_project]
}

provider "aws" {
  assume_role {
    role_arn = module.meta.aws_deploy_role_arns[local.auth_aws_account]
  }
}
