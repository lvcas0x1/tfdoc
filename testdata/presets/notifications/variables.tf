variable "env" {
  type = string
}

variable "region" {
  type    = string
  default = "ap-northeast-1"
}

variable "hub_regions" {
  type = set(string)
}

variable "event_regions" {
  type = list(string)
}

variable "contact_email" {
  type = string
}
