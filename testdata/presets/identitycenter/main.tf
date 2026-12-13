resource "aws_identitystore_group" "admins" {
  identity_store_id = var.identity_store_id
  display_name      = "platform-admins"
  description       = "Platform administrators."
}

resource "aws_identitystore_group" "developers" {
  identity_store_id = var.identity_store_id
  display_name      = "developers"
  description       = "Application developers."
}

resource "aws_ssoadmin_permission_set" "admin" {
  instance_arn     = var.instance_arn
  name             = "AdministratorAccess"
  description      = "Full administrative access."
  session_duration = "PT1H"
}

resource "aws_ssoadmin_permission_set" "readonly" {
  instance_arn     = var.instance_arn
  name             = "ReadOnlyAccess"
  description      = "Read-only access for developers."
  session_duration = "PT8H"
}

resource "aws_ssoadmin_managed_policy_attachment" "admin" {
  instance_arn       = var.instance_arn
  permission_set_arn = aws_ssoadmin_permission_set.admin.arn
  managed_policy_arn = "arn:aws:iam::aws:policy/AdministratorAccess"
}

resource "aws_ssoadmin_managed_policy_attachment" "readonly" {
  instance_arn       = var.instance_arn
  permission_set_arn = aws_ssoadmin_permission_set.readonly.arn
  managed_policy_arn = "arn:aws:iam::aws:policy/ReadOnlyAccess"
}

resource "aws_ssoadmin_account_assignment" "admins" {
  instance_arn       = var.instance_arn
  permission_set_arn = aws_ssoadmin_permission_set.admin.arn
  principal_id       = aws_identitystore_group.admins.group_id
  principal_type     = "GROUP"
  target_id          = var.workload_account_id
  target_type        = "AWS_ACCOUNT"
}

resource "aws_ssoadmin_account_assignment" "developers" {
  instance_arn       = var.instance_arn
  permission_set_arn = aws_ssoadmin_permission_set.readonly.arn
  principal_id       = aws_identitystore_group.developers.group_id
  principal_type     = "GROUP"
  target_id          = var.workload_account_id
  target_type        = "AWS_ACCOUNT"
}
