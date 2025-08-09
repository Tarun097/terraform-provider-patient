//"Start the plugin server"

package main // This tells Go this is an executable program (not a library)

import (
	// These are external libraries we're using
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/plugin"
)

// main is the entry point for the Terraform provider
// Start a server that serves our Terraform provider
func main() {
	plugin.Serve(&plugin.ServeOpts{ // Start the Terraform plugin server
		ProviderFunc: func() *schema.Provider { // Anonymous function
			return Provider() // Call our Provider() function
		},
	})
}
