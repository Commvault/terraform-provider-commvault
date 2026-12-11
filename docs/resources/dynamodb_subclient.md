# commvault_dynamodb_subclient

Manages a Commvault DynamoDB table group (subclient) for a DynamoDB instance.

## Example Usage

```hcl
resource "commvault_dynamodb_subclient" "example" {
  client_name    = "my-aws-cloud-account"
  instance_name  = "MyDynamoDBInstance"
  instance_id    = commvault_dynamodb_instance.example.instance_id
  backupset_id   = 1234
  subclient_name = "MyTableGroup"
  plan_id        = 42

  content {
    name                = "us-east-1"
    type                = "REGION"
    all_or_any_children = true
    negation            = false
  }
}
```

## Argument Reference

The following arguments are supported:

* `client_name` - (Required, ForceNew) Name of the Commvault cloud account.
* `instance_name` - (Required, ForceNew) Name of the DynamoDB instance.
* `instance_id` - (Required) Commvault ID of the DynamoDB instance.
* `backupset_id` - (Required) ID of the backup set (typically `defaultBackupSet`) for the instance.
* `subclient_name` - (Required) Name of the DynamoDB table group (subclient).
* `display_name` - (Optional) Display name of the cloud account. Computed if not set.
* `application_id` - (Optional) Commvault application type ID. Defaults to `134`.
* `plan_id` - (Optional) ID of the plan to associate with this table group.
* `plan_name` - (Optional) Name of the plan. Read back from server after create/update.
* `number_of_backup_streams` - (Optional) Number of parallel backup streams.
* `temporary_read_throughput` - (Optional) Temporary read throughput for DynamoDB backup operations.
* `content` - (Required) One or more content blocks defining tables or regions to include. Each block supports:
  * `name` - (Required) Name of the table or region identifier.
  * `type` - (Required) Content type: `Table`, `TableRule`, or `REGION`.
  * `display_name` - (Optional) Display name of the content entry.
  * `path` - (Optional) Path of the table (region name when `type` is `Table`).
  * `all_or_any_children` - (Optional) Whether all or any children should be selected. Defaults to `true`.
  * `negation` - (Optional) Whether to exclude this content entry. Defaults to `false`.

## Attributes Reference

In addition to the arguments above, the following attributes are exported:

* `subclient_id` - Commvault ID of the subclient.
* `client_id` - ID of the cloud account client.

## Import

DynamoDB subclients can be imported using the subclient ID:

```
terraform import commvault_dynamodb_subclient.example <subclient_id>
```
