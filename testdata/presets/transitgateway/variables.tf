variable "region" {
  type    = string
  default = "ap-northeast-1"
}

variable "app_vpc_id" {
  description = "ID of the application VPC to attach."
  type        = string
}

variable "app_subnet_ids" {
  description = "Attachment subnets of the application VPC, one per AZ."
  type        = list(string)
}

variable "onprem_cidr" {
  description = "On-premises CIDR that must not be routed through the application VPC."
  type        = string
}
