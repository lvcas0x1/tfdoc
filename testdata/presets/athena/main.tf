resource "aws_athena_workgroup" "this" {
  name  = "example-${var.env}-analytics"
  state = "ENABLED"

  configuration {
    enforce_workgroup_configuration    = true
    publish_cloudwatch_metrics_enabled = true
    bytes_scanned_cutoff_per_query     = var.bytes_scanned_cutoff

    engine_version {
      selected_engine_version = "Athena engine version 3"
    }

    result_configuration {
      output_location = "s3://${var.results_bucket}/results/"

      encryption_configuration {
        encryption_option = "SSE_KMS"
        kms_key_arn       = var.kms_key_arn
      }

      acl_configuration {
        s3_acl_option = "BUCKET_OWNER_FULL_CONTROL"
      }
    }
  }
}

resource "aws_athena_database" "this" {
  name   = "example_${var.env}_logs"
  bucket = var.results_bucket

  encryption_configuration {
    encryption_option = "SSE_KMS"
    kms_key           = var.kms_key_arn
  }
}
