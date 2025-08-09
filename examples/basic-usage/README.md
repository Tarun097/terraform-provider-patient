# Basic Usage Example

This example demonstrates basic usage of the Patient Terraform provider.

## Prerequisites

1. Patient API running on `http://localhost:3000`
2. Provider built in the parent directory

## Usage

```bash
# Build the provider first
cd ../..
make build

# Run the example
cd examples/basic-usage
TF_CLI_CONFIG_FILE=.terraformrc terraform plan
TF_CLI_CONFIG_FILE=.terraformrc terraform apply
```

## What This Example Does

- Creates two patient resources
- Demonstrates different patient configurations
- Shows how to use the provider in a real scenario
