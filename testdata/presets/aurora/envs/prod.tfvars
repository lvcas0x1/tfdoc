env = "prod"

subnet_ids         = ["subnet-0a1b2c3d4e5f60001", "subnet-0a1b2c3d4e5f60002", "subnet-0a1b2c3d4e5f60003"]
security_group_ids = ["sg-0a1b2c3d4e5f60001"]
kms_key_arn        = "arn:aws:kms:ap-northeast-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab"
monitoring_role_arn = "arn:aws:iam::111122223333:role/example-rds-monitoring"

instance_class        = "db.r7g.large"
backup_retention_days = 14

instances = {
  writer = { az = "ap-northeast-1a", promotion_tier = 0 }
  reader = { az = "ap-northeast-1c", promotion_tier = 1 }
}
