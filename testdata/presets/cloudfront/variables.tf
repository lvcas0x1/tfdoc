variable "aliases" {
  type        = list(string)
  description = "Alternate domain names of the distribution."
}

variable "primary_origin_domain" {
  type        = string
  description = "Regional domain name of the primary S3 origin bucket."
}

variable "secondary_origin_domain" {
  type        = string
  description = "Regional domain name of the secondary S3 origin bucket."
}

variable "cache_policy_id" {
  type        = string
  description = "Cache policy of the default cache behavior."
}

variable "acm_certificate_arn" {
  type        = string
  description = "ACM certificate in us-east-1 for the alternate domain names."
}

variable "web_acl_arn" {
  type        = string
  description = "AWS WAF web ACL (scope CLOUDFRONT) to associate."
}
