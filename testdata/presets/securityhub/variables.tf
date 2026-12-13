variable "env" {
  type = string
}

variable "region" {
  type    = string
  default = "ap-northeast-1"
}

variable "standards" {
  type = map(string)
}

variable "aggregated_regions" {
  type = list(string)
}
