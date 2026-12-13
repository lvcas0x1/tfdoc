variable "region" {
  type    = string
  default = "us-east-1"
}

variable "root_id" {
  description = "ID of the organization root."
  type        = string
}

variable "security_account_id" {
  description = "Member account that administers security services."
  type        = string
}
