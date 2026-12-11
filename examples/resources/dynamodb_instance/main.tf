# Create a DynamoDB instance (cloud account for Amazon DynamoDB backup).
# Configure provider credentials via environment variables:
#   CV_CSIP, CV_USERNAME, CV_PASSWORD

provider "commvault" {
  web_service_url = var.web_service_url
  user_name       = var.user_name
}

variable "web_service_url" {
  description = "Commvault Web Service URL"
  type        = string
}

variable "user_name" {
  description = "Commvault username"
  type        = string
}

variable "client_name" {
  description = "Name of the Commvault cloud account (AWS client)"
  type        = string
}

variable "instance_name" {
  description = "Name for the DynamoDB instance"
  type        = string
  default     = "MyDynamoDBInstance"
}

variable "plan_id" {
  description = "ID of the Commvault plan to associate"
  type        = number
}

variable "credential_name" {
  description = "Name of the saved AWS credential"
  type        = string
}

variable "access_node_id" {
  description = "ID of the access node client"
  type        = number
}

variable "access_node_name" {
  description = "Name of the access node client"
  type        = string
}

resource "commvault_dynamodb_instance" "example" {
  client_name     = var.client_name
  instance_name   = var.instance_name
  plan_id         = var.plan_id
  credential_name = var.credential_name

  access_node {
    client_id   = var.access_node_id
    client_name = var.access_node_name
    type        = "CLIENT_ENTITY"
  }
}

output "instance_id" {
  description = "Commvault ID of the created DynamoDB instance"
  value       = commvault_dynamodb_instance.example.instance_id
}
