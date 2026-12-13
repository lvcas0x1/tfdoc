variable "ami_id" {
  type        = string
  description = "AMI of the application servers."
}

variable "app_placements" {
  type = map(object({
    availability_zone = string
    subnet_id         = string
  }))
  description = "One application server per entry: its Availability Zone and a subnet in that zone (subnets are managed by the vpc preset)."
}

variable "batch_subnet_ids" {
  type        = list(string)
  description = "Subnets of the batch Auto Scaling group."
}

variable "security_group_ids" {
  type        = list(string)
  description = "Security groups of the servers (managed by the securitygroup preset)."
}

variable "instance_profile_name" {
  type        = string
  description = "IAM instance profile of the servers (managed by the iam preset)."
}

variable "kms_key_arn" {
  type        = string
  description = "KMS key for EBS encryption."
}
