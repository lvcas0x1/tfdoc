variable "env" {
  type = string
}

variable "region" {
  type    = string
  default = "ap-northeast-1"
}

variable "features" {
  type = map(string)
}

variable "findings_bucket_arn" {
  type = string
}

variable "findings_kms_key_arn" {
  type = string
}
