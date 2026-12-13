env = "prod"

features = {
  s3      = "S3_DATA_EVENTS"
  malware = "EBS_MALWARE_PROTECTION"
  rds     = "RDS_LOGIN_EVENTS"
}

findings_bucket_arn  = "arn:aws:s3:::example-prod-guardduty-findings"
findings_kms_key_arn = "arn:aws:kms:ap-northeast-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab"
