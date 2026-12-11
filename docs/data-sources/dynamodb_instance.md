# commvault_dynamodb_instance (Data Source)

Use this data source to look up a Commvault DynamoDB instance by its ID.

## Example Usage

```hcl
data "commvault_dynamodb_instance" "example" {
  instance_id = 778
}

output "instance_name" {
  value = data.commvault_dynamodb_instance.example.instance_name
}
```

## Argument Reference

The following arguments are supported:

* `instance_id` - (Required) Commvault ID of the DynamoDB instance.

## Attributes Reference

The following attributes are exported:

* `instance_name` - Name of the DynamoDB instance.
* `client_name` - Name of the cloud account client.
* `client_id` - ID of the cloud account client.
* `plan_id` - ID of the associated plan.
* `plan_name` - Name of the associated plan.
* `credential_id` - ID of the credential used for AWS authentication.
* `credential_name` - Name of the credential.
* `region_end_points` - AWS region endpoint.
* `use_iam_role` - Whether IAM role authentication is used.
* `access_node` - List of access nodes. Each entry contains:
  * `client_id` - ID of the access node client.
  * `client_name` - Name of the access node client.
  * `type` - Entity type (`CLIENT_ENTITY` or `CLIENTGROUP_ENTITY`).
