---
env: prod
service: guardduty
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
---

# Amazon GuardDuty 基本設計書（prod）

## 1. 概要

Amazon GuardDuty でアカウント内の脅威を継続的に検出する。
ディテクターは[有効](../../../main.tf#L2 "tf:overview.detector_enabled")にし、次の保護機能を追加で有効化する。

| 保護機能 | 状態 |
|---|---|
| [S3_DATA_EVENTS](../../../envs/prod.tfvars#L4 "tf:overview.feature_name__s3") | [有効](../../../main.tf#L11 "tf:overview.feature_status__s3") |
| [EBS_MALWARE_PROTECTION](../../../envs/prod.tfvars#L5 "tf:overview.feature_name__malware") | [有効](../../../main.tf#L11 "tf:overview.feature_status__malware") |
| [RDS_LOGIN_EVENTS](../../../envs/prod.tfvars#L6 "tf:overview.feature_name__rds") | [有効](../../../main.tf#L11 "tf:overview.feature_status__rds") |

## 2. サービス選定

ログ収集基盤を自前で構築せずに脅威を検出するため、マネージドな脅威検出サービスである GuardDuty を選ぶ。

## 3. SLA

AWS は GuardDuty の SLA を[公開されている](https://aws.amazon.com/guardduty/sla/ "tf:sla.published")とおり定めている。
リージョンごとの月間稼働率として[Service Commitment](https://aws.amazon.com/guardduty/sla/ "tf:sla.commitment")で[99.9%](https://aws.amazon.com/guardduty/sla/ "tf:sla.uptime_percent")を約束する。

## 4. 可用性

リージョン単位のマネージドサービスであり、可用性に関わる設定を持たない。

## 5. 性能

既存の検出結果が更新されたときの通知は[15 分ごと](../../../main.tf#L3 "tf:performance.finding_publishing_frequency")に送り、継続中の脅威を早く把握する。

## 6. 拡張性

マネージドサービスであり、容量や拡張に関わる設定を持たない。

## 7. バックアップ・リストア

検出結果は[S3 バケット](../../../main.tf#L16 "tf:backup_restore.destination_type")
[arn:aws:s3:::example-prod-guardduty-findings](../../../envs/prod.tfvars#L9 "tf:backup_restore.findings_destination")へエクスポートし、長期保管する。

### 決定事項

#### ADR-guardduty-001: 検出結果のエクスポート

- status: accepted
- date: 2026-12-13
- decision: 検出結果を[arn:aws:s3:::example-prod-guardduty-findings](../../../envs/prod.tfvars#L9 "tf:backup_restore.findings_destination")へエクスポートする
- reason: 監査とインシデント調査のため、検出結果を長期保管する

## 8. 移行性

既存アカウントで有効化済みのディテクターを Terraform の管理下へ取り込み、検出を中断せずに移行する。

## 9. セキュリティ

エクスポートする検出結果は KMS キー[arn:aws:kms:ap-northeast-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab](../../../envs/prod.tfvars#L10 "tf:security.findings_kms_key")で暗号化する。

