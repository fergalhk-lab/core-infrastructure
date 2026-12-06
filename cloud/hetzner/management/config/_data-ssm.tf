# The cloud/hetzner/management/bootstrap module writes this parameter.
data "aws_ssm_parameter" "management_oidc_provider_arn" {
  name = "/k8s/management/oidc-provider-arn"
}
