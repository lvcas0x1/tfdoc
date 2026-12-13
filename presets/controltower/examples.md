---
env: prod
service: controltower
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

# Control Tower 基本設計書（prod）

## 1. 概要

AWS Control Tower で、AWS Organizations の組織にマルチアカウント環境のランディングゾーンを構築し、統制を自動化する。
ランディングゾーンのバージョンは[4.0](../../../main.tf#L2 "tf:overview.landing_zone_version")とする。

業務用 OU[arn:aws:organizations::111122223333:ou/o-exampleorgid/ou-ab12-workload1](../../../envs/prod.tfvars#L1 "tf:overview.baseline_target")を Control Tower に登録するため、
ベースライン[arn:aws:controltower:ap-northeast-1::baseline/17BSJV3IGJ2QSGA2](../../../main.tf#L8 "tf:overview.baseline_identifier")（AWSControlTowerBaseline）を
バージョン[4.0](../../../main.tf#L9 "tf:overview.baseline_version")で有効にする。
OU 自体は Organizations の設計で作成し、ここでは ARN を受け取る。

## 2. サービス選定

ログ集約、監査用ロール、予防的・検出的コントロールをアカウントごとに手作業で揃える負担をなくすため、Control Tower を選ぶ。

## 3. SLA

AWS は Control Tower の SLA を[公開されていない](https://aws.amazon.com/legal/service-level-agreements/ "tf:sla.published")。
AWS の SLA 一覧に Control Tower は含まれないため、稼働率の約束を前提にしない。

## 4. 可用性

Control Tower はホームリージョンで管理し、統制の対象とするリージョン（統制対象リージョン）はランディングゾーンのマニフェストで指定する。
本番環境では、ホームリージョンに加えて災害対策用のリージョンを統制対象に含め、どちらのリージョンでも同じコントロールが働くようにする。
マニフェストは一つの JSON 文書であり、統制対象リージョンの値は Terraform の変数ファイルで管理する。

## 5. 性能

マルチアカウント環境の統制であり、性能に関わる設定を持たない。

## 6. 拡張性

マルチアカウント環境の統制であり、拡張性に関わる設定を持たない。

## 7. バックアップ・リストア

ランディングゾーンとコントロールはTerraformのコードで管理し、サービスとしてのバックアップ機能を持たない。
CloudTrail と AWS Config のログは、マニフェストで指定するログアーカイブ用アカウントのバケットに集約する。

## 8. 移行性

既存のアカウントは、業務用 OU に移してから Control Tower に登録する。

## 9. セキュリティ

業務用 OU（[arn:aws:organizations::111122223333:ou/o-exampleorgid/ou-ab12-workload1](../../../envs/prod.tfvars#L1 "tf:security.control_target__restrict_root_user")）には、
ルートユーザーの操作を制限するコントロール[arn:aws:controltower:ap-northeast-1::control/AWS-GR_RESTRICT_ROOT_USER](../../../main.tf#L19 "tf:security.control_identifier__restrict_root_user")を有効にする。
同じ OU（[arn:aws:organizations::111122223333:ou/o-exampleorgid/ou-ab12-workload1](../../../envs/prod.tfvars#L1 "tf:security.control_target__ebs_volume_in_use")）には、
未使用の EBS ボリュームを検出するコントロール[arn:aws:controltower:ap-northeast-1::control/AWS-GR_EC2_VOLUME_INUSE_CHECK](../../../main.tf#L24 "tf:security.control_identifier__ebs_volume_in_use")も有効にする。

ランディングゾーンには[INHERITANCE_DRIFT](../../../main.tf#L4 "tf:security.remediation_types")の修復を設定し、継承に関するドリフトを自動で修正する。
監査用のセキュリティロールと IAM Identity Center によるアクセス管理は、マニフェストで有効にする。

### 決定事項

#### ADR-controltower-001: ルートユーザーの操作制限

- status: accepted
- date: 2026-12-13
- decision: 業務用 OU に[arn:aws:controltower:ap-northeast-1::control/AWS-GR_RESTRICT_ROOT_USER](../../../main.tf#L19 "tf:security.control_identifier__restrict_root_user")を有効にする
- reason: メンバーアカウントのルートユーザーによる操作を防ぐため
