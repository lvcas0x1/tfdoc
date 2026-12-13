variable "region" {
  type    = string
  default = "ap-northeast-1"
}

variable "domain" {
  description = "Domain name of the public hosted zone."
  type        = string
}

variable "primary_alb" {
  description = "DNS name and hosted zone ID of the primary load balancer."
  type        = object({ dns_name = string, zone_id = string })
}

variable "secondary_alb" {
  description = "DNS name and hosted zone ID of the standby load balancer in the DR region."
  type        = object({ dns_name = string, zone_id = string })
}
