variable "blocked_cidrs" {
  type        = list(string)
  description = "Source CIDR blocks to block."
}

variable "alb_arn" {
  type        = string
  description = "Application Load Balancer to protect."
}

variable "log_group_arn" {
  type        = string
  description = "CloudWatch Logs log group for WAF logs (name must start with aws-waf-logs-)."
}
