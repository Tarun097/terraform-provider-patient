# Terraform Provider for Patient API

This is a custom Terraform provider for managing patient records through a REST API.

## Project Structure

```
terraform-provider-patient/
├── main.go                 # Entry point for the provider
├── provider.go             # Provider configuration and setup
├── resource_patient.go     # Patient resource CRUD operations
├── example.tf              # Example Terraform configuration
├── go.mod                  # Go module dependencies
├── go.sum                  # Go module checksums
├── Makefile               # Build automation
├── .terraformrc           # Development configuration
├── .gitignore             # Git ignore rules
└── README.md              # This file
```

## Features

- Create, read, update, and delete patient records
- Integrates with Patient API running on `http://localhost:3000`
- Proper error handling and status code validation
- Well-organized code structure for maintainability

## Usage

### Provider Configuration

```hcl
terraform {
  required_providers {
    patient = {
      source  = "local.dev/user/patient"
      version = "1.0.0"
    }
  }
}

provider "patient" {
  endpoint = "http://localhost:3000"
}
```

### Resource Configuration

```hcl
resource "patient_resource" "example" {
  name    = "John Doe"
  age     = 42
  address = "123 Main St"
}
```

## Development

### Prerequisites

- Go 1.24.5 or later
- Patient API running on `http://localhost:3000`
- Terraform installed

### Building the Provider

```bash
# Using Makefile (recommended)
make build

# Or manually
go build -o terraform-provider-patient
```

### Available Make Targets

```bash
make build    # Build the provider binary
make plan     # Build and run terraform plan
make apply    # Build and run terraform apply
make destroy  # Run terraform destroy
make clean    # Clean build artifacts and state
make test     # Run Go tests
make fmt      # Format Go code
make deps     # Install and tidy dependencies
make help     # Show all available targets
```

### Testing

1. Make sure the Patient API is running:
   ```bash
   cd /path/to/patient-api
   node index.js
   ```

2. Test the provider:
   ```bash
   # Plan changes
   make plan
   
   # Apply changes
   make apply
   
   # Clean up
   make destroy
   ```

### Development Workflow

1. Make changes to the Go code
2. Run `make build` to compile
3. Run `make plan` to test your changes
4. Run `make apply` to apply changes
5. Run `make destroy` to clean up

## 📊 Configuration Flow Diagram

Understanding how configuration flows from Terraform to your provider:

```mermaid
graph TD
    A[Terraform Config] --> B[Provider Block]
    A --> C[Resource Block]
    
    B --> |endpoint| D[providerConfigure Function]
    C --> |name, age, address| E[Resource Data]
    
    D --> |returns string| F[Provider Config Object]
    
    F --> |m parameter| G[resourcePatientCreate]
    E --> |d parameter| G
    
    G --> |HTTP POST| H[Patient API]
    
    subgraph "Terraform Configuration"
        B
        C
    end
    
    subgraph "Provider Functions"
        D
        G
    end
    
    subgraph "Function Parameters"
        F
        E
    end
```

**Configuration Flow:**

1. **Terraform reads** both provider and resource configurations
2. **Provider config** (`endpoint`) → `providerConfigure()` → returned as `m interface{}` parameter
3. **Resource config** (`name`, `age`, `address`) → passed as `d *schema.ResourceData` parameter
4. **Both configs** are combined in resource functions to make API calls

**Parameter Details:**
- **m parameter**: `interface{}` type containing the provider configuration (endpoint URL)
- **d parameter**: `*schema.ResourceData` type containing the resource configuration (name, age, address)
- Both are passed to resource CRUD functions to make API calls

**Key Points:**
- Provider config flows through the `m interface{}` parameter
- Resource config flows through the `d *schema.ResourceData` parameter
- Both are combined in resource functions to make API calls

## API Integration

The provider interacts with the following API endpoints:

| Method | Endpoint | Purpose |
|--------|----------|---------|
| GET | `/patients` | List all patients |
| GET | `/patients/{id}` | Get a specific patient |
| POST | `/patients` | Create a new patient |
| PUT | `/patients/{id}` | Update an existing patient |
| DELETE | `/patients/{id}` | Delete a patient |

## Schema Reference

### Provider Schema

| Attribute | Type | Required | Description |
|-----------|------|----------|-------------|
| `endpoint` | string | Yes | The base URL of the Patient API |

### Patient Resource Schema

| Attribute | Type | Required | Description |
|-----------|------|----------|-------------|
| `name` | string | Yes | Patient's full name |
| `age` | int | Yes | Patient's age |
| `address` | string | Yes | Patient's address |
| `id` | string | No (computed) | Unique identifier assigned by the API |

## Code Organization

### `main.go`
Entry point for the provider. Contains only the plugin serve logic.

### `provider.go`
- Provider schema definition
- Provider configuration function
- Resource mapping

### `resource_patient.go`
- Patient resource schema
- CRUD operations (Create, Read, Update, Delete)
- HTTP client logic for API communication
- Error handling and validation

## Error Handling

The provider includes comprehensive error handling:
- HTTP status code validation
- JSON parsing error handling
- Network error handling
- Proper Terraform diagnostic messages

## Contributing

1. Make changes to the appropriate file:
   - Provider-level changes: `provider.go`
   - Patient resource changes: `resource_patient.go`
   - Entry point changes: `main.go`

2. Test your changes:
   ```bash
   make build
   make plan
   ```

3. Format your code:
   ```bash
   make fmt
   ```

## Future Enhancements

- Add input validation (age ranges, required fields)
- Add support for additional resources (doctors, appointments)
- Add unit tests
- Add integration tests
- Add configuration for different API endpoints
- Add authentication support
