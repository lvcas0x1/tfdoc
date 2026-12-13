---
env: prod
service: identitycenter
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

# IAM Identity Center 基本設計書（prod）

## 1. 概要

AWS IAM Identity Center で、組織内の AWS アカウントへの人のアクセスを一元管理する。
組織インスタンス[arn:aws:sso:::instance/ssoins-1234567890abcdef](../../../envs/prod.tfvars#L1 "tf:overview.instance_arn__admin")に許可セットを作成する
（読み取り用の許可セットも同じ[arn:aws:sso:::instance/ssoins-1234567890abcdef](../../../envs/prod.tfvars#L1 "tf:overview.instance_arn__readonly")に作成する）。

ユーザーはインスタンスの ID ストアで管理し、管理者用の[platform-admins](../../../main.tf#L3 "tf:overview.group_name__admins")グループと、
開発者用の[developers](../../../main.tf#L9 "tf:overview.group_name__developers")グループに所属させる。

## 2. サービス選定

複数アカウントへのアクセスを一つのサインインと一時的な認証情報で提供するため、IAM Identity Center を選ぶ。
IAM ユーザーの長期的な認証情報は人のアクセスには使わない。

## 3. SLA

AWS は IAM Identity Center の SLA を[公開されていない](https://aws.amazon.com/legal/service-level-agreements/ "tf:sla.published")。
AWS の SLA 一覧に IAM Identity Center は含まれないため、稼働率の約束を前提にしない。

## 4. 可用性

IAM Identity Center はグローバルサービスではなく、有効にしたリージョンにインスタンスを作るリージョンサービスである。
ユーザー、グループ、許可セット、割り当ては、インスタンスを有効にしたリージョンに保存される。
インスタンスのリージョンは Terraform の外で有効にしたときに決まり、本設計ではプロバイダーのリージョンをそれに合わせる。
リージョン障害に備える場合は、インスタンスの追加リージョンへのレプリケーションを検討する。

## 5. 性能

アクセス管理の基盤であり、性能に関わる設定を持たない。

## 6. 拡張性

アクセス管理の基盤であり、拡張性に関わる設定を持たない。

## 7. バックアップ・リストア

許可セットや割り当てはTerraformのコードで管理し、サービスとしてのバックアップ機能を持たない。
誤って変更した場合は、コードから再適用して戻す。

## 8. 移行性

既存の IAM ユーザーによるアクセスは、利用者ごとに IAM Identity Center のユーザーへ切り替えてから廃止する。

## 9. セキュリティ

### 許可セット

管理者用の許可セット[AdministratorAccess](../../../main.tf#L15 "tf:security.permission_set_name__admin")には
[arn:aws:iam::aws:policy/AdministratorAccess](../../../main.tf#L30 "tf:security.managed_policy_arn__admin")をアタッチし、
セッション時間は[PT1H](../../../main.tf#L17 "tf:security.session_duration__admin")に短くする。

読み取り用の許可セット[ReadOnlyAccess](../../../main.tf#L22 "tf:security.permission_set_name__readonly")には
[arn:aws:iam::aws:policy/ReadOnlyAccess](../../../main.tf#L36 "tf:security.managed_policy_arn__readonly")をアタッチし、
セッション時間は[PT8H](../../../main.tf#L24 "tf:security.session_duration__readonly")とする。

### 割り当て

割り当ては個々のユーザーではなく[グループ](../../../main.tf#L43 "tf:security.principal_type__admins")に対して行う。
管理者グループには管理者用の許可セットを、アカウント[444455556666](../../../envs/prod.tfvars#L3 "tf:security.assignment_account__admins")に割り当てる。
開発者グループ（種別は[グループ](../../../main.tf#L52 "tf:security.principal_type__developers")）には読み取り用の許可セットを、同じアカウント[444455556666](../../../envs/prod.tfvars#L3 "tf:security.assignment_account__developers")に割り当てる。

### 決定事項

#### ADR-identitycenter-001: 管理者セッションの短縮

- status: accepted
- date: 2026-12-13
- decision: 管理者用の許可セットのセッション時間を[PT1H](../../../main.tf#L17 "tf:security.session_duration__admin")にする
- reason: 強い権限を持つセッションが長時間残らないようにするため
