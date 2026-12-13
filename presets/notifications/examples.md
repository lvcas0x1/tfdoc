---
env: prod
service: notifications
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

# AWS User Notifications 基本設計書（prod）

## 1. 概要

AWS User Notifications で AWS サービスのイベントを運用担当者へメール通知する。
通知設定[prod-cloudwatch-alarms](../../../main.tf#L8 "tf:overview.configuration_name")は、
イベントソース[aws.cloudwatch](../../../main.tf#L24 "tf:overview.event_source")の
[CloudWatch Alarm State Change](../../../main.tf#L21 "tf:overview.event_type")を対象とする。
通知先はメール連絡先[prod-ops](../../../main.tf#L28 "tf:overview.contact_name")
（[ops@example.com](../../../envs/prod.tfvars#L5 "tf:overview.contact_email")）とする。

## 2. サービス選定

CloudWatch アラームなどのイベント通知をコンソールとメールで一元的に管理するため、User Notifications を選ぶ。

## 3. SLA

AWS は User Notifications の SLA を[公開されていない](https://aws.amazon.com/legal/service-level-agreements/ "tf:sla.published")。
稼働率の約束がないことを前提に、重要な障害検知は CloudWatch アラームなど別経路の通知と併用する。

## 4. 可用性

通知を保存・処理・複製するリージョンである通知ハブは[ap-northeast-1](../../../envs/prod.tfvars#L3 "tf:availability.hub_region__ap_northeast_1")と
[us-east-1](../../../envs/prod.tfvars#L3 "tf:availability.hub_region__us_east_1")に置く。
イベントルールは[ap-northeast-1 と us-east-1](../../../envs/prod.tfvars#L4 "tf:availability.event_regions")のイベントを対象とする。

## 5. 性能

通知は[5 分単位で集約](../../../main.tf#L10 "tf:performance.aggregation_duration")し、短時間に連続するアラームによる通知の過多を抑える。

## 6. 拡張性

マネージドサービスであり、容量や拡張に関わる設定を持たない。

## 7. バックアップ・リストア

通知の保存と複製はサービス側で管理され、バックアップ・リストアに関わる設定を持たない。

## 8. 移行性

既存の SNS トピックとメール購読による通知を、User Notifications の通知設定へ段階的に移す。

## 9. セキュリティ

通知の配信設定のみを持ち、暗号化やアクセス制御に関わる設定を持たない。
