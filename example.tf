terraform {
  required_providers {
    patient = {
      source  = "local.dev/user/patient"
      version = "1.0.0"
    }
  }
}

# Provider configuration (separate block)
provider "patient" {
  endpoint = "http://localhost:3000"
}

# Resource configuration
resource "patient_resource" "example" {
  name    = "Jane Smith"
  age     = 28
  address = "456 Oak Avenue"
}

resource "patient_resource" "another_example" {
  name    = "Bob Johnson"
  age     = 35
  address = "789 Pine Street"
}
