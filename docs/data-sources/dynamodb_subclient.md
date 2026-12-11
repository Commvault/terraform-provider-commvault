# commvault_dynamodb_subclient (Data Source)

Use this data source to look up a Commvault DynamoDB subclient (table group) by its ID.

## Example Usage

```hcl
data "commvault_dynamodb_subclient" "example" {
  subclient_id = 1942
}

output "subclient_name" {
  value = data.commvault_dynamodb_subclient.example.subclient_name
}
```

## Argument Reference

The following arguments are supported:

* `subclient_id` - (Required) Commvault ID of the DynamoDB subclient (table group).

## Attributes Reference

The following attributes are exported:

* `subclient_name` - Name of the table group.
* `instance_name` - Name of the DynamoDB instance.
* `instance_id` - ID of the DynamoDB instance.
* `client_name` - Name of the cloud account.
* `client_id` - ID of the cloud account client.
* `plan_id` - ID of the associated plan.
* `plan_name` - Name of the associated plan.
* `number_of_backup_streams` - Number of parallel backup streams.
* `temporary_read_throughput` - Temporary read throughput for backup.
* `content` - List of content entries. Each entry contains:
  * `display_name` - Display name of the content entry.
  * `name` - Name of the table or region.
  * `path` - Path of the table.
  * `type` - Content type (`Table`, `TableRule`, or `REGION`).
  * `all_or_any_children` - Whether all or any children are selected.
  * `negation` - Whether the content entry is excluded.
