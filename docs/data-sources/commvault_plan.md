---
page_title: "commvault_plan Data Source"
subcategory: ""
description: |-
  
---

# commvault_plan (Data Source)

Looks up an existing plan by name and returns its ID. The plan must be visible to the configured provider account; this data source does not create it.

```hcl
data "commvault_plan" "example" {
  name = "existing-plan"
}
```


## Schema

### Required

- `name` (String)

### Read-Only

- `id` (String) The ID of this resource.


