---
env: prod
service: vpc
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

# VPC 基本設計書（prod）

## 1. 概要

本番環境のネットワークとして、CIDR [10.10.0.0/16](../../../envs/prod.tfvars#L1 "tf:overview.vpc_cidr_block") の VPC を置く。
DNS 解決は[有効](../../../main.tf#L3 "tf:overview.dns_support")、DNS ホスト名も[有効](../../../main.tf#L4 "tf:overview.dns_hostnames")にし、
インスタンスのテナンシーは[共有](../../../main.tf#L5 "tf:overview.instance_tenancy")とする。

サブネットは次のとおり分ける。

| 用途 | CIDR |
|---|---|
| パブリック（AZ-a） | [10.10.0.0/24](../../../envs/prod.tfvars#L4 "tf:overview.subnet_cidr_block__public_a") |
| パブリック（AZ-c） | [10.10.1.0/24](../../../envs/prod.tfvars#L5 "tf:overview.subnet_cidr_block__public_c") |
| プライベート（AZ-a） | [10.10.10.0/24](../../../envs/prod.tfvars#L6 "tf:overview.subnet_cidr_block__private_a") |
| プライベート（AZ-c） | [10.10.11.0/24](../../../envs/prod.tfvars#L7 "tf:overview.subnet_cidr_block__private_c") |

インターネットへの出口として、インターネットゲートウェイと NAT ゲートウェイを置く。
NAT ゲートウェイの Elastic IP は[vpc](../../../main.tf#L24 "tf:overview.eip_domain__public_a")ドメイン（AZ-a）と
[vpc](../../../main.tf#L24 "tf:overview.eip_domain__public_c")ドメイン（AZ-c）で確保する。

## 2. サービス選定

AWS 上のワークロードを閉じたネットワークに置き、通信経路を制御するため、Amazon VPC を使う。

## 3. SLA

AWS は Amazon VPC そのものの SLA を定めていないが、NAT ゲートウェイの SLA は[公開されている](https://aws.amazon.com/vpc/sla/ "tf:sla.published")。
本構成は NAT ゲートウェイを持つため、[NAT Gateway](https://aws.amazon.com/vpc/sla/ "tf:sla.commitment__nat_gateway")の月間稼働率[99.9%](https://aws.amazon.com/vpc/sla/ "tf:sla.uptime_percent__nat_gateway")が適用される。

## 4. 可用性

サブネットは[2 つの AZ](../../../envs/prod.tfvars#L6 "tf:availability.az_count")に分散する。

| サブネット | AZ |
|---|---|
| パブリック（AZ-a） | [ap-northeast-1a](../../../envs/prod.tfvars#L4 "tf:availability.subnet_az__public_a") |
| パブリック（AZ-c） | [ap-northeast-1c](../../../envs/prod.tfvars#L5 "tf:availability.subnet_az__public_c") |
| プライベート（AZ-a） | [ap-northeast-1a](../../../envs/prod.tfvars#L6 "tf:availability.subnet_az__private_a") |
| プライベート（AZ-c） | [ap-northeast-1c](../../../envs/prod.tfvars#L7 "tf:availability.subnet_az__private_c") |

NAT ゲートウェイは AZ ごとに置き、合計[2 台](../../../main.tf#L32 "tf:availability.nat_gateway_count")とする。
どちらも[ゾーン](../../../main.tf#L31 "tf:availability.nat_gateway_availability_mode__public_a")型（AZ-a）、
[ゾーン](../../../main.tf#L31 "tf:availability.nat_gateway_availability_mode__public_c")型（AZ-c）の
[パブリック](../../../main.tf#L32 "tf:availability.nat_gateway_connectivity__public_a")（AZ-a）、
[パブリック](../../../main.tf#L32 "tf:availability.nat_gateway_connectivity__public_c")（AZ-c）NAT ゲートウェイであり、
片方の AZ が停止しても、もう一方の AZ のプライベートサブネットはインターネットへ出られる。

## 5. 性能

NAT ゲートウェイは通信量に応じて AWS が帯域を自動で拡張するため、性能のための設定は持たない。

## 6. 拡張性

VPC の CIDR には未割り当ての範囲を残し、サブネットの追加に備える。

## 7. バックアップ・リストア

VPC はデータを保持せず、構成は Terraform で再作成するため、バックアップの対象となる設定を持たない。

## 8. 移行性

既存のネットワークとの接続は別途 Transit Gateway で行い、本 VPC は新規に構築する。

## 9. セキュリティ

サブネットでのパブリック IP の自動割り当ては、すべて無効にする。

| サブネット | パブリック IP の自動割り当て |
|---|---|
| パブリック（AZ-a） | [無効](../../../main.tf#L14 "tf:security.map_public_ip_on_launch__public_a") |
| パブリック（AZ-c） | [無効](../../../main.tf#L14 "tf:security.map_public_ip_on_launch__public_c") |
| プライベート（AZ-a） | [無効](../../../main.tf#L14 "tf:security.map_public_ip_on_launch__private_a") |
| プライベート（AZ-c） | [無効](../../../main.tf#L14 "tf:security.map_public_ip_on_launch__private_c") |

VPC フローログで[すべての通信](../../../main.tf#L39 "tf:security.flow_log_traffic_type")を記録し、
[s3](../../../main.tf#L40 "tf:security.flow_log_destination_type")型の宛先
[arn:aws:s3:::example-prod-vpc-flow-logs](../../../envs/prod.tfvars#L12 "tf:security.flow_log_destination")へ
[60 秒](../../../main.tf#L42 "tf:security.flow_log_aggregation_interval")間隔で集約して送る。
