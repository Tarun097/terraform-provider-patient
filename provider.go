//"Here's what configuration I accept and what resources I provide"

package main

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// Provider returns the Terraform provider schema
func Provider() *schema.Provider {
	return &schema.Provider{
		Schema: map[string]*schema.Schema{
			"endpoint": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The base URL of the Patient API",
			},
		},
		ResourcesMap: map[string]*schema.Resource{
			"patient_resource": resourcePatient(),
		},
		ConfigureContextFunc: providerConfigure,
	}
}

// This function will be called when Terraform initializes the provider
// providerConfigure configures the provider with the endpoint
func providerConfigure(ctx context.Context, d *schema.ResourceData) (interface{}, diag.Diagnostics) {
	endpoint := d.Get("endpoint").(string)

	// You could add validation here
	if endpoint == "" {
		return nil, diag.Errorf("endpoint cannot be empty")
	}

	return endpoint, nil
}
