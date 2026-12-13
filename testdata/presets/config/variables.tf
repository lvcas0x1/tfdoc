variable "env" {
  type = string
}

variable "region" {
  type    = string
  default = "ap-northeast-1"
}

variable "recorder_role_arn" {
  type = string
}

variable "delivery_bucket_name" {
  type = string
}

variable "delivery_kms_key_arn" {
  type = string
}

variable "notification_topic_arn" {
  type = string
}

variable "retention_days" {
  type = number
}

variable "rules" {
  type = map(object({
    identifier = string
    frequency  = string
  }))
}
