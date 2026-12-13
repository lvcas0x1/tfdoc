domain = "example.com"

primary_alb = {
  dns_name = "example-prod-alb-123456789.ap-northeast-1.elb.amazonaws.com"
  zone_id  = "Z14GRHDCWA56QT"
}

secondary_alb = {
  dns_name = "example-dr-alb-987654321.ap-northeast-3.elb.amazonaws.com"
  zone_id  = "Z5LXEXXYW11ES"
}
