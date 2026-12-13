resource "aws_iam_account_password_policy" "this" {
  minimum_password_length        = 14
  require_lowercase_characters   = true
  require_uppercase_characters   = true
  require_numbers                = true
  require_symbols                = true
  allow_users_to_change_password = true
  max_password_age               = 90
  password_reuse_prevention      = 24
  hard_expiry                    = false
}

resource "aws_iam_policy" "boundary" {
  name        = var.permissions_boundary_name
  description = "Permissions boundary for roles created by the platform team."
  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect   = "Deny"
      Action   = ["iam:DeleteRolePermissionsBoundary", "organizations:*"]
      Resource = "*"
    }]
  })
}

resource "aws_iam_role" "deploy" {
  name                 = "example-prod-deploy"
  description          = "Assumed by the CI pipeline to deploy Terraform."
  max_session_duration = 3600
  permissions_boundary = "arn:aws:iam::${var.account_id}:policy/${var.permissions_boundary_name}"
  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Action    = "sts:AssumeRoleWithWebIdentity"
      Principal = { Federated = var.ci_oidc_provider_arn }
    }]
  })
}

resource "aws_iam_role_policy_attachment" "deploy_readonly" {
  role       = aws_iam_role.deploy.name
  policy_arn = "arn:aws:iam::aws:policy/ReadOnlyAccess"
}
