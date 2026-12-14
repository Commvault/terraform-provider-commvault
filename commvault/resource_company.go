package commvault

import (
	"fmt"
	"log"
	"strconv"

	"terraform-provider-commvault/commvault/handler"

	"github.com/hashicorp/terraform-plugin-sdk/helper/schema"
)

func resourceCompany() *schema.Resource {
	return &schema.Resource{
		Create: resourceCompanyCreate,
		Read:   resourceCompanyRead,
		Update: resourceCompanyUpdate,
		Delete: resourceCompanyDelete,

		Schema: map[string]*schema.Schema{
			"company_name": &schema.Schema{
				Type:        schema.TypeString,
				Required:    true,
				Description: "Specifies the name of the Company.",
			},
			"email": &schema.Schema{
				Type:        schema.TypeString,
				Required:    true,
				Description: "Specifies Email address for the tenant administrator.",
			},
			"contact_name": &schema.Schema{
				Type:        schema.TypeString,
				Required:    true,
				Description: "Specifies Name of the tenant administrator.",
			},
			"plans": &schema.Schema{
				Type:        schema.TypeSet,
				Optional:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Description: "Plan names to associate during company creation. Changes to plans on an existing company are not supported.",
			},
			"company_alias": &schema.Schema{
				Type:        schema.TypeString,
				Required:    true,
				Description: "Specifies the Alias name for the company.",
			},
			"associated_smtp": &schema.Schema{
				Type:        schema.TypeString,
				Optional:    true,
				Description: "Specifies the SMTP address of the company.",
			},
			"send_email": &schema.Schema{
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Specifies whether Commvault sends a welcome email to the primary contact when the company is created.",
			},
			"company_id": &schema.Schema{
				Type:        schema.TypeInt,
				Optional:    true,
				Default:     0,
				Description: "Specifies the numeric ID of the parent company for creation. The parent must have Allow to Manage Other Companies enabled. Defaults to 0, which does not switch operator-company context.",
			},
		},
	}
}

func resourceCompanyCreate(d *schema.ResourceData, m interface{}) error {
	var createCompanyReq handler.CreateCompanyReq
	createCompanyReq.OrganizationInfo.Organization.ConnectName = d.Get("company_name").(string)
	createCompanyReq.OrganizationInfo.Organization.EmailDomainNames = append(createCompanyReq.OrganizationInfo.Organization.EmailDomainNames, d.Get("associated_smtp").(string))
	var primaryContacts handler.PrimaryContacts
	primaryContacts.FullName = d.Get("contact_name").(string)
	primaryContacts.Email = d.Get("email").(string)
	createCompanyReq.OrganizationInfo.OrganizationProperties.PrimaryContacts = append(createCompanyReq.OrganizationInfo.OrganizationProperties.PrimaryContacts, primaryContacts)
	createCompanyReq.OrganizationInfo.Organization.ShortName.DomainName = d.Get("company_alias").(string)
	createCompanyReq.SendEmail = d.Get("send_email").(bool)
	plans := d.Get("plans").(*schema.Set).List()
	plannames := make([]string, len(plans))
	for i, n := range plans {
		plannames[i] = n.(string)
	}
	if len(plannames) != 0 {
		for i := range plannames {
			var planDetails handler.PlanDetails
			planDetails.Plan.PlanName = plannames[i]
			createCompanyReq.OrganizationInfo.PlanDetails = append(createCompanyReq.OrganizationInfo.PlanDetails, planDetails)
		}
	} else {
		createCompanyReq.OrganizationInfo.PlanDetails = make([]handler.PlanDetails, 0)
	}
	companyResp, err := handler.CompanyCreate(createCompanyReq, d.Get("company_id").(int))
	if err != nil {
		return err
	}
	errorCode := companyResp.Response.ErrorCode
	if errorCode != 0 {
		return fmt.Errorf("company creation failed: code %d: %s", errorCode, companyResp.Response.ErrorString)
	}
	if companyResp.Response.Entity.ProviderID <= 0 {
		return fmt.Errorf("company creation returned no valid company ID; check Commvault for a company that may have been created")
	}
	providerID := strconv.Itoa(companyResp.Response.Entity.ProviderID)
	d.SetId(providerID)
	return resourceCompanyRead(d, m)
}

func resourceCompanyRead(d *schema.ResourceData, m interface{}) error {
	if d.Id() == "0" {
		log.Printf("[WARN] Company has invalid state ID 0; clearing state. Check Commvault for an existing company before applying.")
		d.SetId("")
	}
	return nil
}

func resourceCompanyUpdate(d *schema.ResourceData, m interface{}) error {
	if d.HasChange("plans") {
		d.Partial(true)
		return fmt.Errorf("updating company plans is not supported; manage plan associations in Commvault and reconcile Terraform configuration separately")
	}
	return nil
}

func resourceCompanyDelete(d *schema.ResourceData, m interface{}) error {
	providerID := d.Id()
	if err := handler.CompanyDeactivate(providerID); err != nil {
		return err
	}
	if err := handler.CompanyDelete(providerID); err != nil {
		return err
	}
	d.SetId("")
	return nil
}
