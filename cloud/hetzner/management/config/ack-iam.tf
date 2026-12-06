data "aws_iam_policy_document" "k8s_workload_boundary" {
  statement {
    effect    = "Allow"
    actions   = ["*"]
    resources = ["*"]
  }

  # IAM Identity Center can give administrator access without an iam: call.
  # The boundary denies it too.
  statement {
    effect = "Deny"
    actions = [
      "iam:*",
      "organizations:*",
      "account:*",
      "sso:*",
      "sso-directory:*",
      "identitystore:*",
    ]
    resources = ["*"]
  }

  # A role that trusts the account root could give administrator rights, so a role with the boundary cannot assume any role.
  # A workload still gets its own role through sts:AssumeRoleWithWebIdentity, which is not denied.
  statement {
    effect    = "Deny"
    actions   = ["sts:AssumeRole"]
    resources = ["*"]
  }
}

# The path must not be /k8s/. The ACK IAM controller can change policies below /k8s/.
resource "aws_iam_policy" "k8s_workload_boundary" {
  name   = "k8s-workload-boundary"
  path   = "/"
  policy = data.aws_iam_policy_document.k8s_workload_boundary.json
}

locals {
  ack_iam_role_arns          = format("arn:aws:iam::%s:role/k8s/*", module.meta.aws_account_ids[local.auth_aws_account])
  ack_iam_policy_arns        = format("arn:aws:iam::%s:policy/k8s/*", module.meta.aws_account_ids[local.auth_aws_account])
  # An OIDC provider ARN has no path, so the controller can manage every OIDC provider in the account.
  ack_iam_oidc_provider_arns = format("arn:aws:iam::%s:oidc-provider/*", module.meta.aws_account_ids[local.auth_aws_account])
}

data "aws_iam_policy_document" "ack_iam_controller" {
  statement {
    sid    = "ReadRoles"
    effect = "Allow"
    actions = [
      "iam:GetRole",
      "iam:GetRolePolicy",
      "iam:ListRolePolicies",
      "iam:ListAttachedRolePolicies",
      "iam:ListRoleTags",
    ]
    resources = [local.ack_iam_role_arns]
  }

  statement {
    sid    = "ReadPolicies"
    effect = "Allow"
    actions = [
      "iam:GetPolicy",
      "iam:GetPolicyVersion",
      "iam:ListPolicyVersions",
      "iam:ListPolicyTags",
    ]
    resources = [local.ack_iam_policy_arns]
  }

  statement {
    sid    = "WriteBoundedRoles"
    effect = "Allow"
    actions = [
      "iam:CreateRole",
      "iam:AttachRolePolicy",
      "iam:DetachRolePolicy",
      "iam:PutRolePolicy",
      "iam:DeleteRolePolicy",
      "iam:PutRolePermissionsBoundary",
    ]
    resources = [local.ack_iam_role_arns]

    condition {
      test     = "StringEquals"
      variable = "iam:PermissionsBoundary"
      values   = [aws_iam_policy.k8s_workload_boundary.arn]
    }
  }

  statement {
    sid    = "ManageRoles"
    effect = "Allow"
    actions = [
      "iam:UpdateRole",
      "iam:UpdateRoleDescription",
      "iam:UpdateAssumeRolePolicy",
      "iam:TagRole",
      "iam:UntagRole",
      "iam:DeleteRole",
    ]
    resources = [local.ack_iam_role_arns]
  }

  statement {
    sid    = "ManagePolicies"
    effect = "Allow"
    actions = [
      "iam:CreatePolicy",
      "iam:CreatePolicyVersion",
      "iam:DeletePolicyVersion",
      "iam:DeletePolicy",
      "iam:TagPolicy",
      "iam:UntagPolicy",
    ]
    resources = [local.ack_iam_policy_arns]
  }

  # capi-bootstrapper creates an ACK OpenIDConnectProvider for each workload cluster.
  statement {
    sid    = "ManageOIDCProviders"
    effect = "Allow"
    actions = [
      "iam:CreateOpenIDConnectProvider",
      "iam:GetOpenIDConnectProvider",
      "iam:DeleteOpenIDConnectProvider",
      "iam:AddClientIDToOpenIDConnectProvider",
      "iam:RemoveClientIDFromOpenIDConnectProvider",
      "iam:UpdateOpenIDConnectProviderThumbprint",
      "iam:TagOpenIDConnectProvider",
      "iam:UntagOpenIDConnectProvider",
      "iam:ListOpenIDConnectProviderTags",
    ]
    resources = [local.ack_iam_oidc_provider_arns]
  }

  # ACK resource adoption is on by default. Without this statement, a user of
  # ACK objects could adopt and delete the providers that the platform needs.
  # The GitHub provider is in cloud/aws/platform/bootstrap/github-actions.tf.
  statement {
    sid    = "ProtectPlatformOIDCProviders"
    effect = "Deny"
    actions = [
      "iam:DeleteOpenIDConnectProvider",
      "iam:AddClientIDToOpenIDConnectProvider",
      "iam:RemoveClientIDFromOpenIDConnectProvider",
      "iam:UpdateOpenIDConnectProviderThumbprint",
      "iam:TagOpenIDConnectProvider",
      "iam:UntagOpenIDConnectProvider",
    ]
    resources = [
      format("arn:aws:iam::%s:oidc-provider/token.actions.githubusercontent.com", module.meta.aws_account_ids[local.auth_aws_account]),
      data.aws_ssm_parameter.management_oidc_provider_arn.value,
    ]
  }
}

module "ack_iam_controller_role" {
  source = "../../../../common/terraform-modules/k8s/pod-role"

  cluster_name         = "management"
  namespace            = "ack-iam-controller"
  service_account_name = "ack-iam-controller"
}

# The policy is not the policy_document input of the module. The document
# names the ARN of the boundary policy, which Terraform does not know before
# the first apply. The module sets a count from that input, and a count must
# be known at plan time.
resource "aws_iam_role_policy" "ack_iam_controller" {
  name   = "ack-iam-controller"
  role   = module.ack_iam_controller_role.role_name
  policy = data.aws_iam_policy_document.ack_iam_controller.json
}
