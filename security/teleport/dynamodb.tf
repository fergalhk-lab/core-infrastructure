# Teleport enables the stream and the time-to-live itself at start if they are absent.
# The values below are the values that the Teleport source sets in
# lib/backend/dynamo/dynamodbbk.go and lib/events/dynamoevents/dynamoevents.go.

resource "aws_dynamodb_table" "teleport_backend" {
  name         = "teleport-backend"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "HashKey"
  range_key    = "FullPath"

  attribute {
    name = "HashKey"
    type = "S"
  }

  attribute {
    name = "FullPath"
    type = "S"
  }

  stream_enabled   = true
  stream_view_type = "NEW_IMAGE"

  # The table holds the certificate authorities of the cluster.
  deletion_protection_enabled = true

  ttl {
    attribute_name = "Expires"
    enabled        = true
  }
}

resource "aws_dynamodb_table" "teleport_events" {
  name         = "teleport-events"
  billing_mode = "PAY_PER_REQUEST"
  hash_key     = "SessionID"
  range_key    = "EventIndex"

  attribute {
    name = "SessionID"
    type = "S"
  }

  attribute {
    name = "EventIndex"
    type = "N"
  }

  attribute {
    name = "CreatedAtDate"
    type = "S"
  }

  attribute {
    name = "CreatedAt"
    type = "N"
  }

  global_secondary_index {
    name            = "timesearchV2"
    projection_type = "ALL"
    key_schema {
      attribute_name = "CreatedAtDate"
      key_type       = "HASH"
    }
    key_schema {
      attribute_name = "CreatedAt"
      key_type       = "RANGE"
    }
  }

  ttl {
    attribute_name = "Expires"
    enabled        = true
  }
}
