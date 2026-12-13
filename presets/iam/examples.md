---
env: prod
service: iam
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

# IAM 基本設計書（prod）

## 1. 概要

AWS IAM で、本番アカウントの IAM ユーザーのパスワードポリシーと、CI パイプライン用のデプロイロールを管理する。
デプロイロールは[example-prod-deploy](../../../main.tf#L27 "tf:overview.role_name")とする。
IAM のロールとポリシーはアカウント単位でグローバルに作成され、リージョンごとには作らない。

## 2. サービス選定

AWS リソースへのアクセスを認証・認可する標準の仕組みであるため、IAM を使う。
人のアクセスは IAM Identity Center に寄せ、IAM ではワークロード用のロールとアカウント全体の設定を扱う。

## 3. SLA

AWS は IAM の SLA を[公開されていない](https://aws.amazon.com/legal/service-level-agreements/ "tf:sla.published")。
AWS の SLA 一覧にある IAM 関連の項目は IAM Access Analyzer だけであり、IAM 自体の稼働率は約束されていない。

## 4. 可用性

IAMはグローバルに提供されるサービスであり、可用性に関わる設定を持たない。
設定変更は米国東部（バージニア北部）リージョンにある単一のコントロールプレーンで受け付け、
各リージョンのデータプレーンへ反映される。反映には時間がかかることがあるため、変更直後の認可結果に依存しない。

## 5. 性能

認証・認可の基盤であり、性能に関わる設定を持たない。

## 6. 拡張性

認証・認可の基盤であり、拡張性に関わる設定を持たない。

## 7. バックアップ・リストア

ロールやポリシーはTerraformのコードで管理し、サービスとしてのバックアップ機能を持たない。
誤って変更した場合は、コードから再適用して戻す。

## 8. 移行性

既存の手動作成のロールは、Terraform に取り込んでから設定を揃える。

## 9. セキュリティ

### パスワードポリシー

パスワードは[14 文字](../../../main.tf#L2 "tf:security.minimum_password_length")以上とする。
小文字を[必須](../../../main.tf#L3 "tf:security.require_lowercase")、大文字を[必須](../../../main.tf#L4 "tf:security.require_uppercase")、
数字を[必須](../../../main.tf#L5 "tf:security.require_numbers")、記号を[必須](../../../main.tf#L6 "tf:security.require_symbols")とする。
ユーザー自身によるパスワード変更は[許可](../../../main.tf#L7 "tf:security.allow_users_to_change_password")する。
有効期間は[90 日](../../../main.tf#L8 "tf:security.max_password_age")とし、直近[24 世代](../../../main.tf#L9 "tf:security.password_reuse_prevention")の再利用を禁止する。
期限切れ後に管理者のリセットを必須とする設定は[無効](../../../main.tf#L10 "tf:security.hard_expiry")にする。

### デプロイロール

デプロイロールは CI の OIDC プロバイダーからのみ引き受けられるよう、信頼ポリシーで制限する。
セッションの最大時間は[3600 秒](../../../main.tf#L29 "tf:security.max_session_duration")とする。
アクセス許可の境界として[arn:aws:iam::111122223333:policy/example-boundary](../../../main.tf#L30 "tf:security.permissions_boundary")を設定する。
境界のポリシー[example-boundary](../../../variables.tf#L14 "tf:security.policy_name")は、境界自体の削除と Organizations の操作を拒否する。
権限は AWS 管理ポリシー[arn:aws:iam::aws:policy/ReadOnlyAccess](../../../main.tf#L43 "tf:security.attached_policy_arn")をアタッチして付与する。

### 決定事項

#### ADR-iam-001: デプロイロールへのアクセス許可の境界

- status: accepted
- date: 2026-12-13
- decision: デプロイロールに[arn:aws:iam::111122223333:policy/example-boundary](../../../main.tf#L30 "tf:security.permissions_boundary")を境界として設定する
- reason: CI から権限を昇格する操作を防ぐため
