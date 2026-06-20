terraform {
  required_version = ">= 1.0"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.0"
    }
  }
}

provider "aws" {
  region = var.aws_region
}

variable "aws_region" {
  description = "AWS region"
  type        = string
  default     = "eu-central-1"
}

variable "environment_name" {
  description = "Name of the environment"
  type        = string
  default     = "cloudops-dev"
}

variable "vpc_cidr" {
  description = "VPC CIDR block"
  type        = string
  default     = "10.0.0.0/16"
}

# VPC Module
module "vpc" {
  source  = "terraform-aws-modules/vpc/aws"
  version = "5.0.0"

  name = "-vpc"
  cidr = var.vpc_cidr

  azs             = ["eu-central-1a", "eu-central-1b", "eu-central-1c"]
  private_subnets = ["10.0.1.0/24", "10.0.2.0/24", "10.0.3.0/24"]
  public_subnets  = ["10.0.101.0/24", "10.0.102.0/24", "10.0.103.0/24"]

  enable_nat_gateway = true
  enable_vpn_gateway = false
  enable_dns_hostnames = true

  tags = {
    Environment = var.environment_name
    ManagedBy   = "CloudOps"
    Terraform   = "true"
  }
}

# EKS Cluster Module
module "eks" {
  source  = "terraform-aws-modules/eks/aws"
  version = "19.0.0"

  cluster_name    = "-eks"
  cluster_version = "1.28"

  vpc_id     = module.vpc.vpc_id
  subnet_ids = module.vpc.private_subnets

  node_groups = {
    main = {
      desired_capacity = 2
      max_capacity     = 10
      min_capacity     = 1

      instance_types = ["t3.medium", "t3.large"]

      k8s_labels = {
        Environment = var.environment_name
        NodeGroup   = "main"
        ManagedBy   = "CloudOps"
      }

      additional_tags = {
        Name        = "-node-group"
        Environment = var.environment_name
        ManagedBy   = "CloudOps"
      }
    }
  }

  tags = {
    Environment = var.environment_name
    ManagedBy   = "CloudOps"
    Terraform   = "true"
  }
}

# RDS PostgreSQL Module
module "rds" {
  source  = "terraform-aws-modules/rds/aws"
  version = "6.0.0"

  identifier = "-rds"

  engine               = "postgres"
  engine_version       = "15.3"
  family               = "postgres15"
  major_engine_version = "15"

  instance_class = "db.t3.medium"

  allocated_storage     = 20
  max_allocated_storage = 100
  storage_encrypted     = true

  db_name  = "cloudops"
  username = "admin"
  password = random_password.db_master.result

  vpc_security_group_ids = [aws_security_group.rds.id]
  subnet_ids             = module.vpc.private_subnets

  skip_final_snapshot = true

  tags = {
    Environment = var.environment_name
    ManagedBy   = "CloudOps"
    Terraform   = "true"
  }
}

resource "random_password" "db_master" {
  length  = 16
  special = false
}

resource "aws_security_group" "rds" {
  name_prefix = "-rds-sg"
  vpc_id      = module.vpc.vpc_id

  ingress {
    from_port   = 5432
    to_port     = 5432
    protocol    = "tcp"
    cidr_blocks = [module.vpc.vpc_cidr_block]
  }

  tags = {
    Environment = var.environment_name
    ManagedBy   = "CloudOps"
    Terraform   = "true"
  }
}

# S3 Bucket for Terraform State
resource "aws_s3_bucket" "terraform_state" {
  bucket = "-terraform-state"
  
  tags = {
    Environment = var.environment_name
    ManagedBy   = "CloudOps"
  }
}

resource "aws_s3_bucket_versioning" "terraform_state" {
  bucket = aws_s3_bucket.terraform_state.id
  versioning_configuration {
    status = "Enabled"
  }
}

# Outputs
output "vpc_id" {
  value = module.vpc.vpc_id
}

output "eks_cluster_endpoint" {
  value = module.eks.cluster_endpoint
}

output "eks_cluster_name" {
  value = module.eks.cluster_name
}

output "rds_endpoint" {
  value = module.rds.db_instance_address
}

output "rds_password" {
  value     = random_password.db_master.result
  sensitive = true
}

output "s3_bucket_name" {
  value = aws_s3_bucket.terraform_state.id
}
