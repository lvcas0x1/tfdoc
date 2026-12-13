---
env: prod
service: securityhub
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

# AWS Security Hub 基本設計書（prod）

## 1. 概要

AWS Security Hub CSPM でセキュリティ標準に基づくコントロールを評価し、各サービスの検出結果を一元管理する。
コントロールの検出結果は[コントロールごとに統合](../../../main.tf#L4 "tf:overview.control_finding_generator")して生成し、複数の標準で重複する検出結果をまとめる。

## 2. サービス選定

複数アカウント・複数リージョンのセキュリティ状態を共通の標準で評価し、検出結果を集約するため、Security Hub を選ぶ。

## 3. SLA

AWS は Security Hub の SLA を[公開されている](https://aws.amazon.com/security-hub/sla/ "tf:sla.published")とおり定めている。
リージョンごとの月間稼働率として[Service Commitment](https://aws.amazon.com/security-hub/sla/ "tf:sla.commitment")で[99.9%](https://aws.amazon.com/security-hub/sla/ "tf:sla.uptime_percent")を約束する。

## 4. 可用性

検出結果の集約は[指定リージョンのみ](../../../main.tf#L16 "tf:availability.linking_mode")とし、
[ap-northeast-3 と us-east-1](../../../envs/prod.tfvars#L8 "tf:availability.specified_regions")の検出結果を集約リージョンへ集める。
集約リージョンで全体の検出結果を確認できるようにする。

## 5. 性能

マネージドサービスであり、性能に関わる設定を持たない。

## 6. 拡張性

マネージドサービスであり、容量や拡張に関わる設定を持たない。

## 7. バックアップ・リストア

検出結果はサービス側で管理され、バックアップ・リストアに関わる設定を持たない。

## 8. 移行性

既存アカウントで有効化済みの Security Hub と標準を Terraform の管理下へ取り込み、評価を中断せずに移行する。

## 9. セキュリティ

既定の標準の自動有効化は[無効](../../../main.tf#L2 "tf:security.enable_default_standards")にし、採用する標準を明示的に有効化する。
有効化した標準に追加される新しいコントロールの自動有効化は[有効](../../../main.tf#L3 "tf:security.auto_enable_controls")にする。

| 標準 | ARN |
|---|---|
| AWS Foundational Security Best Practices | [arn:aws:securityhub:ap-northeast-1::standards/aws-foundational-security-best-practices/v/1.0.0](../../../envs/prod.tfvars#L4 "tf:security.standards_arn__fsbp") |
| CIS AWS Foundations Benchmark | [arn:aws:securityhub:ap-northeast-1::standards/cis-aws-foundations-benchmark/v/3.0.0](../../../envs/prod.tfvars#L5 "tf:security.standards_arn__cis") |

### 決定事項

#### ADR-securityhub-001: 有効化する標準の明示

- status: accepted
- date: 2026-12-13
- decision: 既定の標準の自動有効化を[無効](../../../main.tf#L2 "tf:security.enable_default_standards")にし、採用する標準を Terraform で明示的に有効化する
- reason: 有効化する標準をコードで管理し、意図しない標準の有効化を防ぐため
