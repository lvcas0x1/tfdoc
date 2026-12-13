variable "region" {
  type    = string
  default = "ap-northeast-1"
}

variable "env" {
  type = string
}

variable "kms_key_arn" {
  type = string
}

variable "backup_role_arn" {
  type = string
}

variable "dr_vault_arn" {
  type = string
}

variable "retention_days" {
  type = number
}
