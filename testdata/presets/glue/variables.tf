variable "region" {
  type    = string
  default = "ap-northeast-1"
}

variable "env" {
  type = string
}

variable "data_bucket" {
  type = string
}

variable "scripts_bucket" {
  type = string
}

variable "kms_key_arn" {
  type = string
}

variable "glue_role_arn" {
  type = string
}

variable "number_of_workers" {
  type = number
}
