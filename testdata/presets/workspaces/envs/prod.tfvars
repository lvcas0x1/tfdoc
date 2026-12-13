region       = "ap-northeast-1"
directory_id = "d-9567000001"
subnet_ids   = ["subnet-0b1c2d3e4f5a60001", "subnet-0b1c2d3e4f5a60002"]

volume_kms_key_arn = "arn:aws:kms:ap-northeast-1:111122223333:key/5678efgh-56ef-78gh-90ij-567890abcdef"
bundle_id          = "wsb-example0001"

users = {
  tanaka = { compute_type = "STANDARD" }
  suzuki = { compute_type = "PERFORMANCE" }
}
