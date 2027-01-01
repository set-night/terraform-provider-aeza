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

# Import first with:
#   tofu import aeza_service.node 123456
# Keep the guard false unless a reviewed change is explicitly removing the VPS.
resource "aeza_service" "node" {
  name          = "existing-node"
  product_id    = var.product_id
  allow_destroy = false
}

variable "aeza_api_key" {
  type      = string
  sensitive = true
}

variable "product_id" {
  type = number
}

