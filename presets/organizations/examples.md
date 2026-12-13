---
env: prod
service: organizations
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

# Organizations 基本設計書（prod）

## 1. 概要

AWS Organizations で複数の AWS アカウントを一つの組織として管理する。
組織の機能セットは[すべての機能](../../../main.tf#L2 "tf:overview.feature_set")とし、ポリシーによる統制と AWS サービスとの統合を使えるようにする。

ルート[r-ab12](../../../envs/prod.tfvars#L1 "tf:overview.ou_parent_id__security")の直下に、
セキュリティ用の[Security](../../../main.tf#L14 "tf:overview.ou_name__security") OU と、
業務用の[Workloads](../../../main.tf#L19 "tf:overview.ou_name__workloads") OU（親は[r-ab12](../../../envs/prod.tfvars#L1 "tf:overview.ou_parent_id__workloads")）を置く。

## 2. サービス選定

アカウントをまたいだ統制、一括請求、セキュリティサービスの集中管理を行うため、AWS Organizations を選ぶ。

## 3. SLA

AWS は Organizations の SLA を[公開されていない](https://aws.amazon.com/legal/service-level-agreements/ "tf:sla.published")。
AWS の SLA 一覧に Organizations は含まれないため、稼働率の約束を前提にしない。

## 4. 可用性

組織の構成管理であり、可用性に関わる設定を持たない。

## 5. 性能

組織の構成管理であり、性能に関わる設定を持たない。

## 6. 拡張性

組織の構成管理であり、拡張性に関わる設定を持たない。

## 7. バックアップ・リストア

組織の構成はTerraformのコードで管理し、サービスとしてのバックアップ機能を持たない。
OU やポリシーを誤って変更した場合は、コードから再適用して戻す。

## 8. 移行性

既存のアカウントは招待によって組織に参加させ、所属する OU へ移す。

## 9. セキュリティ

組織のルートでは[SERVICE_CONTROL_POLICY と TAG_POLICY](../../../main.tf#L10 "tf:security.enabled_policy_types")のポリシータイプを有効にする。
サービスコントロールポリシー[deny-leave-organization](../../../main.tf#L24 "tf:security.policy_name")（タイプ[SERVICE_CONTROL_POLICY](../../../main.tf#L26 "tf:security.policy_type")）で、メンバーアカウントが組織から離脱する操作を禁止し、
ルート[r-ab12](../../../envs/prod.tfvars#L1 "tf:security.policy_target")にアタッチして全アカウントへ適用する。

[config.amazonaws.com、guardduty.amazonaws.com、sso.amazonaws.com](../../../main.tf#L4 "tf:security.service_access_principals")との信頼されたアクセスを有効にする。
[guardduty.amazonaws.com](../../../main.tf#L44 "tf:security.delegated_service")の委任管理者には、セキュリティ用アカウント[111122223333](../../../envs/prod.tfvars#L2 "tf:security.delegated_admin_account")を登録する。

### 決定事項

#### ADR-organizations-001: 組織からの離脱の禁止

- status: accepted
- date: 2026-12-13
- decision: [deny-leave-organization](../../../main.tf#L24 "tf:security.policy_name")をルートにアタッチし、組織からの離脱を禁止する
- reason: 統制の対象外となるアカウントを作らないため
