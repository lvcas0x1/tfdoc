env = "prod"

subnet_ids         = ["subnet-0a1b2c3d4e5f60001", "subnet-0a1b2c3d4e5f60002"]
security_group_ids = ["sg-0a1b2c3d4e5f60002"]
kms_key_arn        = "arn:aws:kms:ap-northeast-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab"

node_type               = "cache.r7g.large"
availability_zones      = ["ap-northeast-1a", "ap-northeast-1c"]
snapshot_retention_days = 7
