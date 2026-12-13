variable "region" {
  type    = string
  default = "ap-northeast-1"
}

variable "vpc_id" {
  description = "ID of the VPC that holds the security groups."
  type        = string
}

variable "alb_security_group_id" {
  description = "Security group of the load balancer in front of the application."
  type        = string
}

variable "egress_cidr" {
  description = "Destination range for outbound HTTPS."
  type        = string
}
