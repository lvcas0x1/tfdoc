variable "region" {
  type    = string
  default = "ap-northeast-1"
}

variable "env" {
  type = string
}

variable "results_bucket" {
  type = string
}

variable "kms_key_arn" {
  type = string
}

variable "bytes_scanned_cutoff" {
  type = number
}
