variable "region" {
  type    = string
  default = "ap-northeast-1"
}

variable "env" {
  type = string
}

variable "buckets" {
  description = "Buckets to create, keyed by logical name."
  type = map(object({
    versioning = bool
  }))
}

variable "noncurrent_days" {
  description = "Days to keep noncurrent object versions."
  type        = number
  default     = 30
}

variable "transition_days" {
  type    = number
  default = 30
}

variable "enable_replication" {
  type    = bool
  default = false
}

variable "replica_bucket_arn" {
  type    = string
  default = ""
}

variable "replication_role_arn" {
  type    = string
  default = ""
}
