---
page_title: " Commvault : commvault_company Resource"
subcategory: "Company"
description: |-
  Use the commvault_company resource type to create or delete a Company in the Commcell environment.
---

# commvault_company (Resource)

Use the commvault_company resource type to create or delete a Company in the Commcell environment.

## Deletion authorization

Depending on Commvault authorization settings, deleting a company may require administrator authorization. Commvault may report: "Delete requires authorization - An email will be sent to the administrators." Terraform displays the API error during destroy and retains the resource in state when deletion is not confirmed. Follow your administrator's authorization process before retrying. The provider deactivates the company before requesting deletion, so the company may remain deactivated while authorization is pending.

## Syntax

```
resource "commvault_company" "<local name>"{
	company_name = "<Company Name>"
	email = "<Email ID>"
	contact_name = "<Contact Name>"
	company_alias = "<Company Alias>"
	plans =  [“<Plan name1>”,”<Plan name2>”]
	associated_smtp = “<SMTP Server>”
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
	plans =  [“Plan1”,”Plan2”]
	associated_smtp = “SMTP_Server”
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
- **plans** (Set of String) Specifies the data protection plans the tenant administrator can choose from. Defaults to an empty set; when omitted, the provider sends an empty `planDetails` list.
- **company_id** (Number) Numeric ID of the parent company under which to create this company. The parent must have **Allow to Manage Other Companies** enabled; otherwise, the creation request is rejected. The provider sends the ID as the `operatorCompanyId` header, which switches the request to that company's operator context. It defaults to `0`, which does not switch operator-company context. This argument is used during creation; the provider does not update the parent of an existing company.
- **id** (String) The ID of this resource.

If a previous failed creation left resource ID `0` in Terraform state, refresh clears that invalid ID and Terraform plans to create the company again. Check Commvault for an existing company before applying, because the original request might have created it despite returning an invalid response. This recovery does not change the separate `company_id` argument.
