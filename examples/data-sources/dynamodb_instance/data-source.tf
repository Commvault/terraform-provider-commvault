# Look up an existing DynamoDB instance by ID.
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

variable "instance_id" {
  description = "ID of the DynamoDB instance to look up"
  type        = number
}

data "commvault_dynamodb_instance" "example" {
  instance_id = var.instance_id
}

output "instance_name" {
  value = data.commvault_dynamodb_instance.example.instance_name
}

output "plan_id" {
  value = data.commvault_dynamodb_instance.example.plan_id
}
