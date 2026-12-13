variable "region" {
  type = string
}

# AWS Managed Microsoft AD directory owned by the directoryservice preset.
variable "directory_id" {
  type = string
}

# Subnets owned by the vpc preset.
variable "subnet_ids" {
  type = list(string)
}

# KMS key owned by another preset.
variable "volume_kms_key_arn" {
  type = string
}

variable "bundle_id" {
  type = string
}

variable "users" {
  type = map(object({
    compute_type = string
  }))
}

variable "auto_stop_minutes" {
  type    = number
  default = 60
}
