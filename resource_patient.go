//"Here's how to create/read/update/delete patients"

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

// resourcePatient defines the patient resource schema
func resourcePatient() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourcePatientCreate,
		ReadContext:   resourcePatientRead,
		UpdateContext: resourcePatientUpdate,
		DeleteContext: resourcePatientDelete,

		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The patient's full name",
			},
			"age": {
				Type:        schema.TypeInt,
				Required:    true,
				Description: "The patient's age",
			},
			"address": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The patient's address",
			},
		},
	}
}

// resourcePatientCreate handles the creation of a new patient
func resourcePatientCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	endpoint := m.(string)

	patient := map[string]interface{}{
		"name":    d.Get("name").(string),
		"age":     d.Get("age").(int),
		"address": d.Get("address").(string),
	}

	jsonValue, err := json.Marshal(patient)
	if err != nil {
		return diag.FromErr(err)
	}

	resp, err := http.Post(fmt.Sprintf("%s/patients", endpoint), "application/json", bytes.NewBuffer(jsonValue))
	if err != nil {
		return diag.FromErr(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return diag.Errorf("Failed to create patient, API returned status: %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return diag.FromErr(err)
	}

	d.SetId(fmt.Sprintf("%.0f", result["id"].(float64)))

	return nil
}

// resourcePatientRead handles reading an existing patient
func resourcePatientRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	endpoint := m.(string)
	patientID := d.Id()

	resp, err := http.Get(fmt.Sprintf("%s/patients/%s", endpoint, patientID))
	if err != nil {
		return diag.FromErr(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		d.SetId("")
		return nil
	}

	if resp.StatusCode != http.StatusOK {
		return diag.Errorf("Failed to read patient, API returned status: %d", resp.StatusCode)
	}

	var patient map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&patient); err != nil {
		return diag.FromErr(err)
	}

	d.Set("name", patient["name"])
	d.Set("age", patient["age"])
	d.Set("address", patient["address"])

	return nil
}

// resourcePatientUpdate handles updating an existing patient
func resourcePatientUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	endpoint := m.(string)
	patientID := d.Id()

	if d.HasChange("name") || d.HasChange("age") || d.HasChange("address") {
		patient := map[string]interface{}{}

		if d.HasChange("name") {
			patient["name"] = d.Get("name").(string)
		}
		if d.HasChange("age") {
			patient["age"] = d.Get("age").(int)
		}
		if d.HasChange("address") {
			patient["address"] = d.Get("address").(string)
		}

		jsonValue, err := json.Marshal(patient)
		if err != nil {
			return diag.FromErr(err)
		}

		req, err := http.NewRequest("PUT", fmt.Sprintf("%s/patients/%s", endpoint, patientID), bytes.NewBuffer(jsonValue))
		if err != nil {
			return diag.FromErr(err)
		}
		req.Header.Set("Content-Type", "application/json")

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			return diag.FromErr(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return diag.Errorf("Failed to update patient, API returned status: %d", resp.StatusCode)
		}
	}

	return resourcePatientRead(ctx, d, m)
}

// resourcePatientDelete handles deleting a patient
func resourcePatientDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	endpoint := m.(string)
	patientID := d.Id()

	req, err := http.NewRequest("DELETE", fmt.Sprintf("%s/patients/%s", endpoint, patientID), nil)
	if err != nil {
		return diag.FromErr(err)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return diag.FromErr(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return diag.Errorf("Failed to delete patient, API returned status: %d", resp.StatusCode)
	}

	d.SetId("")
	return nil
}
