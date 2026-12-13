variable "region" {
  type    = string
  default = "ap-northeast-1"
}

variable "env" {
  type = string
}

variable "subnet_ids" {
  type = list(string)
}

variable "security_group_ids" {
  type = list(string)
}

variable "kms_key_arn" {
  type = string
}

variable "instances" {
  type = map(object({
    az             = string
    promotion_tier = number
  }))
}

variable "instance_class" {
  type = string
}

variable "backup_retention_days" {
  type = number
}

variable "monitoring_role_arn" {
  type = string
}
