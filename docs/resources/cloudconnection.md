---
page_title: "Commvault : commvault_cloudconnection Resource"
subcategory: "Discover"
description: |-
 Use the commvault_cloudconnection resource type to create or delete a cloud connection in the CommCell environment. 
---

# commvault_cloudconnection (Resource)

 Use the commvault_cloudconnection resource type to create or delete a cloud connection in the CommCell environment. 

## Example Usage

**Create an AWS organization cloud connection for all accounts**

```hcl
resource "commvault_cloudconnection" "aws_org" {
  name              = "AWSOrgConnection"
  startdiscoveryjob = "true"
  connectiontype    = "OrganizationLevel"
  cloudtype         = "aws"
  enablediscovery   = "true"

  cloudspecificconfiguration {
    aws {
      regions          = "us-east-1,us-east-2"
      iamroleaccountid = "123456789012"

      organizationconfiguration {
        enableownerdetection = "true"

        ownerdetectionconfiguration {
          identitycenterregion = "us-east-2"
          ownerpermissionsets  = ["Admin", "PowerUser"]
        }

        content {
          discoverallaccounts = "true"
        }
      }
    }
  }
}
```

**Alternative: select specific AWS accounts without owner detection**

```hcl
resource "commvault_cloudconnection" "aws_org_selected_accounts" {
  name              = "AWSOrgConnectionSelected"
  startdiscoveryjob = "true"
  connectiontype    = "OrganizationLevel"
  cloudtype         = "aws"
  enablediscovery   = "true"

  cloudspecificconfiguration {
    aws {
      regions          = "default"
      iamroleaccountid = "123456789012"

      organizationconfiguration {
        enableownerdetection = "false"

        content {
          discoverallaccounts = "false"

          accounts {
            name = "account-1"
            id   = "123456789012"
            email = "ops@company.com"
          }
        }
      }
    }
  }
}
```

## Ordering with a Protection Group

A protection group can refer to a cloud connection. Reference the connection resource instead of repeating its name as a literal; Terraform will then create the connection before the protection group. Add the plan, workloads, and content needed for your protection scenario:

```hcl
resource "commvault_awsprotectiongroup" "aws_org" {
  name = "AWS Organization Protection Group"

  cloudconnection {
    name = commvault_cloudconnection.aws_org.name
  }
}
```

See [`commvault_awsprotectiongroup`](awsprotectiongroup.md) for its full schema and examples.

## Discovery scope versus protection scope

The cloud connection and protection group select different scopes:

- **Cloud connection discovery scope:** provider configuration fields such as AWS `discoverallaccounts`/`accounts`, Azure `discoverallsubscription`/`subscriptions`, and Google `discoverallprojects`/`projects` control which cloud accounts or projects the connection discovers.
- **Protection scope:** `allcloudaccounts` or `cloudaccounts` on a protection group controls which discovered accounts are included in that protection group.
- **Protection content:** the protection group's `content` and `contentfilter` rule groups select or exclude the workloads and resources to protect within those accounts.

These settings are complementary, not duplicate selections. Do not repeat protection content as account discovery, and do not treat discovery as a substitute for configuring the protection group's workloads and content.

## Cloud Connections and Hypervisors

`commvault_cloudconnection` configures a cloud-provider connection and its account discovery settings through the Cloud Connection API. A linked protection group uses that connection and defines its protection-group configuration, such as workloads and content.

This is a different Commvault object from a traditional virtualization hypervisor. For example, `commvault_hypervisor_aws` manages an AWS hypervisor through the Hypervisor API, including its access nodes and authentication settings. A cloud connection does not configure or replace that hypervisor resource, and a hypervisor resource does not configure the cloud connection.

Choose the cloud connection workflow for cloud account or organization discovery and use the hypervisor resource when your workflow requires configuring a virtualization hypervisor. They are separate resources and should only both be configured when the environment requires both objects. See [`commvault_hypervisor_aws`](hypervisor_aws.md).

## Cloud type values

For this resource, use exactly `aws`, `azure`, or `googleCloud` (case-sensitive). These are the cloud types currently accepted by the Cloud Connection create API. The API schema also lists `AMAZON_WEB_SERVICES`, `MICROSOFT_AZURE`, and `none`, but the create API rejects those values. `none` is a default vendor filter for listing cloud connections, not a cloud type to configure here. No other provider type is currently supported by this resource.

## Required creation fields

The provider checks the resolved request before creation; values that are unknown
during planning are checked during apply. Milkyway's create controller requires:

- All types: `name`, `cloudtype` and `cloudspecificconfiguration`.
- AWS: `connectiontype` and `cloudspecificconfiguration.aws.iamroleaccountid` (digits only). For `OrganizationLevel`, configure `organizationconfiguration.content` with either `discoverallaccounts = "true"` or a non-empty `accounts` list, but not both. The create controller does not require `credentials.credentialid` for AWS; authentication requirements depend on the deployment.
- Azure and Google Cloud: `credentials.credentialid`. When an Azure block is provided, it needs `environment` and either `discoverallsubscription = "true"` or a non-empty `subscriptions` list; it also needs `tenantid` and `tenantname` unless `iscustomconfig = "true"`. When a Google Cloud block is provided, it needs either `discoverallprojects = "true"` or a non-empty `projects` list.

AWS `CloudAccountLevel` connections do not require organization configuration. For an AWS organization, owner detection, when enabled, requires both IAM Identity Center region and at least one nonblank owner permission set. The controller checks Azure and Google Cloud nested fields only if their respective block is present; configure the matching block for discovery and confirm deployment-specific requirements with your administrator.

## Access nodes

`accessnodetype` accepts `SERVER` or `SERVER_GROUP`. Milkyway passes `id` and `name` to the corresponding client or client-group entity. It also passes `displayname` for servers, but not for groups. The provider does not resolve or compare these identifiers; server-side precedence and behavior for mismatched values are not established. Use matching identifiers from your CommCell and verify the resulting association.


<!-- schema generated by tfplugindocs -->
## Schema

### Optional

- `accessnodes` (Block Set) List of servers and server groups to use to access the cloud connection. (see [below for nested schema](#nestedblock--accessnodes))
- `cloudspecificconfiguration` (Block List) Configuration settings specific to the connections cloud type. (see [below for nested schema](#nestedblock--cloudspecificconfiguration))
- `cloudtype` (String) Cloud type for the connection. Supported values: aws, azure, googleCloud.
- `connectiontype` (String) Type of the cloud connection. [CloudAccountLevel, OrganizationLevel]. Required for AWS connections.
- `credentials` (Block List) Credentials for cloud connections (see [below for nested schema](#nestedblock--credentials))
- `displayname` (String) Display name of the cloud connection.
- `enablediscovery` (String) Indicates whether the user wants to discover resources with the new cloud connection
- `name` (String) Name of the cloud connection.
- `startdiscoveryjob` (String) Indicates whether the user wants to start the discovery job with the modification

### Read-Only

- `id` (String) The ID of this resource.

<a id="nestedblock--accessnodes"></a>
### Nested Schema for `accessnodes`

Optional:

- `accessnodetype` (String) Type of access node item [SERVER, SERVER_GROUP]
- `displayname` (String) Display name sent for SERVER entries; not used for SERVER_GROUP entries.
- `id` (Number) Numeric client or client-group ID sent to the server.
- `name` (String) Client or client-group name sent to the server.


<a id="nestedblock--cloudspecificconfiguration"></a>
### Nested Schema for `cloudspecificconfiguration`

Optional:

- `aws` (Block List) AWS specific cloud connection configuration. (see [below for nested schema](#nestedblock--cloudspecificconfiguration--aws))
- `azure` (Block List) Azure specific cloud connection configuration. (see [below for nested schema](#nestedblock--cloudspecificconfiguration--azure))
- `googlecloud` (Block List) Google Cloud specific cloud connection configuration. (see [below for nested schema](#nestedblock--cloudspecificconfiguration--googlecloud))

<a id="nestedblock--cloudspecificconfiguration--aws"></a>
### Nested Schema for `cloudspecificconfiguration.aws`

Optional:

- `iamroleaccountid` (String) ID of the AWS account which contains the IAM role to assume for authentication.
- `organizationconfiguration` (Block List) Configuration for AWS Organization cloud connection. (see [below for nested schema](#nestedblock--cloudspecificconfiguration--aws--organizationconfiguration))
- `regions` (String) List of AWS regions to connect to.

<a id="nestedblock--cloudspecificconfiguration--aws--organizationconfiguration"></a>
### Nested Schema for `cloudspecificconfiguration.aws.organizationconfiguration`

Optional:

- `content` (Block List) Content for AWS Organization cloud connection. (see [below for nested schema](#nestedblock--cloudspecificconfiguration--aws--organizationconfiguration--content))
- `enableownerdetection` (String) Enable owner detection for AWS accounts in the organization.
- `ownerdetectionconfiguration` (Block List) Owner discovery configuration. (see [below for nested schema](#nestedblock--cloudspecificconfiguration--aws--organizationconfiguration--ownerdetectionconfiguration))

<a id="nestedblock--cloudspecificconfiguration--aws--organizationconfiguration--content"></a>
### Nested Schema for `cloudspecificconfiguration.aws.organizationconfiguration.content`

Optional:

- `accounts` (Block Set) List of AWS accounts (see [below for nested schema](#nestedblock--cloudspecificconfiguration--aws--organizationconfiguration--content--accounts))
- `discoverallaccounts` (String) Discover all accounts in the AWS organization

<a id="nestedblock--cloudspecificconfiguration--aws--organizationconfiguration--content--accounts"></a>
### Nested Schema for `cloudspecificconfiguration.aws.organizationconfiguration.content.accounts`

Optional:

- `email` (String) email for cloud account
- `id` (String) cloud account id
- `name` (String) cloud account name
- `uuid` (String) The globally unique identifier for the account



<a id="nestedblock--cloudspecificconfiguration--aws--organizationconfiguration--ownerdetectionconfiguration"></a>
### Nested Schema for `cloudspecificconfiguration.aws.organizationconfiguration.ownerdetectionconfiguration`

Required:

- `identitycenterregion` (String) Region code of the region in which IAM Identity Center service is enabled in the AWS organization.
- `ownerpermissionsets` (Set of String) List of IAM Identity center permission sets that identify account owners.




<a id="nestedblock--cloudspecificconfiguration--azure"></a>
### Nested Schema for `cloudspecificconfiguration.azure`

Optional:

- `discoverallsubscription` (String) Automatically discover future subscription in Azure tenant.
- `environment` (String) Azure environment
- `iscustomconfig` (String) Flag to indicate if custom configuration is used.
- `subscriptions` (Block Set) List of Azure Subscriptions (see [below for nested schema](#nestedblock--cloudspecificconfiguration--azure--subscriptions))
- `tenantid` (String) Azure Tenant Id
- `tenantname` (String) Azure Tenant Name

<a id="nestedblock--cloudspecificconfiguration--azure--subscriptions"></a>
### Nested Schema for `cloudspecificconfiguration.azure.subscriptions`

Optional:

- `email` (String) email for cloud account
- `id` (String) cloud account id
- `name` (String) cloud account name
- `uuid` (String) The globally unique identifier for the account



<a id="nestedblock--cloudspecificconfiguration--googlecloud"></a>
### Nested Schema for `cloudspecificconfiguration.googlecloud`

Optional:

- `discoverallprojects` (String) Automatically discover future projects associated with the service account.
- `projects` (Block Set) List of Google Cloud projects. (see [below for nested schema](#nestedblock--cloudspecificconfiguration--googlecloud--projects))
- `serviceaccount` (String) Service Account email address

<a id="nestedblock--cloudspecificconfiguration--googlecloud--projects"></a>
### Nested Schema for `cloudspecificconfiguration.googlecloud.projects`

Optional:

- `email` (String) email for cloud account
- `id` (String) cloud account id
- `name` (String) cloud account name
- `uuid` (String) The globally unique identifier for the account




<a id="nestedblock--credentials"></a>
### Nested Schema for `credentials`

Optional:

- `credentialid` (Number) ID of the saved credentials.
- `credentialtype` (String) Type of credential to be used to access cloud connection. [AWS_STS_ASSUME_ROLE, AWS_IAM_ROLE]
