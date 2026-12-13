resource "aws_launch_template" "app" {
  name                   = "example-prod-app"
  image_id               = var.ami_id
  instance_type          = "m7g.large"
  vpc_security_group_ids = var.security_group_ids
  update_default_version = true

  iam_instance_profile {
    name = var.instance_profile_name
  }

  metadata_options {
    http_endpoint               = "enabled"
    http_tokens                 = "required"
    http_put_response_hop_limit = 1
  }

  monitoring {
    enabled = true
  }

  block_device_mappings {
    device_name = "/dev/xvda"

    ebs {
      volume_size           = 30
      volume_type           = "gp3"
      encrypted             = true
      kms_key_id            = var.kms_key_arn
      delete_on_termination = true
    }
  }
}

# One application server per Availability Zone.
resource "aws_instance" "app" {
  for_each = var.app_placements

  availability_zone       = each.value.availability_zone
  subnet_id               = each.value.subnet_id
  disable_api_termination = true

  launch_template {
    id      = aws_launch_template.app.id
    version = "$Default"
  }
}

resource "aws_ebs_volume" "data" {
  for_each = var.app_placements

  availability_zone = each.value.availability_zone
  size              = 100
  type              = "gp3"
  iops              = 3000
  throughput        = 125
  encrypted         = true
  kms_key_id        = var.kms_key_arn
  final_snapshot    = true
}

resource "aws_volume_attachment" "data" {
  for_each = var.app_placements

  device_name = "/dev/xvdf"
  volume_id   = aws_ebs_volume.data[each.key].id
  instance_id = aws_instance.app[each.key].id
}

resource "aws_autoscaling_group" "batch" {
  name                      = "example-prod-batch"
  min_size                  = 2
  max_size                  = 6
  desired_capacity          = 2
  vpc_zone_identifier       = var.batch_subnet_ids
  health_check_type         = "EC2"
  health_check_grace_period = 300

  launch_template {
    id      = aws_launch_template.app.id
    version = "$Default"
  }
}

resource "aws_autoscaling_policy" "batch_cpu" {
  name                   = "example-prod-batch-cpu"
  autoscaling_group_name = aws_autoscaling_group.batch.name
  policy_type            = "TargetTrackingScaling"

  target_tracking_configuration {
    predefined_metric_specification {
      predefined_metric_type = "ASGAverageCPUUtilization"
    }
    target_value = 60
  }
}
