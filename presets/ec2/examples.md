---
env: prod
service: ec2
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

# EC2 基本設計書（prod）

## 1. 概要

アプリケーションサーバーは起動テンプレート[example-prod-app](../../../main.tf#L2 "tf:overview.launch_template_name")から起動する。
AMI は[ami-0123456789abcdef0](../../../envs/prod.tfvars#L1 "tf:overview.lt_image_id")とし、テンプレートの既定バージョンの自動更新は[有効](../../../main.tf#L6 "tf:overview.lt_update_default_version")にする。
各 AZ のサーバーはテンプレートの[$Default](../../../main.tf#L45 "tf:overview.instance_launch_template_version__a")バージョン（もう一台も[$Default](../../../main.tf#L45 "tf:overview.instance_launch_template_version__c")）を使う。
データ用の EBS ボリュームは[/dev/xvdf](../../../main.tf#L65 "tf:overview.attachment_device_name__a")（もう一台も[/dev/xvdf](../../../main.tf#L65 "tf:overview.attachment_device_name__c")）として接続する。
バッチ処理は Auto Scaling グループ[example-prod-batch](../../../main.tf#L71 "tf:overview.asg_name")で動かし、同じテンプレートの[$Default](../../../main.tf#L81 "tf:overview.asg_launch_template_version")バージョンを使う。

## 2. サービス選定

既存のアプリケーションが OS レベルの設定とミドルウェアに依存しており、コンテナ化の前段として仮想サーバーをそのまま使えるため、EC2 を選ぶ。

## 3. SLA

AWS は EC2 の SLA（Amazon Compute SLA）を[公開されている](https://aws.amazon.com/compute/sla/ "tf:sla.published")。
アプリケーションサーバーは複数 AZ に配置するため、[Region-Level](https://aws.amazon.com/compute/sla/ "tf:sla.commitment__region_level")の約束としてリージョン単位の月間稼働率[99.99%](https://aws.amazon.com/compute/sla/ "tf:sla.uptime_percent__region_level")が適用される。
これは同一リージョンの二つ以上の AZ に配置した稼働中のインスタンスすべてが同時に外部接続を失った時間を、利用不能として数える。
個々のインスタンスには[Instance-Level](https://aws.amazon.com/compute/sla/ "tf:sla.commitment__instance_level")の約束として月間稼働率[99.5%](https://aws.amazon.com/compute/sla/ "tf:sla.uptime_percent__instance_level")が適用される。
同一インスタンスについて両方の約束を重ねて請求することはできない。

## 4. 可用性

アプリケーションサーバーは[ap-northeast-1a](../../../envs/prod.tfvars#L4 "tf:availability.instance_az__a")のサブネット[subnet-0aaaaaaaaaaaaaaa1](../../../envs/prod.tfvars#L4 "tf:availability.instance_subnet__a")と、
[ap-northeast-1c](../../../envs/prod.tfvars#L5 "tf:availability.instance_az__c")のサブネット[subnet-0ccccccccccccccc1](../../../envs/prod.tfvars#L5 "tf:availability.instance_subnet__c")に一台ずつ置き、
[2 AZ](../../../envs/prod.tfvars#L4 "tf:availability.instance_az_count")に分散する。
データ用ボリュームも各サーバーと同じ[ap-northeast-1a](../../../envs/prod.tfvars#L4 "tf:availability.volume_az__a")と[ap-northeast-1c](../../../envs/prod.tfvars#L5 "tf:availability.volume_az__c")に作る。
詳細モニタリングは[有効](../../../main.tf#L19 "tf:availability.lt_detailed_monitoring")にする。

バッチ用の Auto Scaling グループは[subnet-0aaaaaaaaaaaaaaa2、subnet-0ccccccccccccccc2](../../../envs/prod.tfvars#L8 "tf:availability.asg_subnets")に配置する。
ヘルスチェックは[EC2](../../../main.tf#L76 "tf:availability.asg_health_check_type")とし、起動後[300 秒](../../../main.tf#L77 "tf:availability.asg_health_check_grace_period")の猶予を置いて異常なインスタンスを置き換える。

## 5. 性能

インスタンスタイプは[m7g.large](../../../main.tf#L4 "tf:performance.lt_instance_type")とする。
ルートボリューム[/dev/xvda](../../../main.tf#L23 "tf:performance.lt_device_name")は[gp3](../../../main.tf#L27 "tf:performance.lt_volume_type")の[30 GiB](../../../main.tf#L26 "tf:performance.lt_volume_size")とする。
データ用ボリュームは[gp3](../../../main.tf#L54 "tf:performance.volume_type__a")の[100 GiB](../../../main.tf#L53 "tf:performance.volume_size__a")とし、
[3000 IOPS](../../../main.tf#L55 "tf:performance.volume_iops__a")、[125 MiB/秒](../../../main.tf#L56 "tf:performance.volume_throughput__a")を確保する。
もう一台も[gp3](../../../main.tf#L54 "tf:performance.volume_type__c")の[100 GiB](../../../main.tf#L53 "tf:performance.volume_size__c")、[3000 IOPS](../../../main.tf#L55 "tf:performance.volume_iops__c")、[125 MiB/秒](../../../main.tf#L56 "tf:performance.volume_throughput__c")とする。

## 6. 拡張性

アプリケーションサーバーの台数は固定とし、増設は Terraform の配置定義に AZ とサブネットを追加して行う。

バッチ用の Auto Scaling グループは最小[2 台](../../../main.tf#L72 "tf:scalability.asg_min_size")、最大[6 台](../../../main.tf#L73 "tf:scalability.asg_max_size")、希望[2 台](../../../main.tf#L74 "tf:scalability.asg_desired_capacity")とする。
スケーリングポリシー[example-prod-batch-cpu](../../../main.tf#L86 "tf:scalability.scaling_policy_name")は[TargetTrackingScaling](../../../main.tf#L88 "tf:scalability.scaling_policy_type")で、
[ASGAverageCPUUtilization](../../../main.tf#L92 "tf:scalability.scaling_metric")を[60%](../../../main.tf#L94 "tf:scalability.scaling_target_value")に保つよう台数を調整する。

## 7. バックアップ・リストア

データ用ボリュームは削除時に最終スナップショットを[取得する](../../../main.tf#L59 "tf:backup_restore.volume_final_snapshot__a")（もう一台も[取得する](../../../main.tf#L59 "tf:backup_restore.volume_final_snapshot__c")）。
ルートボリュームはインスタンス終了時に[削除する](../../../main.tf#L30 "tf:backup_restore.lt_delete_on_termination")ため、サーバーは AMI と起動テンプレートから再作成する。
定期バックアップは AWS Backup で取得する。

## 8. 移行性

オンプレミスの仮想サーバーから、アプリケーションを新しい AMI へ再構築して移す。

## 9. セキュリティ

インスタンスメタデータサービスはテンプレートで[有効](../../../main.tf#L13 "tf:security.lt_http_endpoint")とし、セッショントークンを[必須](../../../main.tf#L14 "tf:security.lt_http_tokens")（IMDSv2 のみ）にする。
PUT 応答のホップ数上限は[1](../../../main.tf#L15 "tf:security.lt_hop_limit")とする。
インスタンスプロファイルは[example-prod-app](../../../envs/prod.tfvars#L10 "tf:security.lt_instance_profile")、セキュリティグループは[sg-0123456789abcdef0](../../../envs/prod.tfvars#L9 "tf:security.lt_security_groups")を使う。
ルートボリュームの暗号化は[有効](../../../main.tf#L28 "tf:security.lt_volume_encrypted")とし、キーは[arn:aws:kms:ap-northeast-1:111122223333:key/00000000-0000-0000-0000-000000000000](../../../envs/prod.tfvars#L11 "tf:security.lt_volume_kms_key")を使う。
データ用ボリュームの暗号化も[有効](../../../main.tf#L57 "tf:security.volume_encrypted__a")（もう一台も[有効](../../../main.tf#L57 "tf:security.volume_encrypted__c")）とし、
同じキー（[arn:aws:kms:ap-northeast-1:111122223333:key/00000000-0000-0000-0000-000000000000](../../../envs/prod.tfvars#L11 "tf:security.volume_kms_key__a")、[arn:aws:kms:ap-northeast-1:111122223333:key/00000000-0000-0000-0000-000000000000](../../../envs/prod.tfvars#L11 "tf:security.volume_kms_key__c")）を使う。
アプリケーションサーバーの終了保護は[有効](../../../main.tf#L41 "tf:security.instance_termination_protection__a")（もう一台も[有効](../../../main.tf#L41 "tf:security.instance_termination_protection__c")）にする。
