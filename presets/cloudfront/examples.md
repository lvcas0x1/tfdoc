---
env: prod
service: cloudfront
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

# CloudFront 基本設計書（prod）

## 1. 概要

静的サイト用のディストリビューション（[example-prod static site](../../../main.tf#L10 "tf:overview.comment")）を置き、状態は[有効](../../../main.tf#L9 "tf:overview.enabled")とする。
代替ドメイン名は[www.example.com](../../../envs/prod.tfvars#L1 "tf:overview.aliases")、ルートへのリクエストには[index.html](../../../main.tf#L12 "tf:overview.default_root_object")を返す。
オリジンは主系の[primary](../../../main.tf#L19 "tf:overview.origin_id__origin0")（[example-prod-static.s3.ap-northeast-1.amazonaws.com](../../../envs/prod.tfvars#L2 "tf:overview.origin_domain__origin0")）と、
副系の[secondary](../../../main.tf#L25 "tf:overview.origin_id__origin1")（[example-prod-static-dr.s3.ap-northeast-3.amazonaws.com](../../../envs/prod.tfvars#L3 "tf:overview.origin_domain__origin1")）の二つとし、
既定のキャッシュ動作はオリジングループ[static-failover](../../../main.tf#L48 "tf:overview.default_target_origin")へ転送する。

## 2. サービス選定

国内の利用者へ静的コンテンツを低遅延で配信し、オリジンの S3 バケットを直接公開しないため、CloudFront を選ぶ。

## 3. SLA

AWS は CloudFront の SLA を[公開されている](https://aws.amazon.com/cloudfront/sla/ "tf:sla.published")。
約束は[Service Commitment](https://aws.amazon.com/cloudfront/sla/ "tf:sla.commitment")として、月間稼働率[99.9%](https://aws.amazon.com/cloudfront/sla/ "tf:sla.uptime_percent")を定める。
月間稼働率は、請求期間中の五分ごとのエラー率（CloudFront が返した内部サーバーエラーの割合）の平均から算出される。

## 4. 可用性

オリジングループ[static-failover](../../../main.tf#L32 "tf:availability.origin_group_id")を構成し、
主系[primary](../../../main.tf#L39 "tf:availability.origin_group_member__member0")が[500、502、503、504](../../../main.tf#L35 "tf:availability.failover_status_codes")を返したときは
副系[secondary](../../../main.tf#L43 "tf:availability.origin_group_member__member1")へフェイルオーバーする。
副系のバケットは別リージョンに置き、主系リージョンの障害時も配信を続ける。

## 5. 性能

料金クラスは[PriceClass_200](../../../main.tf#L13 "tf:performance.price_class")とし、日本を含むエッジロケーションから配信する。
HTTP バージョンは[http2and3](../../../main.tf#L14 "tf:performance.http_version")、IPv6 は[有効](../../../main.tf#L15 "tf:performance.ipv6_enabled")とする。
キャッシュポリシーはマネージドポリシー CachingOptimized（[658327ea-f89d-4fab-a63d-7e88639e58f6](../../../envs/prod.tfvars#L5 "tf:performance.cache_policy_id")）を使い、圧縮は[有効](../../../main.tf#L53 "tf:performance.compress")にする。
受け付けるメソッドは[GET、HEAD](../../../main.tf#L50 "tf:performance.allowed_methods")、キャッシュするメソッドは[GET、HEAD](../../../main.tf#L51 "tf:performance.cached_methods")に限る。

## 6. 拡張性

CloudFront はリクエスト量に応じて AWS がエッジの処理能力を拡張するため、容量の設定は持たない。

## 7. バックアップ・リストア

配信設定のみを持ちコンテンツはオリジン側に保持するため、CloudFront 自体にバックアップ対象のデータがない。
配信設定は Terraform のコードで復元する。

## 8. 移行性

既存のウェブサーバーで配信しているコンテンツを S3 バケットへ移し、DNS の切り替えで CloudFront へ移行する。

## 9. セキュリティ

ビューワーとの通信は[redirect-to-https](../../../main.tf#L49 "tf:security.viewer_protocol_policy")で HTTPS に限り、
最小 TLS バージョンはセキュリティポリシー[TLSv1.2_2021](../../../main.tf#L66 "tf:security.minimum_protocol_version")とする。
証明書は ACM の[arn:aws:acm:us-east-1:111122223333:certificate/00000000-0000-0000-0000-000000000000](../../../envs/prod.tfvars#L6 "tf:security.acm_certificate")を[sni-only](../../../main.tf#L65 "tf:security.ssl_support_method")で使う。
AWS WAF の[arn:aws:wafv2:us-east-1:111122223333:global/webacl/example-prod-edge/00000000-0000-0000-0000-000000000000](../../../envs/prod.tfvars#L7 "tf:security.web_acl")を関連付ける。
国別の制限は[whitelist](../../../main.tf#L58 "tf:security.geo_restriction_type")とし、[JP](../../../main.tf#L59 "tf:security.geo_restriction_locations")からのアクセスのみ許可する。

オリジンへのアクセスはオリジンアクセスコントロール[example-prod-static](../../../main.tf#L2 "tf:security.oac_name")で認証し、
主系は[OAC](../../../main.tf#L21 "tf:security.origin_access_control__origin0")、副系も[OAC](../../../main.tf#L27 "tf:security.origin_access_control__origin1")を使う。
対象オリジンの種類は[s3](../../../main.tf#L3 "tf:security.oac_origin_type")、署名は[always](../../../main.tf#L4 "tf:security.oac_signing_behavior")で[sigv4](../../../main.tf#L5 "tf:security.oac_signing_protocol")を使う。
バケットポリシーで CloudFront からのアクセスのみを許可し、バケットを直接公開しない。
