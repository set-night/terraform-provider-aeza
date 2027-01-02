# Usage

## Configure the provider

```hcl
terraform {
  required_providers {
    aeza = {
      source  = "set-night/aeza"
      version = "~> 0.1"
    }
  }
}

provider "aeza" {
  # Prefer AEZA_API_KEY in CI.
  api_key = var.aeza_api_key
}
```

## Import an existing service

```shell
tofu import aeza_service.node 123456
```

Set `allow_destroy = false` in the imported configuration. The provider refuses
to delete a paid service until the flag is explicitly changed to `true`.

## Import an existing IPv4

Use the service ID and Aeza IPv4 key separated by `/`.

```shell
tofu import aeza_ipv4.ingress 123456/789
```

The provider uses the service ID to read the address inventory and the IPv4 key
to select the imported allocation.

## List services

```hcl
data "aeza_services" "all" {}

output "service_ids" {
  value = [for item in data.aeza_services.all.services : item.id]
}
```

## Attach an IPv4

```hcl
resource "aeza_ipv4" "ingress" {
  service_id    = 123456
  payment_method = "balance"
  make_main     = false
  allow_destroy = false
}
```

Buying and deleting IPv4 addresses can charge the account. The provider does
not delete an IPv4 allocation while `allow_destroy` is false.

