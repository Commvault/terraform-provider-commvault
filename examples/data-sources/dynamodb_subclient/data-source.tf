# Look up an existing DynamoDB subclient (table group) by ID.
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

variable "subclient_id" {
  description = "ID of the DynamoDB subclient (table group) to look up"
  type        = number
}

data "commvault_dynamodb_subclient" "example" {
  subclient_id = var.subclient_id
}

output "subclient_name" {
  value = data.commvault_dynamodb_subclient.example.subclient_name
}

output "plan_id" {
  value = data.commvault_dynamodb_subclient.example.plan_id
}

output "content" {
  value = data.commvault_dynamodb_subclient.example.content
}
