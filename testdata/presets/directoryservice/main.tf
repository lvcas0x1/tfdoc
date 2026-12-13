resource "aws_directory_service_directory" "corp" {
  name                                 = "corp.example.com"
  short_name                           = "CORP"
  description                          = "Shared directory for prod Windows workloads"
  password                             = var.admin_password
  type                                 = "MicrosoftAD"
  edition                              = "Enterprise"
  desired_number_of_domain_controllers = 2
  enable_sso                           = false
  enable_directory_data_access         = false

  vpc_settings {
    vpc_id     = var.vpc_id
    subnet_ids = var.subnet_ids
  }
}

# Multi-Region replication (Enterprise Edition only).
resource "aws_directory_service_region" "dr" {
  directory_id                         = aws_directory_service_directory.corp.id
  region_name                          = "ap-northeast-3"
  desired_number_of_domain_controllers = 2

  vpc_settings {
    vpc_id     = var.dr_vpc_id
    subnet_ids = var.dr_subnet_ids
  }
}

resource "aws_directory_service_log_subscription" "corp" {
  directory_id   = aws_directory_service_directory.corp.id
  log_group_name = "/aws/directoryservice/corp"
}

resource "aws_directory_service_conditional_forwarder" "onprem" {
  directory_id       = aws_directory_service_directory.corp.id
  remote_domain_name = "onprem.example.local"
  dns_ips            = var.onprem_dns_ips
}
