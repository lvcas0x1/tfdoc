---
env: prod
service: rosa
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

# ROSA 基本設計書（prod）

## 1. 概要

ホストされたコントロールプレーン（HCP）構成の ROSA クラスター[example-prod-rosa](../../../main.tf#L6 "tf:overview.cluster_name")を
[ap-northeast-1](../../../envs/prod.tfvars#L2 "tf:overview.region")に置く。
OpenShift のバージョンは[4.20.8](../../../envs/prod.tfvars#L4 "tf:overview.openshift_version")とし、
更新チャネルグループは[stable](../../../main.tf#L10 "tf:overview.channel_group")を使う。
ノードのネットワークは[10.0.0.0/16](../../../main.tf#L13 "tf:overview.machine_cidr")、
サービスのネットワークは[172.30.0.0/16](../../../main.tf#L14 "tf:overview.service_cidr")、
Pod のネットワークは[10.128.0.0/14](../../../main.tf#L15 "tf:overview.pod_cidr")とする。
既定のワーカーノードに加え、バッチ処理用のマシンプール[batch](../../../main.tf#L48 "tf:overview.machine_pool_name")を置く。

前提となる AWS リソース（アカウントロール、オペレーターロール、VPC とサブネット、KMS キー）は
それぞれ IAM、VPC などのサービスの設計書で扱い、本書はクラスターが参照する ID と ARN だけを記す。

## 2. サービス選定

OpenShift のコントロールプレーンの運用を Red Hat の SRE に任せ、AWS アカウント内のワーカーノードで
アプリケーションを動かすため、HCP 構成の ROSA を選ぶ。

## 3. SLA

Red Hat は ROSA の SLA を[公開されている](https://www.redhat.com/licenses/Appendix-4-Red-Hat-Online-Services-English-20250805.pdf "tf:sla.published")とおり定めている。
クラスターの API エンドポイントの可用性を[ROSA cluster API endpoint](https://www.redhat.com/licenses/Appendix-4-Red-Hat-Online-Services-English-20250805.pdf "tf:sla.commitment")として
月間[99.95%](https://www.redhat.com/licenses/Appendix-4-Red-Hat-Online-Services-English-20250805.pdf "tf:sla.uptime_percent")以上に保つ。
AWS の基盤サービスによる中断は Red Hat の SLA の対象外であり、各 AWS サービスの SLA で扱う。

## 4. 可用性

ワーカーノードは[ap-northeast-1a、ap-northeast-1c、ap-northeast-1d](../../../envs/prod.tfvars#L7 "tf:availability.availability_zones")に分散し、
[subnet-0a1b2c3d4e5f60001、subnet-0a1b2c3d4e5f60002、subnet-0a1b2c3d4e5f60003](../../../envs/prod.tfvars#L6 "tf:availability.subnet_ids")のプライベートサブネットに置く。
コントロールプレーンは Red Hat が管理するアカウントで動く。
バッチ用マシンプールは[subnet-0a1b2c3d4e5f60001](../../../envs/prod.tfvars#L6 "tf:availability.machine_pool_subnet")だけに置き、
ノードの自動修復を[有効](../../../main.tf#L51 "tf:availability.machine_pool_auto_repair")にする。

## 5. 性能

既定のワーカーノードは[m6i.xlarge](../../../variables.tf#L49 "tf:performance.compute_machine_type")とし、
ルートディスクは[300 GiB](../../../main.tf#L20 "tf:performance.worker_disk_size")とする。

## 6. 拡張性

既定のワーカーノードは作成時に[3 台](../../../envs/prod.tfvars#L15 "tf:scalability.replicas")とし、
バッチ用マシンプールは[2 台](../../../envs/prod.tfvars#L16 "tf:scalability.machine_pool_replicas")とする。
各ノードに割り当てるサブネットのプレフィックス長は[23](../../../main.tf#L16 "tf:scalability.host_prefix")とする。
作成後のノード数の変更はマシンプールで行う。

## 7. バックアップ・リストア

誤操作によるクラスターの削除を防ぐため、削除保護を[有効](../../../main.tf#L26 "tf:backup_restore.delete_protection")にする。
アプリケーションのデータは、永続ボリュームのバックアップで別途保護する。

## 8. 移行性

既存のオンプレミスの OpenShift クラスターから、アプリケーション単位で段階的に移す。

## 9. セキュリティ

クラスターは[プライベート](../../../main.tf#L22 "tf:security.private")構成とし、API とアプリケーションをインターネットに公開しない。
etcd の暗号化を[有効](../../../main.tf#L23 "tf:security.etcd_encryption")にし、
キーは[arn:aws:kms:ap-northeast-1:111122223333:key/1234abcd-12ab-34cd-56ef-1234567890ab](../../../envs/prod.tfvars#L13 "tf:security.etcd_kms_key")を使う。
ノードのインスタンスメタデータサービスは[IMDSv2 必須](../../../main.tf#L25 "tf:security.imds_http_tokens")とする。
OIDC 設定は[Red Hat 管理](../../../main.tf#L2 "tf:security.oidc_config_managed")のものを使い、
オペレーターは AWS STS の短期認証情報で AWS を操作する。
