.PHONY: build test clean plan apply destroy example-plan example-apply example-destroy

# Build the provider
build:
	go build -o terraform-provider-patient

# Clean build artifacts
clean:
	rm -f terraform-provider-patient
	rm -f terraform.tfstate*
	rm -rf .terraform/
	rm -rf examples/basic-usage/terraform.tfstate*
	rm -rf examples/basic-usage/.terraform/

# Test the provider with example configuration
plan: build
	cd examples/basic-usage && TF_CLI_CONFIG_FILE=.terraformrc terraform plan

# Apply the example configuration
apply: build
	cd examples/basic-usage && TF_CLI_CONFIG_FILE=.terraformrc terraform apply -auto-approve

# Destroy the example resources
destroy:
	cd examples/basic-usage && TF_CLI_CONFIG_FILE=.terraformrc terraform destroy -auto-approve

# Alternative commands for clarity
example-plan: plan
example-apply: apply  
example-destroy: destroy

# Run Go tests (if any)
test:
	go test -v ./...

# Format Go code
fmt:
	go fmt ./...

# Install dependencies
deps:
	go mod tidy
	go mod download

# Show help
help:
	@echo "Available targets:"
	@echo "  build           - Build the Terraform provider binary"
	@echo "  clean           - Clean build artifacts and Terraform state"
	@echo "  plan            - Build and run terraform plan on examples"
	@echo "  apply           - Build and run terraform apply on examples"
	@echo "  destroy         - Run terraform destroy on examples"
	@echo "  example-plan    - Same as plan (for clarity)"
	@echo "  example-apply   - Same as apply (for clarity)"
	@echo "  example-destroy - Same as destroy (for clarity)"
	@echo "  test            - Run Go tests"
	@echo "  fmt             - Format Go code"
	@echo "  deps            - Install and tidy Go dependencies"
	@echo "  help            - Show this help message"
