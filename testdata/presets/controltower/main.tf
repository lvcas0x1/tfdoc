resource "aws_controltower_landing_zone" "this" {
  version           = "4.0"
  manifest_json     = jsonencode(var.landing_zone_manifest)
  remediation_types = ["INHERITANCE_DRIFT"]
}

resource "aws_controltower_baseline" "workloads" {
  baseline_identifier = "arn:aws:controltower:ap-northeast-1::baseline/17BSJV3IGJ2QSGA2"
  baseline_version    = "4.0"
  target_identifier   = var.workloads_ou_arn

  parameters {
    key   = "IdentityCenterEnabledBaselineArn"
    value = var.identity_center_baseline_arn
  }
}

resource "aws_controltower_control" "restrict_root_user" {
  control_identifier = "arn:aws:controltower:ap-northeast-1::control/AWS-GR_RESTRICT_ROOT_USER"
  target_identifier  = var.workloads_ou_arn
}

resource "aws_controltower_control" "ebs_volume_in_use" {
  control_identifier = "arn:aws:controltower:ap-northeast-1::control/AWS-GR_EC2_VOLUME_INUSE_CHECK"
  target_identifier  = var.workloads_ou_arn
}
