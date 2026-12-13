resource "aws_notifications_notification_hub" "this" {
  for_each = var.hub_regions

  notification_hub_region = each.value
}

resource "aws_notifications_notification_configuration" "alarms" {
  name                 = "${var.env}-cloudwatch-alarms"
  description          = "CloudWatch alarm state changes"
  aggregation_duration = "SHORT"
}

resource "aws_notifications_event_rule" "alarms" {
  event_pattern = jsonencode({
    detail = {
      state = {
        value = ["ALARM"]
      }
    }
  })
  event_type                     = "CloudWatch Alarm State Change"
  notification_configuration_arn = aws_notifications_notification_configuration.alarms.arn
  regions                        = var.event_regions
  source                         = "aws.cloudwatch"
}

resource "aws_notificationscontacts_email_contact" "ops" {
  name          = "${var.env}-ops"
  email_address = var.contact_email
}

resource "aws_notifications_channel_association" "ops" {
  arn                            = aws_notificationscontacts_email_contact.ops.arn
  notification_configuration_arn = aws_notifications_notification_configuration.alarms.arn
}
