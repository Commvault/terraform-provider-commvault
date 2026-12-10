package commvault

import (
	"fmt"
	"strconv"

	"terraform-provider-commvault/commvault/handler"

	"github.com/hashicorp/terraform-plugin-sdk/helper/schema"
)

func datasourcePlan() *schema.Resource {
	return &schema.Resource{
		Read: datasourceReadPlan,

		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "",
			},
			"type": {
				Type:        schema.TypeInt,
				Computed:    true,
				Description: "",
			},
		},
	}
}

func datasourceReadPlan(d *schema.ResourceData, m interface{}) error {
	name := d.Get("name").(string)
	resp, err := handler.CvPlanIdByName(name)
	if err != nil {
		return fmt.Errorf("lookup plan %q: %w", name, err)
	}

	if resp.Plans != nil && len(resp.Plans) > 0 && resp.Plans[0].Plan.PlanId > 0 {
		if err := d.Set("type", 158); err != nil {
			return fmt.Errorf("set plan type: %w", err)
		}
		d.SetId(strconv.Itoa(resp.Plans[0].Plan.PlanId))
	} else {
		return fmt.Errorf("unknown plan %q; verify that it exists and is accessible", name)
	}

	return nil
}
