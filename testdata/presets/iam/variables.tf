variable "region" {
  type    = string
  default = "ap-northeast-1"
}

variable "ci_oidc_provider_arn" {
  description = "ARN of the OIDC provider trusted by the deployment role."
  type        = string
}

variable "permissions_boundary_name" {
  description = "Name of the customer managed policy used as the permissions boundary."
  type        = string
  default     = "example-boundary"
}

variable "account_id" {
  type = string
}
