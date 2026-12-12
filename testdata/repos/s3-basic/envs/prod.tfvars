env = "prod"

buckets = {
  logs = { versioning = true }
  data = { versioning = true }
}

noncurrent_days      = 90
enable_replication   = true
replica_bucket_arn   = "arn:aws:s3:::example-prod-replica"
replication_role_arn = "arn:aws:iam::111122223333:role/example-s3-replication"
