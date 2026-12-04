# The role of the Teleport application service (teleport-kube-agent).
# The service assumes the engineer roles to give access to the AWS console and CLI.
module "app_service_role" {
  source = "../../common/terraform-modules/k8s/pod-role"

  cluster_name         = "management"
  namespace            = "teleport"
  service_account_name = "teleport-kube-agent"
}

# The engineer roles trust the account root, so IAM also needs this identity policy.
data "aws_iam_policy_document" "app_service" {
  statement {
    sid       = "AssumeEngineerRoles"
    actions   = ["sts:AssumeRole"]
    resources = local.engineer_role_arns
  }
}

# The pod-role module sets a count from its policy_document input, so that input must be known at plan time.
resource "aws_iam_role_policy" "app_service" {
  name   = "assume-engineer-roles"
  role   = module.app_service_role.role_name
  policy = data.aws_iam_policy_document.app_service.json
}
