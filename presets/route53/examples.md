---
env: prod
service: route53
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

# Route 53 基本設計書（prod）

## 1. 概要

公開ドメイン[example.com](../../../envs/prod.tfvars#L1 "tf:overview.zone_name")のパブリックホストゾーン
（コメント：[example-prod public zone](../../../main.tf#L3 "tf:overview.zone_comment")）を置く。

| レコード名 | タイプ | 値・エイリアス先 |
|---|---|---|
| [www.example.com](../../../main.tf#L19 "tf:overview.record_name__www_primary") | [A](../../../main.tf#L20 "tf:overview.record_type__www_primary") | [example-prod-alb-123456789.ap-northeast-1.elb.amazonaws.com](../../../envs/prod.tfvars#L4 "tf:overview.alias_target__www_primary") |
| [www.example.com](../../../main.tf#L37 "tf:overview.record_name__www_secondary") | [A](../../../main.tf#L38 "tf:overview.record_type__www_secondary") | [example-dr-alb-987654321.ap-northeast-3.elb.amazonaws.com](../../../envs/prod.tfvars#L9 "tf:overview.alias_target__www_secondary") |
| [example.com](../../../envs/prod.tfvars#L1 "tf:overview.record_name__txt_verification") | [TXT](../../../main.tf#L55 "tf:overview.record_type__txt_verification") | [example-verification=abc123](../../../main.tf#L57 "tf:overview.record_values__txt_verification") |

## 2. サービス選定

AWS のロードバランサーをエイリアスで指定でき、ヘルスチェックに基づくフェイルオーバーを DNS で行えるため、Route 53 を権威 DNS として使う。

## 3. SLA

AWS は Route 53 の SLA を[公開されている](https://aws.amazon.com/route53/sla/ "tf:sla.published")とおり定めている。
各ホストゾーンには[Hosted Zone](https://aws.amazon.com/route53/sla/ "tf:sla.commitment")の月間稼働率[100%](https://aws.amazon.com/route53/sla/ "tf:sla.uptime_percent")が適用される。

## 4. 可用性

Web サイトのレコードはフェイルオーバールーティングで二重化する。

| レコード | 役割 | 識別子 | ターゲットのヘルス評価 |
|---|---|---|---|
| 本番リージョン | [プライマリ](../../../main.tf#L25 "tf:availability.failover_role__www_primary") | [primary](../../../main.tf#L21 "tf:availability.set_identifier__www_primary") | [有効](../../../main.tf#L31 "tf:availability.alias_evaluate_target_health__www_primary") |
| DR リージョン | [セカンダリ](../../../main.tf#L42 "tf:availability.failover_role__www_secondary") | [secondary](../../../main.tf#L39 "tf:availability.set_identifier__www_secondary") | [有効](../../../main.tf#L48 "tf:availability.alias_evaluate_target_health__www_secondary") |

プライマリのヘルスチェックは、[HTTPS](../../../main.tf#L8 "tf:availability.health_check_type")で
[example-prod-alb-123456789.ap-northeast-1.elb.amazonaws.com](../../../envs/prod.tfvars#L4 "tf:availability.health_check_fqdn")のポート
[443](../../../main.tf#L10 "tf:availability.health_check_port")、パス[/health](../../../main.tf#L11 "tf:availability.health_check_path")を
[30 秒](../../../main.tf#L12 "tf:availability.health_check_interval")間隔で確認し、
[3 回](../../../main.tf#L13 "tf:availability.health_check_failure_threshold")連続で失敗すると異常と判定する。
異常と判定されると、Route 53 はセカンダリのレコードを返す。

ホストゾーンの高速復旧は[無効](../../../main.tf#L4 "tf:availability.accelerated_recovery")とする。

## 5. 性能

検証用の TXT レコードの TTL は[300 秒](../../../main.tf#L56 "tf:performance.record_ttl__txt_verification")とする。
エイリアスレコードの TTL はエイリアス先の設定に従う。

## 6. 拡張性

Route 53 は問い合わせ量に応じて AWS が自動で拡張するため、拡張のための設定は持たない。

## 7. バックアップ・リストア

ホストゾーンとレコードは Terraform で管理し、Terraform から再作成するため、バックアップの対象となる設定を持たない。

## 8. 移行性

現行の DNS サービスからレコードを移し、TTL が切れた後にレジストラのネームサーバーを切り替える。

## 9. セキュリティ

ホストゾーンはパブリックであり、VPC には関連付けない。レコードの変更は Terraform の適用に限る。
