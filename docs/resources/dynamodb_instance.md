# commvault_dynamodb_instance

Manages a Commvault DynamoDB Instance (cloud account for Amazon DynamoDB backup).

## Example Usage

```hcl
resource "commvault_dynamodb_instance" "example" {
  client_name   = "my-aws-cloud-account"
  instance_name = "MyDynamoDBInstance"
  plan_id       = 42

  credential_name = "my-aws-credential"

  access_node {
    client_id   = 123
    client_name = "my-access-node"
    type        = "CLIENT_ENTITY"
  }
}
```

## Argument Reference

The following arguments are supported:

* `client_name` - (Required, ForceNew) Name of the Commvault cloud account (client) that hosts this DynamoDB instance.
* `instance_name` - (Required) Name for the DynamoDB instance.
* `application_id` - (Optional) Commvault application type ID. Defaults to `134` (Cloud Apps / DynamoDB).
* `use_resource_pool_info` - (Optional, ForceNew) Whether to use a resource pool. Defaults to `false`.
* `plan_id` - (Optional) ID of the plan to associate with this instance.
* `plan_name` - (Optional) Name of the plan. Read back from server after create/update.
* `credential_id` - (Optional) ID of the saved AWS credential.
* `credential_name` - (Optional) Name of the saved AWS credential.
* `credential_type` - (Optional) Credential type code (e.g. `102` for AWS access-key).
* `region_end_points` - (Optional) AWS region endpoint (e.g. `us-east-1`).
* `use_iam_role` - (Optional) Whether to use an IAM role for authentication. Defaults to `false`.
* `access_node` - (Optional) One or more access node blocks. Each block supports:
  * `client_id` - (Required) ID of the access node client.
  * `client_name` - (Required) Name of the access node client.
  * `type` - (Optional) Entity type. One of `CLIENT_ENTITY` or `CLIENTGROUP_ENTITY`. Defaults to `CLIENT_ENTITY`.

## Attributes Reference

In addition to the arguments above, the following attributes are exported:

* `instance_id` - Commvault ID of the DynamoDB instance.
* `client_id` - ID of the cloud account client.

## Import

DynamoDB instances can be imported using the instance ID:

```
terraform import commvault_dynamodb_instance.example <instance_id>
```
