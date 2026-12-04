locals {
  # The roles that common/terraform-modules/aws/account-bootstrap creates in each account.
  engineer_role_arns = [
    for pair in setproduct(values(module.meta.aws_account_ids), ["engineer-admin", "engineer-readonly"]) :
    format("arn:aws:iam::%s:role/%s", pair[0], pair[1])
  ]
}
