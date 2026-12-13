resource "aws_config_configuration_recorder" "this" {
  name     = "${var.env}-recorder"
  role_arn = var.recorder_role_arn

  recording_group {
    all_supported                 = true
    include_global_resource_types = true
  }

  recording_mode {
    recording_frequency = "CONTINUOUS"
  }
}

resource "aws_config_delivery_channel" "this" {
  name           = "${var.env}-delivery"
  s3_bucket_name = var.delivery_bucket_name
  s3_key_prefix  = "config"
  s3_kms_key_arn = var.delivery_kms_key_arn
  sns_topic_arn  = var.notification_topic_arn

  snapshot_delivery_properties {
    delivery_frequency = "TwentyFour_Hours"
  }

  depends_on = [aws_config_configuration_recorder.this]
}

resource "aws_config_configuration_recorder_status" "this" {
  name       = aws_config_configuration_recorder.this.name
  is_enabled = true

  depends_on = [aws_config_delivery_channel.this]
}

resource "aws_config_retention_configuration" "this" {
  retention_period_in_days = var.retention_days
}

resource "aws_config_config_rule" "this" {
  for_each = var.rules

  name                        = "${var.env}-${each.key}"
  maximum_execution_frequency = each.value.frequency

  source {
    owner             = "AWS"
    source_identifier = each.value.identifier
  }

  depends_on = [aws_config_configuration_recorder.this]
}
