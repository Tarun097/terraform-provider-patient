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
