ami_id = "ami-0123456789abcdef0"

app_placements = {
  a = { availability_zone = "ap-northeast-1a", subnet_id = "subnet-0aaaaaaaaaaaaaaa1" }
  c = { availability_zone = "ap-northeast-1c", subnet_id = "subnet-0ccccccccccccccc1" }
}

batch_subnet_ids      = ["subnet-0aaaaaaaaaaaaaaa2", "subnet-0ccccccccccccccc2"]
security_group_ids    = ["sg-0123456789abcdef0"]
instance_profile_name = "example-prod-app"
kms_key_arn           = "arn:aws:kms:ap-northeast-1:111122223333:key/00000000-0000-0000-0000-000000000000"
