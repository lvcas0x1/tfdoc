resource "aws_workspaces_directory" "this" {
  directory_id   = var.directory_id
  workspace_type = "PERSONAL"
  subnet_ids     = var.subnet_ids

  self_service_permissions {
    change_compute_type  = false
    increase_volume_size = false
    rebuild_workspace    = true
    restart_workspace    = true
    switch_running_mode  = false
  }

  workspace_access_properties {
    device_type_windows    = "ALLOW"
    device_type_osx        = "ALLOW"
    device_type_web        = "DENY"
    device_type_ios        = "DENY"
    device_type_android    = "DENY"
    device_type_chromeos   = "DENY"
    device_type_linux      = "DENY"
    device_type_zeroclient = "DENY"
  }

  workspace_creation_properties {
    enable_internet_access              = false
    enable_maintenance_mode             = true
    user_enabled_as_local_administrator = false
  }
}

resource "aws_workspaces_workspace" "this" {
  for_each = var.users

  directory_id = aws_workspaces_directory.this.id
  bundle_id    = var.bundle_id
  user_name    = each.key

  root_volume_encryption_enabled = true
  user_volume_encryption_enabled = true
  volume_encryption_key          = var.volume_kms_key_arn

  workspace_properties {
    compute_type_name                         = each.value.compute_type
    running_mode                              = "AUTO_STOP"
    running_mode_auto_stop_timeout_in_minutes = var.auto_stop_minutes
    root_volume_size_gib                      = 80
    user_volume_size_gib                      = 50
  }
}
