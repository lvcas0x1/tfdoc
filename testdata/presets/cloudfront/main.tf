resource "aws_cloudfront_origin_access_control" "static" {
  name                              = "example-prod-static"
  origin_access_control_origin_type = "s3"
  signing_behavior                  = "always"
  signing_protocol                  = "sigv4"
}

resource "aws_cloudfront_distribution" "static" {
  enabled             = true
  comment             = "example-prod static site"
  aliases             = var.aliases
  default_root_object = "index.html"
  price_class         = "PriceClass_200"
  http_version        = "http2and3"
  is_ipv6_enabled     = true
  web_acl_id          = var.web_acl_arn

  origin {
    origin_id                = "primary"
    domain_name              = var.primary_origin_domain
    origin_access_control_id = aws_cloudfront_origin_access_control.static.id
  }

  origin {
    origin_id                = "secondary"
    domain_name              = var.secondary_origin_domain
    origin_access_control_id = aws_cloudfront_origin_access_control.static.id
  }

  # Fail over to the secondary bucket when the primary returns server errors.
  origin_group {
    origin_id = "static-failover"

    failover_criteria {
      status_codes = [500, 502, 503, 504]
    }

    member {
      origin_id = "primary"
    }

    member {
      origin_id = "secondary"
    }
  }

  default_cache_behavior {
    target_origin_id       = "static-failover"
    viewer_protocol_policy = "redirect-to-https"
    allowed_methods        = ["GET", "HEAD"]
    cached_methods         = ["GET", "HEAD"]
    cache_policy_id        = var.cache_policy_id
    compress               = true
  }

  restrictions {
    geo_restriction {
      restriction_type = "whitelist"
      locations        = ["JP"]
    }
  }

  viewer_certificate {
    acm_certificate_arn      = var.acm_certificate_arn
    ssl_support_method       = "sni-only"
    minimum_protocol_version = "TLSv1.2_2021"
  }
}
