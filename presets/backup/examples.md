---
env: prod
service: backup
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
  rpo_hours: 24
---

# AWS Backup 基本設計書（prod）

## 1. 概要

本番環境のリソースを、バックアッププラン[example-prod-daily](../../../main.tf#L19 "tf:overview.plan_name")で
バックアップボールト[example-prod-vault](../../../main.tf#L6 "tf:overview.vault_name")に保存する。
対象はリソース割り当て[example-prod-tagged](../../../main.tf#L44 "tf:overview.selection_name")で選ぶ。

## 2. サービス選定

複数サービスのバックアップを一元的に計画、保持、監査するため、AWS Backup を選ぶ。

## 3. SLA

AWS は AWS Backup の SLA を[公開されている](https://aws.amazon.com/backup/sla/ "tf:sla.published")とおり定めている。
[AWS Backup SLA](https://aws.amazon.com/backup/sla/ "tf:sla.commitment")として月間稼働率[99.9%](https://aws.amazon.com/backup/sla/ "tf:sla.uptime_percent")を約束する。

## 4. 可用性

リージョン障害に備え、復旧ポイントを[arn:aws:backup:ap-northeast-3:111122223333:backup-vault:example-prod-dr-vault](../../../envs/prod.tfvars#L5 "tf:availability.copy_destination_vault")へコピーし、
コピー先でも[35 日](../../../envs/prod.tfvars#L6 "tf:availability.copy_delete_after")保持する。

## 5. 性能

AWS Backup はマネージドサービスであり、性能を調整する設定を持たない。

## 6. 拡張性

AWS Backup は保護対象の増加に応じて AWS が処理能力を拡張するため、拡張性に関わる設定を持たない。

## 7. バックアップ・リストア

バックアップルール[daily](../../../main.tf#L22 "tf:backup_restore.rule_name")は
[cron(0 18 * * ? *)](../../../main.tf#L24 "tf:backup_restore.schedule")（タイムゾーン[Asia/Tokyo](../../../main.tf#L25 "tf:backup_restore.schedule_timezone")）に実行する。
開始までの猶予は[60 分](../../../main.tf#L26 "tf:backup_restore.start_window")、完了までの上限は[360 分](../../../main.tf#L27 "tf:backup_restore.completion_window")とする。
復旧ポイントは[35 日](../../../envs/prod.tfvars#L6 "tf:backup_restore.delete_after")後に削除する。
対象はタグ[BackupPolicy](../../../main.tf#L50 "tf:backup_restore.selection_tag_key")の値が[daily](../../../main.tf#L51 "tf:backup_restore.selection_tag_value")のリソースとする。
目標復旧時点は[24 時間](#declared "decl:rpo_hours")とする。

### 決定事項

#### ADR-backup-001: 復旧ポイントの保持期間

- status: accepted
- date: 2026-12-13
- decision: 復旧ポイントを[35 日](../../../envs/prod.tfvars#L6 "tf:backup_restore.delete_after")保持する
- reason: 月次の締め処理で誤りが見つかった場合に、前月分まで遡って復元できるようにするため

## 8. 移行性

既存のスクリプトによるスナップショット取得を停止し、AWS Backup のプランへ切り替える。

## 9. セキュリティ

復旧ポイントは[arn:aws:kms:ap-northeast-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab](../../../envs/prod.tfvars#L3 "tf:security.kms_key")で暗号化する。
復旧ポイントが残るボールトの強制削除は[許可しない](../../../main.tf#L8 "tf:security.force_destroy")。
ボールトロックで保持期間を[7 日](../../../main.tf#L13 "tf:security.lock_min_retention_days")以上、
[365 日](../../../main.tf#L14 "tf:security.lock_max_retention_days")以下に制限し、
[3 日](../../../main.tf#L15 "tf:security.lock_changeable_for_days")の猶予期間の後は変更できなくする。
バックアップとリストアには[arn:aws:iam::111122223333:role/example-backup](../../../envs/prod.tfvars#L4 "tf:security.backup_role")を使う。
