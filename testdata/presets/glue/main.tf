locals {
  name = "example-${var.env}"
}

resource "aws_glue_security_configuration" "this" {
  name = "${local.name}-glue"

  encryption_configuration {
    s3_encryption {
      s3_encryption_mode = "SSE-KMS"
      kms_key_arn        = var.kms_key_arn
    }

    cloudwatch_encryption {
      cloudwatch_encryption_mode = "SSE-KMS"
      kms_key_arn                = var.kms_key_arn
    }

    job_bookmarks_encryption {
      job_bookmarks_encryption_mode = "CSE-KMS"
      kms_key_arn                   = var.kms_key_arn
    }
  }
}

resource "aws_glue_catalog_database" "this" {
  name         = "example_${var.env}_sales"
  location_uri = "s3://${var.data_bucket}/curated/"
}

resource "aws_glue_crawler" "raw" {
  name                   = "${local.name}-sales-raw"
  database_name          = aws_glue_catalog_database.this.name
  role                   = var.glue_role_arn
  schedule               = "cron(0 15 * * ? *)"
  security_configuration = aws_glue_security_configuration.this.name

  s3_target {
    path = "s3://${var.data_bucket}/raw/"
  }

  recrawl_policy {
    recrawl_behavior = "CRAWL_NEW_FOLDERS_ONLY"
  }

  schema_change_policy {
    update_behavior = "LOG"
    delete_behavior = "LOG"
  }
}

resource "aws_glue_job" "curate" {
  name                   = "${local.name}-sales-curate"
  role_arn               = var.glue_role_arn
  glue_version           = "5.0"
  worker_type            = "G.1X"
  number_of_workers      = var.number_of_workers
  timeout                = 120
  max_retries            = 1
  execution_class        = "STANDARD"
  security_configuration = aws_glue_security_configuration.this.name

  command {
    name            = "glueetl"
    script_location = "s3://${var.scripts_bucket}/jobs/curate_sales.py"
  }

  execution_property {
    max_concurrent_runs = 1
  }
}
