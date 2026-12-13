locals {
  name = "example-${var.env}-session"
}

resource "aws_elasticache_subnet_group" "this" {
  name       = "${local.name}-cache"
  subnet_ids = var.subnet_ids
}

resource "aws_elasticache_replication_group" "this" {
  replication_group_id = local.name
  description          = "Session store"
  engine               = "valkey"
  engine_version       = "8.0"
  node_type            = var.node_type
  parameter_group_name = "default.valkey8"
  port                 = 6379
  subnet_group_name    = aws_elasticache_subnet_group.this.name
  security_group_ids   = var.security_group_ids

  cluster_mode                = "disabled"
  num_cache_clusters          = 2
  preferred_cache_cluster_azs = var.availability_zones
  multi_az_enabled            = true
  automatic_failover_enabled  = true
  maintenance_window          = "sun:18:30-sun:19:30"

  snapshot_retention_limit = var.snapshot_retention_days
  snapshot_window          = "16:00-17:00"

  at_rest_encryption_enabled = true
  transit_encryption_enabled = true
  kms_key_id                 = var.kms_key_arn
}
