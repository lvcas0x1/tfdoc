---
env: prod
service: waf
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

# AWS WAF 基本設計書（prod）

## 1. 概要

ウェブ ACL [example-prod-web](../../../main.tf#L10 "tf:overview.web_acl_name")（[Protects the prod web ALB](../../../main.tf#L11 "tf:overview.web_acl_description")）を置く。
スコープは[REGIONAL](../../../main.tf#L12 "tf:overview.web_acl_scope")とし、
本番のアプリケーションロードバランサー[arn:aws:elasticloadbalancing:ap-northeast-1:111122223333:loadbalancer/app/example-prod-web/0123456789abcdef](../../../envs/prod.tfvars#L2 "tf:overview.protected_resource")に関連付ける。

## 2. サービス選定

アプリケーションロードバランサーの前段で一般的なウェブ攻撃と過剰なリクエストを遮断するため、マネージドルールを使える AWS WAF を選ぶ。

## 3. SLA

AWS は AWS WAF の SLA を[公開されている](https://aws.amazon.com/waf/sla/ "tf:sla.published")。
約束は[Service Commitment](https://aws.amazon.com/waf/sla/ "tf:sla.commitment")として、リージョンごとの月間稼働率[99.95%](https://aws.amazon.com/waf/sla/ "tf:sla.uptime_percent")を定める。
この SLA の稼働率は、ホストサービス（CloudFront、Application Load Balancer、API Gateway）に関連付けたリクエストを対象とする。
本設計の保護対象はアプリケーションロードバランサーであり、この対象に含まれる。

## 4. 可用性

AWS WAF はリージョンのマネージドサービスとして AWS が冗長化して運用するため、利用者が冗長構成を設定する項目はない。
ウェブ ACL はロードバランサーと同じリージョンに置く。

## 5. 性能

検査はロードバランサーの処理の中で行われ、利用者が性能を設定する項目はない。

## 6. 拡張性

AWS WAF はリクエスト量に応じて AWS が処理能力を拡張する。
ルールの追加はウェブ ACL のキャパシティーユニットの上限内で行う。

## 7. バックアップ・リストア

ルールの設定のみを持ち、AWS WAF 自体にバックアップ対象のデータがない。
設定は Terraform のコードで復元する。

## 8. 移行性

既存のロードバランサーには、まずマネージドルールをカウントモードで適用して誤検知を確認し、その後ブロックへ切り替える。

## 9. セキュリティ

ルールに一致しないリクエストは許可し、次のルールを優先度の小さい順に評価する。

- [block-ip-set](../../../main.tf#L19 "tf:security.rule_name__rule0")（[優先度 0](../../../main.tf#L20 "tf:security.rule_priority__rule0")）: IP セット[参照](../../../main.tf#L28 "tf:security.ip_set_reference")に一致する送信元をブロックする。
- [aws-common](../../../main.tf#L40 "tf:security.rule_name__rule1")（[優先度 1](../../../main.tf#L41 "tf:security.rule_priority__rule1")）: [AWS](../../../main.tf#L50 "tf:security.managed_rule_vendor")のマネージドルールグループ[AWSManagedRulesCommonRuleSet](../../../main.tf#L49 "tf:security.managed_rule_group")を、ルールグループ内のアクションのまま適用する。
- [rate-limit](../../../main.tf#L62 "tf:security.rule_name__rule2")（[優先度 2](../../../main.tf#L63 "tf:security.rule_priority__rule2")）: 集計キー[IP](../../../main.tf#L72 "tf:security.rate_aggregate_key")ごとに、[300 秒](../../../main.tf#L73 "tf:security.rate_window")間で[2000 リクエスト](../../../main.tf#L71 "tf:security.rate_limit")を超えた送信元をブロックする。

ブロック対象の IP セット[example-prod-blocked](../../../main.tf#L2 "tf:security.ip_set_name")（[Sources blocked by the security team](../../../main.tf#L3 "tf:security.ip_set_description")）は、
スコープ[REGIONAL](../../../main.tf#L4 "tf:security.ip_set_scope")、アドレス種別[IPV4](../../../main.tf#L5 "tf:security.ip_set_version")で、[198.51.100.0/24](../../../envs/prod.tfvars#L1 "tf:security.ip_set_addresses")を登録する。

CloudWatch メトリクスは[有効](../../../main.tf#L85 "tf:security.cloudwatch_metrics_enabled")とし、メトリクス名は[example-prod-web](../../../main.tf#L86 "tf:security.metric_name")とする。
サンプルリクエストの保存も[有効](../../../main.tf#L87 "tf:security.sampled_requests_enabled")にする。
ログは CloudWatch Logs の[arn:aws:logs:ap-northeast-1:111122223333:log-group:aws-waf-logs-example-prod-web](../../../main.tf#L98 "tf:security.log_destinations")へ出力する。
