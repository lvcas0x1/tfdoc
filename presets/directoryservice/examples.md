---
env: prod
service: directoryservice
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

# AWS Directory Service 基本設計書（prod）

## 1. 概要

本番の Windows ワークロードが共用するディレクトリ[corp.example.com](../../../main.tf#L2 "tf:overview.directory_name")（NetBIOS 名[CORP](../../../main.tf#L3 "tf:overview.short_name")）を置く。
説明は[Shared directory for prod Windows workloads](../../../main.tf#L4 "tf:overview.directory_description")とする。
種類は[MicrosoftAD](../../../main.tf#L6 "tf:overview.directory_type")（AWS Managed Microsoft AD）、エディションは[Enterprise](../../../main.tf#L7 "tf:overview.edition")とする。
オンプレミスのドメイン[onprem.example.local](../../../main.tf#L37 "tf:overview.forwarder_domain")の名前解決は、
条件付きフォワーダーで[10.10.0.10、10.10.0.11](../../../envs/prod.tfvars#L5 "tf:overview.forwarder_dns_ips")へ転送する。

## 2. サービス選定

ドメインコントローラーの運用を AWS に任せつつ、Active Directory 対応のアプリケーションと AWS サービスから同じディレクトリを使うため、AWS Managed Microsoft AD を選ぶ。

## 3. SLA

AWS は AWS Directory Service の SLA を[公開されている](https://aws.amazon.com/directoryservice/sla/ "tf:sla.published")。
約束は[Service Commitment](https://aws.amazon.com/directoryservice/sla/ "tf:sla.commitment")として、対象ディレクトリごとに月間稼働率[99.9%](https://aws.amazon.com/directoryservice/sla/ "tf:sla.uptime_percent")を定める。
月間稼働率は、ディレクトリのすべてのインスタンスで同じ種類のリクエストがすべて失敗した分（エラーミニッツ）から算出される。

## 4. 可用性

ドメインコントローラーは[2 台](../../../main.tf#L8 "tf:availability.domain_controllers")とし、
VPC [vpc-0123456789abcdef0](../../../envs/prod.tfvars#L1 "tf:availability.vpc")の異なる AZ のサブネット[subnet-0aaaaaaaaaaaaaaa1、subnet-0ccccccccccccccc1](../../../envs/prod.tfvars#L2 "tf:availability.subnets")に配置する。

マルチリージョンレプリケーションで[ap-northeast-3](../../../main.tf#L21 "tf:availability.replica_region")にもドメインコントローラーを[2 台](../../../main.tf#L22 "tf:availability.replica_domain_controllers")置く。
レプリカは VPC [vpc-0fedcba9876543210](../../../envs/prod.tfvars#L3 "tf:availability.replica_vpc")のサブネット[subnet-0bbbbbbbbbbbbbbb1、subnet-0ddddddddddddddd1](../../../envs/prod.tfvars#L4 "tf:availability.replica_subnets")に配置する。
一方のリージョンのドメインコントローラーがすべて停止しても、他方のリージョンのドメインコントローラーは稼働を続ける。

## 5. 性能

格納できるディレクトリオブジェクト数の目安はエディションで決まり、利用者がインスタンスサイズを設定する項目はない。
リクエストはドメインコントローラー間に分散される。

## 6. 拡張性

認証の負荷が増えたときは、ドメインコントローラーの台数を Terraform の設定で増やす。

## 7. バックアップ・リストア

AWS Managed Microsoft AD は AWS が日次の自動スナップショットを取得する。
大きな変更の前には手動スナップショットを取得し、障害時はスナップショットからディレクトリを復元する。

## 8. 移行性

オンプレミスの Active Directory とは信頼関係を結び、利用者とグループを段階的に移す。

## 9. セキュリティ

AWS アプリケーションへのシングルサインオンは[無効](../../../main.tf#L9 "tf:security.sso_enabled")とする。
Directory Service Data API によるディレクトリデータへのアクセスも[無効](../../../main.tf#L10 "tf:security.directory_data_access")とする。
ドメインコントローラーのセキュリティイベントログは CloudWatch Logs のロググループ[/aws/directoryservice/corp](../../../main.tf#L32 "tf:security.log_group")へ転送する。
ログ転送はリージョン単位の機能のため、レプリカのリージョンでは別途設定する。
管理者パスワードは Terraform の変数で適用時に渡し、リポジトリには保存しない。
