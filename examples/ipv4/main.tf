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

resource "aeza_ipv4" "ingress" {
  service_id     = var.service_id
  payment_method = "balance"
  make_main      = false
  allow_destroy  = false
}

variable "aeza_api_key" {
  type      = string
  sensitive = true
}

variable "service_id" {
  type = number
}

