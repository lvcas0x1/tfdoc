resource "rhcs_rosa_oidc_config" "this" {
  managed = true
}

resource "rhcs_cluster_rosa_hcp" "this" {
  name               = "example-${var.env}-rosa"
  cloud_region       = var.region
  aws_account_id     = var.aws_account_id
  version            = var.openshift_version
  channel_group      = "stable"
  availability_zones = var.availability_zones
  aws_subnet_ids     = var.private_subnet_ids
  machine_cidr       = "10.0.0.0/16"
  service_cidr       = "172.30.0.0/16"
  pod_cidr           = "10.128.0.0/14"
  host_prefix        = 23

  compute_machine_type = var.compute_machine_type
  replicas             = var.worker_replicas
  worker_disk_size     = 300

  private                  = true
  etcd_encryption          = true
  etcd_kms_key_arn         = var.etcd_kms_key_arn
  ec2_metadata_http_tokens = "required"
  delete_protection        = true

  sts = {
    role_arn             = var.installer_role_arn
    support_role_arn     = var.support_role_arn
    operator_role_prefix = var.operator_role_prefix
    oidc_config_id       = rhcs_rosa_oidc_config.this.id
    instance_iam_roles = {
      worker_role_arn = var.worker_role_arn
    }
  }

  properties = {
    rosa_creator_arn = var.installer_role_arn
  }

  wait_for_create_complete            = true
  wait_for_std_compute_nodes_complete = true
}

resource "rhcs_hcp_machine_pool" "batch" {
  cluster     = rhcs_cluster_rosa_hcp.this.id
  name        = "batch"
  subnet_id   = var.private_subnet_ids[0]
  replicas    = var.batch_pool_replicas
  auto_repair = true

  autoscaling = {
    enabled = false
  }

  aws_node_pool = {
    instance_type = "r6i.2xlarge"
  }
}
