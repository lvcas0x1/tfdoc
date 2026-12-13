env = "prod"

kms_key_arn     = "arn:aws:kms:ap-northeast-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab"
backup_role_arn = "arn:aws:iam::111122223333:role/example-backup"
dr_vault_arn    = "arn:aws:backup:ap-northeast-3:111122223333:backup-vault:example-prod-dr-vault"
retention_days  = 35
