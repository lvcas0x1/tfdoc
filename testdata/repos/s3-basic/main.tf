locals {
  name_prefix = "example-${var.env}"
}

module "bucket" {
  source   = "./modules/s3-bucket"
  for_each = var.buckets

  name                 = "${local.name_prefix}-${each.key}"
  versioning           = each.value.versioning
  noncurrent_days      = var.noncurrent_days
  transition_days      = var.transition_days
  enable_replication   = var.enable_replication
  replica_bucket_arn   = var.replica_bucket_arn
  replication_role_arn = var.replication_role_arn
}
