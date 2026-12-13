variable "region" {
  description = "Control Tower home Region."
  type        = string
  default     = "ap-northeast-1"
}

variable "workloads_ou_arn" {
  description = "ARN of the Workloads organizational unit (managed by the organizations preset)."
  type        = string
}

variable "identity_center_baseline_arn" {
  description = "ARN of the enabled IdentityCenterBaseline that AWSControlTowerBaseline depends on."
  type        = string
}

variable "landing_zone_manifest" {
  description = "Landing zone manifest (landing zone version 4.0 structure, see Launch your landing zone using the AWS Control Tower APIs)."
  type        = any
}
