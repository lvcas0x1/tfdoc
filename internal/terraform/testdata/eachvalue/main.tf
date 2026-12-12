variable "clusters" {
  type = map(object({
    retention = number
  }))
}

locals {
  b = local.a
  a = "${var.prefix}-x"
}

variable "prefix" {
  type    = string
  default = "demo"
}

module "c" {
  source    = "./mod"
  for_each  = var.clusters
  retention = each.value.retention
  label     = local.b
}

resource "aws_s3_bucket" "fn" {
  bucket = upper("abc")
  tags   = { name = timestamp() }
}

resource "aws_s3_bucket" "nested" {
  bucket = local.missing_cycle
}

locals {
  missing_cycle = local.cycle_b
  cycle_b       = local.missing_cycle
}
