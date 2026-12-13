variable "region" {
  type    = string
  default = "ap-northeast-1"
}

variable "vpc_cidr" {
  description = "IPv4 CIDR block of the VPC."
  type        = string
}

variable "subnets" {
  description = "Subnets keyed by logical name."
  type = map(object({
    cidr   = string
    az     = string
    public = bool
  }))
}

variable "nat_subnets" {
  description = "Public subnets that each hold a NAT gateway (one per AZ)."
  type        = set(string)
}

variable "flow_log_bucket_arn" {
  description = "ARN of the S3 bucket that receives VPC flow logs."
  type        = string
}
