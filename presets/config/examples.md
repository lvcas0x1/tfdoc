---
env: prod
service: config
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

# AWS Config 基本設計書（prod）

## 1. 概要

AWS Config でアカウント内のリソース構成を記録し、構成変更の履歴とルール評価の結果を管理する。
構成レコーダー[prod-recorder](../../../main.tf#L2 "tf:overview.recorder_name")は、記録対象を[すべての対応リソース](../../../main.tf#L6 "tf:overview.all_supported")とし、
IAM などのグローバルリソースも[含める](../../../main.tf#L7 "tf:overview.include_global_resource_types")。

## 2. サービス選定

構成変更の履歴をマネージドサービスで継続的に記録し、監査とコンプライアンス評価の基盤とするため、AWS Config を選ぶ。

## 3. SLA

AWS は AWS Config の SLA を[公開されている](https://aws.amazon.com/config/sla/ "tf:sla.published")とおり定めている。
リージョンごとの月間稼働率として[Service Commitment](https://aws.amazon.com/config/sla/ "tf:sla.commitment")で[99.9%](https://aws.amazon.com/config/sla/ "tf:sla.uptime_percent")を約束する。

## 4. 可用性

構成レコーダーの記録を[有効](../../../main.tf#L31 "tf:availability.recorder_enabled")にし、記録を常時継続する。
構成変更の通知は SNS トピック[arn:aws:sns:ap-northeast-1:111122223333:example-prod-config](../../../envs/prod.tfvars#L6 "tf:availability.notification_topic")へ送り、記録の停止や配信失敗を検知する。

## 5. 性能

構成変更は[継続的](../../../main.tf#L11 "tf:performance.recording_frequency")に記録し、変更から記録までの遅延を抑える。
定期評価のルールは、ルート MFA の確認を[24 時間ごと](../../../envs/prod.tfvars#L12 "tf:performance.rule_execution_frequency__root_mfa")、
パスワードポリシーの確認を[24 時間ごと](../../../envs/prod.tfvars#L16 "tf:performance.rule_execution_frequency__iam_password_policy")に実行する。

## 6. 拡張性

マネージドサービスであり、容量や拡張に関わる設定を持たない。

## 7. バックアップ・リストア

構成履歴とスナップショットは S3 バケット[example-prod-config-history](../../../envs/prod.tfvars#L4 "tf:backup_restore.delivery_bucket")の
プレフィックス[config](../../../main.tf#L18 "tf:backup_restore.delivery_prefix")配下へ配信する。
構成スナップショットは[24 時間ごと](../../../main.tf#L23 "tf:backup_restore.snapshot_delivery_frequency")に配信する。
AWS Config 内の構成履歴は[2557 日](../../../envs/prod.tfvars#L7 "tf:backup_restore.retention_days")保持する。

### 決定事項

#### ADR-config-001: 構成履歴の保持期間

- status: accepted
- date: 2026-12-13
- decision: 構成履歴を設定可能な上限の[2557 日](../../../envs/prod.tfvars#L7 "tf:backup_restore.retention_days")保持する
- reason: 監査で長期間の構成変更を遡るため

## 8. 移行性

既存アカウントで手動有効化した AWS Config の設定を Terraform の管理下へ取り込み、記録を中断せずに移行する。

## 9. セキュリティ

構成レコーダーはサービスリンクロール[arn:aws:iam::111122223333:role/aws-service-role/config.amazonaws.com/AWSServiceRoleForConfig](../../../envs/prod.tfvars#L3 "tf:security.recorder_role")で動作する。
配信するオブジェクトは KMS キー[arn:aws:kms:ap-northeast-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab](../../../envs/prod.tfvars#L5 "tf:security.delivery_kms_key")で暗号化する。

### ルール

| ルール名 | 種別 | 識別子 |
|---|---|---|
| [prod-root_mfa](../../../main.tf#L43 "tf:security.rule_name__root_mfa") | [AWS マネージドルール](../../../main.tf#L47 "tf:security.rule_owner__root_mfa") | [ROOT_ACCOUNT_MFA_ENABLED](../../../envs/prod.tfvars#L11 "tf:security.rule_identifier__root_mfa") |
| [prod-iam_password_policy](../../../main.tf#L43 "tf:security.rule_name__iam_password_policy") | [AWS マネージドルール](../../../main.tf#L47 "tf:security.rule_owner__iam_password_policy") | [IAM_PASSWORD_POLICY](../../../envs/prod.tfvars#L15 "tf:security.rule_identifier__iam_password_policy") |
