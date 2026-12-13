---
env: prod
service: securitygroup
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

# セキュリティグループ 基本設計書（prod）

## 1. 概要

アプリケーションサーバー用に、セキュリティグループ[example-prod-app](../../../main.tf#L2 "tf:overview.group_name")
（説明：[Application servers](../../../main.tf#L3 "tf:overview.group_description")）を置く。
ルールはセキュリティグループ本体に書かず、ルールごとのリソースで管理する。

## 2. サービス選定

インスタンス単位で通信を許可する必要があり、許可元を IP アドレスではなくセキュリティグループで指定できるため、ネットワーク ACL ではなくセキュリティグループを主な制御手段とする。

## 3. SLA

セキュリティグループの SLA は AWS から[公開されていない](https://aws.amazon.com/legal/service-level-agreements/ "tf:sla.published")。
セキュリティグループの可用性は、それを使う EC2 などのサービスの SLA に含めて扱う。

## 4. 可用性

セキュリティグループは VPC 内のすべての AZ で共通に使えるため、AZ 障害に備えた個別の設定は持たない。

## 5. 性能

セキュリティグループは通信の許可・拒否だけを定め、性能に関わる設定を持たない。

## 6. 拡張性

ルールの数にはクォータがあるため、許可元は CIDR を列挙せず、セキュリティグループの参照でまとめる。

## 7. バックアップ・リストア

セキュリティグループはデータを保持せず、ルールは Terraform で再作成するため、バックアップの対象となる設定を持たない。

## 8. 移行性

既存環境のセキュリティグループのルールを棚卸しし、必要なものだけを Terraform で作り直す。

## 9. セキュリティ

インバウンドは、ロードバランサーのセキュリティグループ[sg-0aaaaaaaaaaaaaaa1](../../../envs/prod.tfvars#L2 "tf:security.ingress_source_security_group")からの
[tcp](../../../main.tf#L11 "tf:security.ingress_protocol")ポート[8080](../../../main.tf#L12 "tf:security.ingress_from_port")〜[8080](../../../main.tf#L13 "tf:security.ingress_to_port")
（[HTTP from ALB](../../../main.tf#L10 "tf:security.ingress_description")）だけを許可する。

アウトバウンドは、[0.0.0.0/0](../../../envs/prod.tfvars#L3 "tf:security.egress_cidr_ipv4")への
[tcp](../../../main.tf#L20 "tf:security.egress_protocol")ポート[443](../../../main.tf#L21 "tf:security.egress_from_port")〜[443](../../../main.tf#L22 "tf:security.egress_to_port")
（[HTTPS to AWS APIs and the internet](../../../main.tf#L19 "tf:security.egress_description")）だけを許可する。
