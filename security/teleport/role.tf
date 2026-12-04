data "aws_iam_policy_document" "teleport" {
  statement {
    sid = "ClusterStateStorage"
    actions = [
      "dynamodb:BatchWriteItem",
      "dynamodb:UpdateTimeToLive",
      "dynamodb:PutItem",
      "dynamodb:DeleteItem",
      "dynamodb:Scan",
      "dynamodb:Query",
      "dynamodb:DescribeStream",
      "dynamodb:UpdateItem",
      "dynamodb:DescribeTimeToLive",
      "dynamodb:DescribeTable",
      "dynamodb:GetShardIterator",
      "dynamodb:GetItem",
      "dynamodb:ConditionCheckItem",
      "dynamodb:UpdateTable",
      "dynamodb:GetRecords",
    ]
    resources = [
      aws_dynamodb_table.teleport_backend.arn,
      "${aws_dynamodb_table.teleport_backend.arn}/stream/*",
    ]
  }

  statement {
    sid = "ClusterEventsStorage"
    actions = [
      "dynamodb:BatchWriteItem",
      "dynamodb:UpdateTimeToLive",
      "dynamodb:PutItem",
      "dynamodb:DescribeTable",
      "dynamodb:DeleteItem",
      "dynamodb:GetItem",
      "dynamodb:Scan",
      "dynamodb:Query",
      "dynamodb:UpdateItem",
      "dynamodb:DescribeTimeToLive",
      "dynamodb:UpdateTable",
    ]
    resources = [
      aws_dynamodb_table.teleport_events.arn,
      "${aws_dynamodb_table.teleport_events.arn}/index/*",
    ]
  }

  statement {
    sid = "BucketActions"
    actions = [
      "s3:ListBucketVersions",
      "s3:ListBucketMultipartUploads",
      "s3:ListBucket",
      "s3:GetEncryptionConfiguration",
      "s3:GetBucketVersioning",
    ]
    resources = [aws_s3_bucket.teleport_sessions.arn]
  }

  statement {
    sid = "ObjectActions"
    actions = [
      "s3:GetObjectVersion",
      "s3:GetObjectRetention",
      "s3:GetObject",
      "s3:PutObject",
      "s3:ListMultipartUploadParts",
      "s3:AbortMultipartUpload",
    ]
    resources = ["${aws_s3_bucket.teleport_sessions.arn}/*"]
  }
}

module "teleport_role" {
  source = "../../common/terraform-modules/k8s/pod-role"

  cluster_name         = "management"
  namespace            = "teleport"
  service_account_name = "teleport-cluster"
}

# The policy names the ARNs of resources that this module creates.
# The pod-role module sets a count from its policy_document input, so that input must be known at plan time.
resource "aws_iam_role_policy" "teleport" {
  name   = "teleport"
  role   = module.teleport_role.role_name
  policy = data.aws_iam_policy_document.teleport.json
}
