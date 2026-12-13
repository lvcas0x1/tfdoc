---
env: prod
service: glue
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

# AWS Glue 基本設計書（prod）

## 1. 概要

売上データの ETL 基盤として、Data Catalog のデータベース[example_prod_sales](../../../main.tf#L27 "tf:overview.database_name")
（場所は[s3://example-prod-sales-data/curated/](../../../main.tf#L28 "tf:overview.database_location")）を置く。
クローラー[example-prod-sales-raw](../../../main.tf#L32 "tf:overview.crawler_name")が
[s3://example-prod-sales-data/raw/](../../../main.tf#L39 "tf:overview.crawler_s3_target")を
[cron(0 15 * * ? *)](../../../main.tf#L35 "tf:overview.crawler_schedule")（UTC）に走査し、テーブル定義を更新する。
ジョブ[example-prod-sales-curate](../../../main.tf#L53 "tf:overview.job_name")は種類[glueetl](../../../main.tf#L64 "tf:overview.job_command")、
Glue バージョン[5.0](../../../main.tf#L55 "tf:overview.glue_version")で、
スクリプト[s3://example-prod-glue-scripts/jobs/curate_sales.py](../../../main.tf#L65 "tf:overview.script_location")を実行する。

## 2. サービス選定

サーバーを管理せずに Spark ベースの ETL とメタデータ管理を一つのサービスで行うため、AWS Glue を選ぶ。

## 3. SLA

AWS は AWS Glue の SLA を[公開されている](https://aws.amazon.com/glue/sla/ "tf:sla.published")とおり定めている。
[AWS Glue SLA](https://aws.amazon.com/glue/sla/ "tf:sla.commitment")としてリージョンごとに月間稼働率[99.9%](https://aws.amazon.com/glue/sla/ "tf:sla.uptime_percent")を約束する。

## 4. 可用性

ジョブが失敗した場合は[1 回](../../../main.tf#L59 "tf:availability.max_retries")まで自動で再実行する。
再実行でも失敗した場合は、原因を取り除いた後に手動で再実行する。

## 5. 性能

ワーカータイプは[G.1X](../../../main.tf#L56 "tf:performance.worker_type")、実行クラスは[STANDARD](../../../main.tf#L60 "tf:performance.execution_class")とする。
ジョブのタイムアウトは[120 分](../../../main.tf#L58 "tf:performance.timeout")とする。
クローラーは[CRAWL_NEW_FOLDERS_ONLY](../../../main.tf#L43 "tf:performance.recrawl_behavior")とし、追加されたフォルダーだけを走査して実行時間を抑える。

## 6. 拡張性

ジョブのワーカー数は[10 台](../../../envs/prod.tfvars#L7 "tf:scalability.number_of_workers")とし、データ量の増加に応じて見直す。
同時実行数は[1 件](../../../main.tf#L69 "tf:scalability.max_concurrent_runs")に制限し、同じデータへの重複書き込みを防ぐ。

## 7. バックアップ・リストア

クローラーがスキーマの変更を検知した場合は[LOG](../../../main.tf#L47 "tf:backup_restore.schema_update_behavior")とし、
オブジェクトの削除を検知した場合も[LOG](../../../main.tf#L48 "tf:backup_restore.schema_delete_behavior")としてテーブル定義を変更しない。
データ本体は S3 に保存されるため、S3 の設計でバックアップを扱う。

## 8. 移行性

既存のオンプレミスの ETL バッチを、AWS Glue のジョブに書き換えて段階的に移す。

## 9. セキュリティ

セキュリティ設定[example-prod-glue](../../../main.tf#L6 "tf:security.security_configuration_name")をクローラーとジョブに適用する。
S3 への出力は[SSE-KMS](../../../main.tf#L10 "tf:security.s3_encryption_mode")で暗号化し、
キーは[arn:aws:kms:ap-northeast-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab](../../../envs/prod.tfvars#L5 "tf:security.s3_kms_key")を使う。
CloudWatch Logs も[SSE-KMS](../../../main.tf#L15 "tf:security.cloudwatch_encryption_mode")で暗号化し、
キーは[arn:aws:kms:ap-northeast-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab](../../../envs/prod.tfvars#L5 "tf:security.cloudwatch_kms_key")を使う。
ジョブブックマークは[CSE-KMS](../../../main.tf#L20 "tf:security.job_bookmarks_encryption_mode")で暗号化し、
キーは[arn:aws:kms:ap-northeast-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab](../../../envs/prod.tfvars#L5 "tf:security.job_bookmarks_kms_key")を使う。
クローラーは[arn:aws:iam::111122223333:role/example-glue](../../../envs/prod.tfvars#L6 "tf:security.crawler_role")、
ジョブは[arn:aws:iam::111122223333:role/example-glue](../../../envs/prod.tfvars#L6 "tf:security.job_role")のロールで実行する。

### 決定事項

#### ADR-glue-001: S3 出力の暗号化方式

- status: accepted
- date: 2026-12-13
- decision: S3 への出力を[SSE-KMS](../../../main.tf#L10 "tf:security.s3_encryption_mode")で暗号化する
- reason: 売上データへのアクセスを、キーポリシーで制御するため
