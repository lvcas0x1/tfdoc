---
env: prod
service: athena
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

# Athena 基本設計書（prod）

## 1. 概要

S3 上のログを分析するため、ワークグループ[example-prod-analytics](../../../main.tf#L2 "tf:overview.workgroup_name")を置き、状態を[有効](../../../main.tf#L3 "tf:overview.workgroup_state")にする。
エンジンは[Athena engine version 3](../../../main.tf#L11 "tf:overview.engine_version")を使う。
クエリ結果は[s3://example-prod-athena-results/results/](../../../main.tf#L15 "tf:overview.result_output_location")に保存する。
分析用のデータベースとして[example_prod_logs](../../../main.tf#L30 "tf:overview.database_name")を作成する。

## 2. サービス選定

サーバーを管理せずに S3 上のデータを SQL で分析し、スキャン量に応じた課金で費用を抑えるため、Athena を選ぶ。

## 3. SLA

AWS は Athena の SLA を[公開されている](https://aws.amazon.com/athena/sla/ "tf:sla.published")とおり定めている。
[Athena SLA](https://aws.amazon.com/athena/sla/ "tf:sla.commitment")としてリージョンごとに月間稼働率[99.9%](https://aws.amazon.com/athena/sla/ "tf:sla.uptime_percent")を約束する。

## 4. 可用性

Athena はリージョン単位のマネージドサービスであり、利用者が冗長化を構成する設定は持たない。
クエリが失敗した場合は、アプリケーション側で再実行する。

## 5. 性能

一つのクエリがスキャンできるデータ量の上限を[107374182400 バイト](../../../envs/prod.tfvars#L5 "tf:performance.bytes_scanned_cutoff_per_query")とし、想定外の大量スキャンを止める。
CloudWatch メトリクスの発行を[有効](../../../main.tf#L7 "tf:performance.cloudwatch_metrics_enabled")にし、クエリの実行時間とスキャン量を監視する。

## 6. 拡張性

Athena はサーバーレスでありクエリ量に応じて AWS が処理能力を割り当てるため、拡張性に関わる設定を持たない。

## 7. バックアップ・リストア

Athena 自体はデータを保持せず、データとクエリ結果は S3、テーブル定義は AWS Glue Data Catalog に保存されるため、それぞれの設計で扱う。

## 8. 移行性

既存のオンプレミスのログ分析基盤で使っていたクエリを、Athena の SQL に書き換えて移す。

## 9. セキュリティ

ワークグループの設定によるクライアント側設定の上書きを[有効](../../../main.tf#L6 "tf:security.enforce_workgroup_configuration")にし、利用者が暗号化設定を変えられないようにする。
クエリ結果は[SSE_KMS](../../../main.tf#L18 "tf:security.result_encryption_option")で暗号化し、
キーは[arn:aws:kms:ap-northeast-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab](../../../envs/prod.tfvars#L4 "tf:security.result_kms_key")を使う。
結果オブジェクトの ACL は[BUCKET_OWNER_FULL_CONTROL](../../../main.tf#L23 "tf:security.result_s3_acl_option")とする。
データベース作成時のクエリ結果も[SSE_KMS](../../../main.tf#L34 "tf:security.database_encryption_option")で暗号化し、
キーは[arn:aws:kms:ap-northeast-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab](../../../envs/prod.tfvars#L4 "tf:security.database_kms_key")を使う。

### 決定事項

#### ADR-athena-001: クエリ結果の暗号化方式

- status: accepted
- date: 2026-12-13
- decision: クエリ結果を[SSE_KMS](../../../main.tf#L18 "tf:security.result_encryption_option")で暗号化する
- reason: クエリ結果に含まれる個人情報へのアクセスを、キーポリシーで制御するため
