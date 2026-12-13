env               = "prod"
region            = "ap-northeast-1"
aws_account_id    = "111122223333"
openshift_version = "4.20.8"

private_subnet_ids = ["subnet-0a1b2c3d4e5f60001", "subnet-0a1b2c3d4e5f60002", "subnet-0a1b2c3d4e5f60003"]
availability_zones = ["ap-northeast-1a", "ap-northeast-1c", "ap-northeast-1d"]

installer_role_arn   = "arn:aws:iam::111122223333:role/example-prod-HCP-ROSA-Installer-Role"
support_role_arn     = "arn:aws:iam::111122223333:role/example-prod-HCP-ROSA-Support-Role"
worker_role_arn      = "arn:aws:iam::111122223333:role/example-prod-HCP-ROSA-Worker-Role"
operator_role_prefix = "example-prod"
etcd_kms_key_arn     = "arn:aws:kms:ap-northeast-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab"

worker_replicas     = 3
batch_pool_replicas = 2
