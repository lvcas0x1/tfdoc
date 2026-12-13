---
env: prod
service: aurora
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
  rpo_minutes: 5
  rto_minutes: 30
---

# Aurora 基本設計書（prod）

## 1. 概要

業務アプリケーションのデータベースとして、Aurora クラスター[example-prod-app](../../../main.tf#L2 "tf:overview.cluster_identifier")を置く。
エンジンは[aurora-postgresql](../../../main.tf#L22 "tf:overview.engine")のバージョン[16.6](../../../main.tf#L23 "tf:overview.engine_version")とし、
クラスターパラメータグループのファミリーは[aurora-postgresql16](../../../main.tf#L12 "tf:overview.parameter_group_family")とする。
インスタンスは書き込み用の[example-prod-app-writer](../../../main.tf#L49 "tf:overview.instance_identifier__writer")と、
読み取り用の[example-prod-app-reader](../../../main.tf#L49 "tf:overview.instance_identifier__reader")で構成する。

## 2. サービス選定

リレーショナルデータベースの運用負荷を下げ、障害時の自動フェイルオーバーを得るため、Aurora PostgreSQL 互換エディションを選ぶ。

## 3. SLA

AWS は Aurora の SLA を[公開されている](https://aws.amazon.com/rds/aurora/sla/ "tf:sla.published")とおり定めている。
本クラスターはインスタンスを複数のアベイラビリティーゾーンに置くため、[Multi-AZ SLA](https://aws.amazon.com/rds/aurora/sla/ "tf:sla.commitment")が適用され、
月間稼働率[99.99%](https://aws.amazon.com/rds/aurora/sla/ "tf:sla.uptime_percent")を約束する。

## 4. 可用性

インスタンスは[ap-northeast-1a](../../../envs/prod.tfvars#L12 "tf:availability.instance_az__writer")と
[ap-northeast-1c](../../../envs/prod.tfvars#L13 "tf:availability.instance_az__reader")に分けて置き、
使用するアベイラビリティーゾーンは[2 つ](../../../envs/prod.tfvars#L13 "tf:availability.az_count")とする。
フェイルオーバーの優先度は、書き込み用を[0](../../../envs/prod.tfvars#L12 "tf:availability.promotion_tier__writer")、
読み取り用を[1](../../../envs/prod.tfvars#L13 "tf:availability.promotion_tier__reader")とする。
サブネットグループ[example-prod-app-db](../../../main.tf#L6 "tf:availability.subnet_group_name")には
[subnet-0a1b2c3d4e5f60001、subnet-0a1b2c3d4e5f60002、subnet-0a1b2c3d4e5f60003](../../../envs/prod.tfvars#L3 "tf:availability.subnet_ids")を含める。
メンテナンスウィンドウは[sun:18:30-sun:19:30](../../../main.tf#L34 "tf:availability.preferred_maintenance_window")（UTC）とする。

## 5. 性能

インスタンスクラスは書き込み用を[db.r7g.large](../../../envs/prod.tfvars#L8 "tf:performance.instance_class__writer")、
読み取り用もフェイルオーバー後に同じ性能を保つため[db.r7g.large](../../../envs/prod.tfvars#L8 "tf:performance.instance_class__reader")とする。
ストレージ構成は I/O 料金を固定化する[aurora-iopt1](../../../main.tf#L24 "tf:performance.storage_type")とする。
Performance Insights は書き込み用を[有効](../../../main.tf#L56 "tf:performance.performance_insights_enabled__writer")、
読み取り用も[有効](../../../main.tf#L56 "tf:performance.performance_insights_enabled__reader")にする。
拡張モニタリングの取得間隔は書き込み用を[60 秒](../../../main.tf#L57 "tf:performance.monitoring_interval__writer")、
読み取り用を[60 秒](../../../main.tf#L57 "tf:performance.monitoring_interval__reader")とする。

## 6. 拡張性

読み取り負荷の増加には、読み取り用インスタンスの追加とインスタンスクラスの変更で対応する。
ストレージはデータ量に応じて自動で拡張される。

## 7. バックアップ・リストア

自動バックアップの保持期間は[14 日](../../../envs/prod.tfvars#L9 "tf:backup_restore.backup_retention_period")とし、
バックアップウィンドウは[17:00-18:00](../../../main.tf#L33 "tf:backup_restore.preferred_backup_window")（UTC）とする。
クラスター削除時の最終スナップショットは[取得する](../../../main.tf#L36 "tf:backup_restore.skip_final_snapshot")。
削除保護は[有効](../../../main.tf#L38 "tf:backup_restore.deletion_protection")にする。
目標復旧時点は[5 分](#declared "decl:rpo_minutes")、目標復旧時間は[30 分](#declared "decl:rto_minutes")とする。

### 決定事項

#### ADR-aurora-001: 自動バックアップの保持期間

- status: accepted
- date: 2026-12-13
- decision: 自動バックアップを[14 日](../../../envs/prod.tfvars#L9 "tf:backup_restore.backup_retention_period")保持する
- reason: 障害の検知が遅れた場合でも、ポイントインタイムリカバリーで復旧できるようにするため

## 8. 移行性

既存のオンプレミスの PostgreSQL から、AWS Database Migration Service を使ってデータを移す。

## 9. セキュリティ

ストレージの暗号化を[有効](../../../main.tf#L40 "tf:security.storage_encrypted")にし、
キーは[arn:aws:kms:ap-northeast-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab](../../../envs/prod.tfvars#L5 "tf:security.kms_key")を使う。
マスターユーザーのパスワードは Secrets Manager での管理を[有効](../../../main.tf#L27 "tf:security.manage_master_user_password")にする。
IAM データベース認証を[有効](../../../main.tf#L42 "tf:security.iam_database_authentication")にする。
パラメータ[rds.force_ssl](../../../main.tf#L15 "tf:security.parameter_name")を[1](../../../main.tf#L16 "tf:security.parameter_value")にして、TLS 接続を必須とする。
インスタンスへのパブリックアクセスは、書き込み用を[許可しない](../../../main.tf#L59 "tf:security.publicly_accessible__writer")、
読み取り用も[許可しない](../../../main.tf#L59 "tf:security.publicly_accessible__reader")。
ログは[postgresql](../../../main.tf#L43 "tf:security.cloudwatch_logs_exports")を CloudWatch Logs に出力する。
