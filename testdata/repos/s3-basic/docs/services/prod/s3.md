---
env: prod
service: s3
chapters:
  overview: accepted
  service_selection: draft
  sla: accepted
  availability: accepted
  performance: accepted
  scalability: accepted
  backup_restore: accepted
  migration: draft
  security: accepted
declared:
  rpo_minutes: 15
---

# S3 基本設計書（prod）

## 1. 概要

ログ用の[example-prod-logs](../../../main.tf#L9 "tf:overview.bucket_name__logs")と、
データ用の[example-prod-data](../../../main.tf#L9 "tf:overview.bucket_name__data")を置く。

## 2. サービス選定

大量のオブジェクトを低コストで長期保管するため、S3 を選ぶ。

## 3. SLA

AWS は S3 の SLA を[公開されている](https://aws.amazon.com/s3/sla/ "tf:sla.published")とおり定めている。
通常のストレージクラスは[Standard classes](https://aws.amazon.com/s3/sla/ "tf:sla.commitment__standard_classes")として[99.9%](https://aws.amazon.com/s3/sla/ "tf:sla.uptime_percent__standard_classes")を約束する。
移行先の低頻度アクセス用クラスは[Infrequent access classes](https://aws.amazon.com/s3/sla/ "tf:sla.commitment__infrequent_access_classes")として[99.0%](https://aws.amazon.com/s3/sla/ "tf:sla.uptime_percent__infrequent_access_classes")を約束する。

## 4. 可用性

データ用バケットは[有効](../../../modules/s3-bucket/main.tf#L67 "tf:availability.replication_status__data")なレプリケーションで、
[arn:aws:s3:::example-prod-replica](../../../envs/prod.tfvars#L10 "tf:availability.replica_bucket__data")へ複製する。
削除マーカーの複製も[有効](../../../modules/s3-bucket/main.tf#L72 "tf:availability.delete_marker_replication__data")にする。
オブジェクトは[30 日](../../../variables.tf#L25 "tf:availability.transition_days__data")後に[STANDARD_IA](../../../modules/s3-bucket/main.tf#L40 "tf:availability.transition_storage_class__data")へ移す。

## 5. 性能

S3 はリクエスト量に応じて自動で処理能力を拡張するため、性能の設定は持たない。

## 6. 拡張性

保存容量に上限を設けず、利用量に応じて課金される。

## 7. バックアップ・リストア

バージョニングを[有効](../../../modules/s3-bucket/main.tf#L13 "tf:backup_restore.versioning_status__data")にし、
旧バージョンは[90 日間](../../../envs/prod.tfvars#L8 "tf:backup_restore.noncurrent_days__data")保持する。
ログ用バケットのバージョニングも[有効](../../../modules/s3-bucket/main.tf#L13 "tf:backup_restore.versioning_status__logs")にする。
目標復旧時点は[15 分](#declared "decl:rpo_minutes")とする。

### 決定事項

#### ADR-s3-001: 旧バージョンの保持期間

- status: accepted
- date: 2026-12-13
- decision: 旧バージョンを[90 日間](../../../envs/prod.tfvars#L8 "tf:backup_restore.noncurrent_days__data")保持する
- reason: 監査で過去の状態を参照するため

## 8. 移行性

既存のオンプレミスのファイルサーバーから、段階的にデータを移す。

## 9. セキュリティ

パブリックアクセスのブロックは、データ用を[有効](../../../modules/s3-bucket/main.tf#L53 "tf:security.block_public_acls__data")、
ログ用も[有効](../../../modules/s3-bucket/main.tf#L53 "tf:security.block_public_acls__logs")にする。
暗号化は[aws:kms](../../../modules/s3-bucket/main.tf#L22 "tf:security.sse_algorithm__data")で行い、
キーは[KMS キー](../../../modules/s3-bucket/main.tf#L23 "tf:security.kms_key__data")を使う。
