variable "name" {
  type = string
}

variable "versioning" {
  type = bool
}

variable "noncurrent_days" {
  type = number
}

variable "transition_days" {
  type = number
}

variable "enable_replication" {
  type = bool
}

variable "replica_bucket_arn" {
  type = string
}

variable "replication_role_arn" {
  type = string
}
