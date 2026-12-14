---
page_title: " Commvault : commvault_company Resource"
subcategory: "Company"
description: |-
  Use the commvault_company resource type to create or delete a Company in the Commcell environment.
---

# commvault_company (Resource)

Use the commvault_company resource type to create or delete a Company in the Commcell environment.

## Company deletion

Before destroying a company, inventory its users, child companies, plans, protected workloads, storage, and other associated resources in Commvault. Decide with your Commvault administrator what must be retained, moved, or removed, and verify any retention or legal-hold requirements. The provider does not inventory, disassociate, or reassign these resources itself. Terraform can order separately managed resources only when their dependencies are represented in its configuration; it cannot manage resources outside its state.

On destroy, the provider first requests company deactivation with backup, login, and restore disabled. If that succeeds, it calls `DELETE /Organization/{id}`. Commvault handles subsequent cleanup; the provider does not wait for or verify completion. A successful API response causes Terraform to remove the company from state, even if server-side deletion is still pending. Check the company and its associated resources in Commvault afterward. Company read does not detect a company deleted outside Terraform.

Company-owned resources, including plans, are generally cleaned up in the background, while shared resources are preserved and child companies are reassigned. Deletion is subject to prerequisites and may be delayed or blocked; confirm the outcome in your environment, as this behavior has not been verified on a live CommServe.

### Authorization and failures

The API requires the **Delete Company** permission. Depending on Commvault authorization settings, deletion may also require administrator authorization. Commvault may report: "Delete requires authorization - An email will be sent to the administrators." Terraform displays the API error and retains the resource in state on a failed request. The company may already be deactivated, and a failure does not guarantee that no server-side changes occurred. Check its status and resolve the reported error or authorization before retrying.

## Syntax

```
resource "commvault_company" "<local name>"{
	company_name = "<Company Name>"
	email = "<Email ID>"
	contact_name = "<Contact Name>"
	company_alias = "<Company Alias>"
	plans = toset(["<Plan name1>", "<Plan name2>"])
	associated_smtp = "<SMTP Server>"
	send_email = <Boolean values: true or false>
}

```

## Example Usage

```
resource "commvault_company" "Company1"{
	company_name = "CompanyName"
	email = "DemoCompany@company.com"
	contact_name = "ContactName"
	company_alias = "CompanyAlias"
	plans = toset(["Plan1", "Plan2"])
	associated_smtp = "SMTP_Server"
	send_email = false
}

```

### Required

- **company_name** (String) Specifies the name of the Company.
- **email** (String) Specifies Email address for the tenant administrator.
- **contact_name** (String) Specifies Name of the tenant administrator.
- **company_alias** (String) Specifies the Alias name for the company.

### Optional

- **associated_smtp** (String) Specifies the SMTP address of the company. Defaults to an empty string; when omitted, the provider sends an empty string in the `emailDomainNames` request field.
- **send_email** (Boolean) Specifies whether Commvault sends a welcome email to the primary contact (`email`) when the company is created. Defaults to `false`.
- **plans** (Set of String) Plan names sent when the company is created. Terraform accepts list syntax for sets; `toset([...])` makes the set explicit. Defaults to an empty set; when omitted, the provider sends an empty `planDetails` list. Changing this argument on an existing company returns an error.
- **company_id** (Number) Numeric ID of the parent company under which to create this company. The parent must have **Allow to Manage Other Companies** enabled; otherwise, the creation request is rejected. The provider sends the ID as the `operatorCompanyId` header, which switches the request to that company's operator context. It defaults to `0`, which does not switch operator-company context. This argument is used during creation; the provider does not update the parent of an existing company.
- **id** (String) The ID of this resource.

If a previous failed creation left resource ID `0` in Terraform state, refresh clears that invalid ID and Terraform plans to create the company again. Check Commvault for an existing company before applying, because the original request might have created it despite returning an invalid response. This recovery does not change the separate `company_id` argument.

## Plan associations and drift

The provider sends plan names only when creating the company. It does not read company properties or plan associations back from Commvault, so Terraform cannot detect plans being renamed, removed, or disassociated outside Terraform and does not notify tenant administrators. Commvault's behavior and notifications in those cases are not verified. Check the current associations in Commvault; the [`commvault_plan` data source](../data-sources/commvault_plan.md) can look up an existing plan by name.

Changes to `plans` on an existing company fail during apply and do not update Commvault. Manage associations in Commvault instead. Company updates for other arguments are also not implemented: Terraform may report success without updating Commvault.
