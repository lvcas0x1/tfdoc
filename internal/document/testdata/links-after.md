---
env: prod
service: s3
chapters: {backup_restore: accepted}
---

# S3 (prod)

## 7. バックアップ・リストア

旧バージョンは[90 日間](../../../envs/prod.tfvars#L10 "tf:backup_restore.noncurrent_days")保持する。
暗号化キーは [**KMS** `キー`](<../../../modules/s3-bucket/main.tf#L26> "tf:security.kms_key") を使う。
SLA は [99.9%](https://aws.amazon.com/s3/sla/ "tf:sla.uptime_percent") である。
RPO は [5 分](#declared "decl:rpo_minutes") とする。
普通のリンク [AWS](https://aws.amazon.com/) は対象外。参照リンク [参照][ref] も対象外。

[ref]: https://example.com/ "tf:backup_restore.noncurrent_days"
