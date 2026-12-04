# The trust policy names the account root and limits it with aws:PrincipalArn.
# A role ARN as principal would need the Teleport role to exist before this apply.
# IAM also stores the internal ID of a principal role, so a recreate of that role would break the trust.
resource "aws_iam_role" "engineer" {
  for_each = local.engineer_roles

  name = each.key

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect    = "Allow"
        Principal = { AWS = "arn:aws:iam::740994137039:root" }
        Action    = "sts:AssumeRole"
        Condition = {
          ArnEquals = { "aws:PrincipalArn" = local.teleport_app_service_role_arn }
        }
      }
    ]
  })
}

resource "aws_iam_role_policy_attachment" "engineer" {
  for_each = local.engineer_roles

  role       = aws_iam_role.engineer[each.key].name
  policy_arn = each.value
}
