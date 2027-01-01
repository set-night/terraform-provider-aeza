terraform {
  required_providers {
    aeza = {
      source  = "set-night/aeza"
      version = "~> 0.1"
    }
  }
}

provider "aeza" {
  api_key = var.aeza_api_key
}

data "aeza_services" "current" {}

output "service_ids" {
  value = [for service in data.aeza_services.current.services : service.id]
}

