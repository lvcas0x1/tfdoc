variable "env" {
  type = string
}

variable "region" {
  type = string
}

variable "aws_account_id" {
  type = string
}

variable "openshift_version" {
  type = string
}

# Prerequisites owned by the vpc preset (aws_subnet), passed in as IDs.
variable "private_subnet_ids" {
  type = list(string)
}

variable "availability_zones" {
  type = list(string)
}

# Prerequisites owned by the iam preset (account and operator roles), passed in as ARNs.
variable "installer_role_arn" {
  type = string
}

variable "support_role_arn" {
  type = string
}

variable "worker_role_arn" {
  type = string
}

variable "operator_role_prefix" {
  type = string
}

variable "etcd_kms_key_arn" {
  type = string
}

variable "compute_machine_type" {
  type    = string
  default = "m6i.xlarge"
}

variable "worker_replicas" {
  type = number
}

variable "batch_pool_replicas" {
  type = number
}
