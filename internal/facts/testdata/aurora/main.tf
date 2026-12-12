variable "instances" {
  type = map(string)
}

resource "aws_rds_cluster" "main" {
  cluster_identifier = "example"
}

resource "aws_rds_cluster_instance" "this" {
  for_each           = var.instances
  cluster_identifier = aws_rds_cluster.main.id
  availability_zone  = each.value
}

resource "aws_rds_cluster_instance" "unpinned" {
  count              = var.unpinned
  cluster_identifier = aws_rds_cluster.main.id
}

variable "unpinned" {
  type    = number
  default = 0
}
