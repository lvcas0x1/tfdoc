vpc_cidr = "10.10.0.0/16"

subnets = {
  public_a  = { cidr = "10.10.0.0/24", az = "ap-northeast-1a", public = true }
  public_c  = { cidr = "10.10.1.0/24", az = "ap-northeast-1c", public = true }
  private_a = { cidr = "10.10.10.0/24", az = "ap-northeast-1a", public = false }
  private_c = { cidr = "10.10.11.0/24", az = "ap-northeast-1c", public = false }
}

nat_subnets = ["public_a", "public_c"]

flow_log_bucket_arn = "arn:aws:s3:::example-prod-vpc-flow-logs"
