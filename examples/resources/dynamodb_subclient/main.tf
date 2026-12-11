# Create a DynamoDB table group (subclient) for a DynamoDB instance.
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

variable "instance_id" {
  description = "ID of the DynamoDB instance"
  type        = number
}

variable "default_subclient_id" {
  description = "Default subclient ID returned by DynamoDB instance creation; used to resolve the backup set"
  type        = number
}

variable "plan_id" {
  description = "ID of the Commvault plan to associate"
  type        = number
}

resource "commvault_dynamodb_subclient" "example" {
  client_name    = var.client_name
  instance_name  = "DynamoDB"
  instance_id    = var.instance_id
  default_subclient_id = var.default_subclient_id
  subclient_name = "MyTableGroup"
  plan_id        = var.plan_id

  number_of_backup_streams = 2

  content {
    name                = "us-east-1"
    display_name        = "US East (N. Virginia)"
    type                = "REGION"
    all_or_any_children = true
    negation            = false
  }

  content {
    name                = "us-west-2"
    display_name        = "US West (Oregon)"
    type                = "REGION"
    all_or_any_children = true
    negation            = false
  }
}

output "subclient_id" {
  description = "Commvault ID of the created DynamoDB table group"
  value       = commvault_dynamodb_subclient.example.subclient_id
}
