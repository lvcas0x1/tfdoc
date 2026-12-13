resource "aws_route53_zone" "public" {
  name                        = var.domain
  comment                     = "example-prod public zone"
  enable_accelerated_recovery = false
}

resource "aws_route53_health_check" "primary" {
  type              = "HTTPS"
  fqdn              = var.primary_alb.dns_name
  port              = 443
  resource_path     = "/health"
  request_interval  = 30
  failure_threshold = 3
}

# Failover pair: traffic moves to the DR region when the primary health check fails.
resource "aws_route53_record" "www_primary" {
  zone_id         = aws_route53_zone.public.zone_id
  name            = "www.${var.domain}"
  type            = "A"
  set_identifier  = "primary"
  health_check_id = aws_route53_health_check.primary.id

  failover_routing_policy {
    type = "PRIMARY"
  }

  alias {
    name                   = var.primary_alb.dns_name
    zone_id                = var.primary_alb.zone_id
    evaluate_target_health = true
  }
}

resource "aws_route53_record" "www_secondary" {
  zone_id        = aws_route53_zone.public.zone_id
  name           = "www.${var.domain}"
  type           = "A"
  set_identifier = "secondary"

  failover_routing_policy {
    type = "SECONDARY"
  }

  alias {
    name                   = var.secondary_alb.dns_name
    zone_id                = var.secondary_alb.zone_id
    evaluate_target_health = true
  }
}

resource "aws_route53_record" "txt_verification" {
  zone_id = aws_route53_zone.public.zone_id
  name    = var.domain
  type    = "TXT"
  ttl     = 300
  records = ["example-verification=abc123"]
}
