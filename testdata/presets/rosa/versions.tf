terraform {
  required_version = ">= 1.17.0"

  required_providers {
    rhcs = {
      source  = "terraform-redhat/rhcs"
      version = "~> 1.7.14"
    }
  }
}

# Authenticates to OpenShift Cluster Manager with a Red Hat service account
# (RHCS_CLIENT_ID / RHCS_CLIENT_SECRET), not with AWS credentials.
provider "rhcs" {}
