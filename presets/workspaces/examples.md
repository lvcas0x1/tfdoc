---
env: prod
service: workspaces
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

# WorkSpaces 基本設計書（prod）

## 1. 概要

[パーソナル](../../../main.tf#L3 "tf:overview.workspace_type")型の WorkSpaces で、利用者ごとに専用の仮想デスクトップを提供する。
ディレクトリは AWS Managed Microsoft AD の[d-9567000001](../../../envs/prod.tfvars#L2 "tf:overview.directory_id")を登録し、
その設計は Directory Service の設計書で扱う。
デスクトップはどちらの利用者も同じバンドル[wsb-example0001](../../../envs/prod.tfvars#L6 "tf:overview.bundle_id__tanaka")
（[wsb-example0001](../../../envs/prod.tfvars#L6 "tf:overview.bundle_id__suzuki")）から作る。

## 2. サービス選定

在宅勤務の利用者に、端末へデータを残さずに業務用の Windows デスクトップを提供するため、WorkSpaces のパーソナル型を選ぶ。

## 3. SLA

AWS は WorkSpaces の SLA を[公開されている](https://aws.amazon.com/workspaces/sla/ "tf:sla.published")とおり定めている。
パーソナル型のデスクトップは[WorkSpaces Personal](https://aws.amazon.com/workspaces/sla/ "tf:sla.commitment")として
月間稼働率[99.9%](https://aws.amazon.com/workspaces/sla/ "tf:sla.uptime_percent")を約束する。

## 4. 可用性

デスクトップは[subnet-0b1c2d3e4f5a60001、subnet-0b1c2d3e4f5a60002](../../../envs/prod.tfvars#L3 "tf:availability.subnet_ids")の
異なるアベイラビリティーゾーンのサブネットに置く。
メンテナンスモードを[有効](../../../main.tf#L27 "tf:availability.maintenance_mode")にし、OS の更新を定期的に適用する。
利用者自身によるデスクトップの再起動を[許可](../../../main.tf#L10 "tf:availability.self_service_restart_workspace")し、応答しないときに自力で復旧できるようにする。

## 5. 性能

コンピューティングタイプは、一般の利用者を[STANDARD](../../../envs/prod.tfvars#L9 "tf:performance.compute_type__tanaka")、
開発者を[PERFORMANCE](../../../envs/prod.tfvars#L10 "tf:performance.compute_type__suzuki")とする。
実行モードは[自動停止](../../../main.tf#L45 "tf:performance.running_mode__tanaka")
（開発者も[自動停止](../../../main.tf#L45 "tf:performance.running_mode__suzuki")）とし、
切断から[60 分](../../../variables.tf#L32 "tf:performance.auto_stop_timeout__tanaka")
（開発者も[60 分](../../../variables.tf#L32 "tf:performance.auto_stop_timeout__suzuki")）後に停止して費用を抑える。

## 6. 拡張性

ルートボリュームは[80 GiB](../../../main.tf#L47 "tf:scalability.root_volume_size__tanaka")
（開発者も[80 GiB](../../../main.tf#L47 "tf:scalability.root_volume_size__suzuki")）、
ユーザーボリュームは[50 GiB](../../../main.tf#L48 "tf:scalability.user_volume_size__tanaka")
（開発者も[50 GiB](../../../main.tf#L48 "tf:scalability.user_volume_size__suzuki")）とする。
容量と性能の変更は管理者が行う。

## 7. バックアップ・リストア

利用者自身によるデスクトップの再構築を[許可](../../../main.tf#L9 "tf:backup_restore.self_service_rebuild_workspace")し、
OS が壊れたときはバンドルの状態から作り直せるようにする。
業務データはファイルサーバーに保存し、デスクトップには残さない運用とする。

## 8. 移行性

既存のオンプレミスの VDI から、部署単位で段階的に利用者を移す。

## 9. セキュリティ

ルートボリュームの暗号化は[有効](../../../main.tf#L39 "tf:security.root_volume_encryption_enabled__tanaka")
（開発者も[有効](../../../main.tf#L39 "tf:security.root_volume_encryption_enabled__suzuki")）、
ユーザーボリュームの暗号化も[有効](../../../main.tf#L40 "tf:security.user_volume_encryption_enabled__tanaka")
（開発者も[有効](../../../main.tf#L40 "tf:security.user_volume_encryption_enabled__suzuki")）にする。
キーは[arn:aws:kms:ap-northeast-1:111122223333:key/5678efgh-56ef-78gh-90ij-567890abcdef](../../../envs/prod.tfvars#L5 "tf:security.volume_encryption_key__tanaka")
（開発者も[arn:aws:kms:ap-northeast-1:111122223333:key/5678efgh-56ef-78gh-90ij-567890abcdef](../../../envs/prod.tfvars#L5 "tf:security.volume_encryption_key__suzuki")）を使う。

接続できる端末は Windows クライアントを[許可](../../../main.tf#L15 "tf:security.device_windows")、
macOS クライアントを[許可](../../../main.tf#L16 "tf:security.device_macos")とし、
Web ブラウザーは[拒否](../../../main.tf#L17 "tf:security.device_web")、
iOS は[拒否](../../../main.tf#L18 "tf:security.device_ios")、
Android は[拒否](../../../main.tf#L19 "tf:security.device_android")、
Chromebook は[拒否](../../../main.tf#L20 "tf:security.device_chromeos")、
Linux クライアントは[拒否](../../../main.tf#L21 "tf:security.device_linux")、
ゼロクライアントは[拒否](../../../main.tf#L22 "tf:security.device_zeroclient")とする。

デスクトップからのインターネットへの直接接続は[無効](../../../main.tf#L26 "tf:security.internet_access")とし、
利用者のローカル管理者権限も[無効](../../../main.tf#L28 "tf:security.user_local_administrator")にする。
利用者自身による操作は、実行モードの切り替えを[禁止](../../../main.tf#L11 "tf:security.self_service_switch_running_mode")、
ボリュームの拡張を[禁止](../../../main.tf#L8 "tf:security.self_service_increase_volume_size")、
コンピューティングタイプの変更を[禁止](../../../main.tf#L7 "tf:security.self_service_change_compute_type")とする。
