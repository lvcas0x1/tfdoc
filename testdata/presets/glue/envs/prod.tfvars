env = "prod"

data_bucket       = "example-prod-sales-data"
scripts_bucket    = "example-prod-glue-scripts"
kms_key_arn       = "arn:aws:kms:ap-northeast-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab"
glue_role_arn     = "arn:aws:iam::111122223333:role/example-glue"
number_of_workers = 10
