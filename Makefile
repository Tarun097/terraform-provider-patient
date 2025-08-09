.PHONY: build test clean plan apply destroy

# Build the provider
build:
	go build -o terraform-provider-patient

# Clean build artifacts
clean:
	rm -f terraform-provider-patient
	rm -f terraform.tfstate*
	rm -rf .terraform/

# Test the provider with example configuration
plan: build
	TF_CLI_CONFIG_FILE=.terraformrc terraform plan

# Apply the example configuration
apply: build
	TF_CLI_CONFIG_FILE=.terraformrc terraform apply -auto-approve

# Destroy the example resources
destroy:
	TF_CLI_CONFIG_FILE=.terraformrc terraform destroy -auto-approve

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
	@echo "  build    - Build the Terraform provider binary"
	@echo "  clean    - Clean build artifacts and Terraform state"
	@echo "  plan     - Build and run terraform plan"
	@echo "  apply    - Build and run terraform apply"
	@echo "  destroy  - Run terraform destroy"
	@echo "  test     - Run Go tests"
	@echo "  fmt      - Format Go code"
	@echo "  deps     - Install and tidy Go dependencies"
	@echo "  help     - Show this help message"
