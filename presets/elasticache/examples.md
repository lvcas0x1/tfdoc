---
env: prod
service: elasticache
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

# ElastiCache 基本設計書（prod）

## 1. 概要

アプリケーションのセッションストアとして、レプリケーショングループ[example-prod-session](../../../main.tf#L2 "tf:overview.replication_group_id")を置く。
エンジンは[valkey](../../../main.tf#L13 "tf:overview.engine")のバージョン[8.0](../../../main.tf#L14 "tf:overview.engine_version")とする。

## 2. サービス選定

ミリ秒未満の応答でセッション情報を共有するため、マネージドなインメモリキャッシュである ElastiCache for Valkey を選ぶ。

## 3. SLA

AWS は ElastiCache の SLA を[公開されている](https://aws.amazon.com/elasticache/sla/ "tf:sla.published")とおり定めている。
本構成はマルチ AZ と自動フェイルオーバーを有効にするため、[Multi-AZ ElastiCache SLA](https://aws.amazon.com/elasticache/sla/ "tf:sla.commitment")が適用され、
月間稼働率[99.99%](https://aws.amazon.com/elasticache/sla/ "tf:sla.uptime_percent")を約束する。

## 4. 可用性

マルチ AZ を[有効](../../../main.tf#L24 "tf:availability.multi_az_enabled")にし、
自動フェイルオーバーも[有効](../../../main.tf#L25 "tf:availability.automatic_failover_enabled")にする。
プライマリとレプリカの[2 ノード](../../../main.tf#L22 "tf:availability.num_cache_clusters")を
[ap-northeast-1a、ap-northeast-1c](../../../envs/prod.tfvars#L8 "tf:availability.preferred_azs")に分けて置く。
サブネットグループ[example-prod-session-cache](../../../main.tf#L6 "tf:availability.subnet_group_name")には
[subnet-0a1b2c3d4e5f60001、subnet-0a1b2c3d4e5f60002](../../../envs/prod.tfvars#L3 "tf:availability.subnet_ids")を含める。
メンテナンスウィンドウは[sun:18:30-sun:19:30](../../../main.tf#L26 "tf:availability.maintenance_window")（UTC）とする。

## 5. 性能

ノードタイプは[cache.r7g.large](../../../envs/prod.tfvars#L7 "tf:performance.node_type")とする。

## 6. 拡張性

クラスターモードは[無効](../../../main.tf#L21 "tf:scalability.cluster_mode")とし、単一シャードで運用する。
メモリが不足する場合はノードタイプを変更し、読み取りが増える場合はレプリカを追加する。

## 7. バックアップ・リストア

自動スナップショットは[7 日](../../../envs/prod.tfvars#L9 "tf:backup_restore.snapshot_retention_limit")保持し、
取得時間帯は[16:00-17:00](../../../main.tf#L29 "tf:backup_restore.snapshot_window")（UTC）とする。
セッション情報は失われても再ログインで再作成できるため、スナップショットからの復元は障害時の補助手段とする。

## 8. 移行性

既存のセッションは移行せず、切り替え時に利用者へ再ログインを求める。

## 9. セキュリティ

保存時の暗号化を[有効](../../../main.tf#L31 "tf:security.at_rest_encryption_enabled")にし、
キーは[arn:aws:kms:ap-northeast-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab](../../../envs/prod.tfvars#L5 "tf:security.kms_key")を使う。
転送時の暗号化も[有効](../../../main.tf#L32 "tf:security.transit_encryption_enabled")にする。

### 決定事項

#### ADR-elasticache-001: 転送時の暗号化

- status: accepted
- date: 2026-12-13
- decision: 転送時の暗号化を[有効](../../../main.tf#L32 "tf:security.transit_encryption_enabled")にする
- reason: セッション ID はネットワーク上で盗聴されると、なりすましに使われるため
