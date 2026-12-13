variable "admin_password" {
  type        = string
  sensitive   = true
  description = "Password of the directory Admin user. Supply it at apply time; never commit it."
  default     = null
}

variable "vpc_id" {
  type        = string
  description = "VPC of the directory (managed by the vpc preset)."
}

variable "subnet_ids" {
  type        = list(string)
  description = "Two subnets in two different AZs for the domain controllers."
}

variable "dr_vpc_id" {
  type        = string
  description = "VPC in the replica Region."
}

variable "dr_subnet_ids" {
  type        = list(string)
  description = "Subnets in the replica Region."
}

variable "onprem_dns_ips" {
  type        = list(string)
  description = "DNS servers of the on-premises domain."
}
