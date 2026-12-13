aliases                 = ["www.example.com"]
primary_origin_domain   = "example-prod-static.s3.ap-northeast-1.amazonaws.com"
secondary_origin_domain = "example-prod-static-dr.s3.ap-northeast-3.amazonaws.com"
# Managed cache policy CachingOptimized
cache_policy_id     = "658327ea-f89d-4fab-a63d-7e88639e58f6"
acm_certificate_arn = "arn:aws:acm:us-east-1:111122223333:certificate/00000000-0000-0000-0000-000000000000"
web_acl_arn         = "arn:aws:wafv2:us-east-1:111122223333:global/webacl/example-prod-edge/00000000-0000-0000-0000-000000000000"
