variable "region" {
  description = "Region where the IAM Identity Center instance is enabled."
  type        = string
  default     = "ap-northeast-1"
}

variable "instance_arn" {
  description = "ARN of the IAM Identity Center organization instance."
  type        = string
}

variable "identity_store_id" {
  description = "ID of the identity store of the instance."
  type        = string
}

variable "workload_account_id" {
  description = "Member account the groups get access to."
  type        = string
}
