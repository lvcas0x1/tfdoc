env = "prod"

recorder_role_arn      = "arn:aws:iam::111122223333:role/aws-service-role/config.amazonaws.com/AWSServiceRoleForConfig"
delivery_bucket_name   = "example-prod-config-history"
delivery_kms_key_arn   = "arn:aws:kms:ap-northeast-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab"
notification_topic_arn = "arn:aws:sns:ap-northeast-1:111122223333:example-prod-config"
retention_days         = 2557

rules = {
  root_mfa = {
    identifier = "ROOT_ACCOUNT_MFA_ENABLED"
    frequency  = "TwentyFour_Hours"
  }
  iam_password_policy = {
    identifier = "IAM_PASSWORD_POLICY"
    frequency  = "TwentyFour_Hours"
  }
}
