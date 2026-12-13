workloads_ou_arn             = "arn:aws:organizations::111122223333:ou/o-exampleorgid/ou-ab12-workload1"
identity_center_baseline_arn = "arn:aws:controltower:ap-northeast-1:111122223333:enabledbaseline/XAHCR4CJTSI4W07MZ"

landing_zone_manifest = {
  governedRegions  = ["ap-northeast-1", "ap-northeast-3"]
  accessManagement = { enabled = true }
  backup           = { enabled = false }
  centralizedLogging = {
    enabled   = true
    accountId = "222233334444"
    configurations = {
      loggingBucket       = { retentionDays = 365 }
      accessLoggingBucket = { retentionDays = 3650 }
    }
  }
  config = {
    enabled   = true
    accountId = "333344445555"
    configurations = {
      loggingBucket       = { retentionDays = 365 }
      accessLoggingBucket = { retentionDays = 3650 }
    }
  }
  securityRoles = {
    enabled   = true
    accountId = "333344445555"
  }
}
