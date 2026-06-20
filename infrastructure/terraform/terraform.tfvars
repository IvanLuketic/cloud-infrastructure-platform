aws_region          = "eu-central-1"
environment_name    = "cloudops-dev"
vpc_cidr            = "10.0.0.0/16"
cluster_version     = "1.28"
node_group_desired_size = 2
node_group_min_size     = 1
node_group_max_size     = 10
rds_instance_class     = "db.t3.medium"
rds_allocated_storage  = 20
enable_redis           = true
enable_s3_bucket       = true

tags = {
  ManagedBy = "CloudOps"
  Terraform = "true"
  Project   = "CloudOps-Platform"
}
