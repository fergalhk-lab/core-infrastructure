# The common/terraform-modules/k8s/cluster module writes this parameter for the management cluster.
data "aws_ssm_parameter" "management_oidc_provider_arn" {
  name = "/k8s/management/oidc-provider-arn"
}
