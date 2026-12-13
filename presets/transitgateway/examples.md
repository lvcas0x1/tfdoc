---
env: prod
service: transitgateway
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

# Transit Gateway 基本設計書（prod）

## 1. 概要

VPC 間とオンプレミスを結ぶハブとして、Transit Gateway「[example-prod hub](../../../main.tf#L2 "tf:overview.description")」を置く。
Amazon 側の ASN は[64512](../../../main.tf#L3 "tf:overview.amazon_side_asn")とし、DNS サポートは[有効](../../../main.tf#L7 "tf:overview.dns_support")にする。

経路は専用のルートテーブルで明示的に管理する。
デフォルトルートテーブルへの自動関連付けは[無効](../../../main.tf#L5 "tf:overview.default_route_table_association")、
自動伝播も[無効](../../../main.tf#L6 "tf:overview.default_route_table_propagation")にする。

アプリケーション VPC [vpc-0123456789abcdef0](../../../envs/prod.tfvars#L1 "tf:overview.attachment_vpc_id") をアタッチし、
アタッチメントの DNS サポートは[有効](../../../main.tf#L17 "tf:overview.attachment_dns_support")にする。
アタッチメント側でもデフォルトルートテーブルへの関連付けを[無効](../../../main.tf#L18 "tf:overview.attachment_default_association")、
伝播を[無効](../../../main.tf#L19 "tf:overview.attachment_default_propagation")にし、専用のルートテーブルへ関連付けと伝播を行う。

オンプレミス向けの[192.168.0.0/16](../../../envs/prod.tfvars#L8 "tf:overview.route_destination")は、
VPN アタッチメントを作るまで[破棄](../../../main.tf#L39 "tf:overview.route_blackhole")する経路とする。

## 2. サービス選定

接続する VPC とオンプレミス拠点が増えても経路をハブで一元管理できるため、VPC ピアリングではなく Transit Gateway を使う。

## 3. SLA

AWS は Transit Gateway の SLA を[公開されている](https://aws.amazon.com/transit-gateway/sla/ "tf:sla.published")とおり定めている。
すべての Transit Gateway に[Single Transit Gateway](https://aws.amazon.com/transit-gateway/sla/ "tf:sla.commitment__single_transit_gateway")の
稼働率[99.9%](https://aws.amazon.com/transit-gateway/sla/ "tf:sla.uptime_percent__single_transit_gateway")が適用される。
複数 AZ に展開した Transit Gateway にはより高い稼働率の SLA もあるが、アタッチメントのサブネットの AZ は Terraform の設定から判定できないため、ここでは記載しない。

## 4. 可用性

アタッチメントのサブネットは AZ ごとに一つずつ、
[subnet-0aaaaaaaaaaaaaaa1 と subnet-0ccccccccccccccc1](../../../envs/prod.tfvars#L3 "tf:availability.attachment_subnet_ids")を指定する。
ある AZ のアタッチメントが停止しても、残りの AZ を通じて通信を続けられる。
アプライアンスモードは[無効](../../../main.tf#L16 "tf:availability.appliance_mode_support")とする。VPC 内に通信を検査するアプライアンスを置かないため。

## 5. 性能

VPN 接続の ECMP は[有効](../../../main.tf#L8 "tf:performance.vpn_ecmp_support")にし、複数の VPN トンネルで帯域を分散する。

## 6. 拡張性

VPC を追加するときは、アタッチメントと専用ルートテーブルへの関連付け・伝播を追加するだけで接続できる。

## 7. バックアップ・リストア

Transit Gateway は通信を中継するだけでデータを保持せず、構成は Terraform で再作成するため、バックアップの対象となる設定を持たない。

## 8. 移行性

既存の VPC ピアリングは、各 VPC をアタッチした後に経路を切り替えてから削除する。

## 9. セキュリティ

共有されたアタッチメントの自動承認は[無効](../../../main.tf#L4 "tf:security.auto_accept_shared_attachments")にし、他アカウントからの接続は個別に承認する。
VPC 間でのセキュリティグループ参照は[無効](../../../main.tf#L9 "tf:security.security_group_referencing_support")とし、通信は CIDR で制御する。
