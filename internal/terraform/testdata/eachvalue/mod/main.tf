variable "retention" {
  type = number
}

variable "label" {
  type = string
}

resource "aws_rds_cluster" "this" {
  backup_retention_period = var.retention
  cluster_identifier      = var.label
}
