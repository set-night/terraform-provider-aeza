# Aeza Provider for OpenTofu and Terraform

`set-night/aeza` is an OpenTofu and Terraform provider for Aeza services. It
uses the Aeza v2 API and is designed for infrastructure repositories that need
to import and inspect VPS services, attach IPv4 addresses and perform explicit
lifecycle operations.

The provider is intentionally conservative around billable operations. Creating
or deleting services and buying or deleting IPv4 allocations can charge the
Aeza account. Service and IPv4 deletes are refused unless the configuration
sets `allow_destroy = true`.

## Русский

Провайдер `set-night/aeza` предназначен для OpenTofu и Terraform. Он работает с
Aeza API v2 и позволяет импортировать VPS, читать услуги, управлять жизненным
циклом и подключать IPv4.

Операции с оплатой защищены явно. Создание и удаление услуг, покупка и удаление
IPv4 могут списывать деньги. Удаление услуги или адреса не выполняется, пока в
конфигурации не установлено `allow_destroy = true`.

## Features

- `aeza_service` for service import, read, create, update and guarded delete.
- `aeza_ipv4` for IPv4 allocation, read, optional make-main and guarded delete.
- `aeza_service_action` for explicit `resume`, `suspend` and `restart` actions.
- `aeza_services` data source for account inventory.
- API-key authentication through `AEZA_API_KEY`.
- Context-aware HTTP requests with bounded response bodies and async service
  creation polling.
- OpenTofu/Terraform Plugin Framework implementation.

## Provider setup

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
  api_key = var.aeza_api_key
}
```

The API key can be supplied through `AEZA_API_KEY`. Do not commit keys, state
files, plan files or provider credentials.

## Safety model

The provider never executes destructive paid operations implicitly. Keep
`allow_destroy = false` for normal imported infrastructure. Change it only in a
reviewed, protected apply when the service or IPv4 allocation should actually be
removed.

The Aeza order API can return before a service is visible. The service resource
polls the account for a stable service record for up to ten minutes. If the
order remains ambiguous, the apply fails with an import instruction instead of
guessing which service should enter state.

## Development

```shell
go test ./...
go test -race ./...
go vet ./...
make build VERSION=0.1.0
```

Acceptance tests are intentionally opt-in. They require a disposable Aeza
account or service and `AEZA_API_KEY`, and must never run in ordinary pull
requests.

## License

Mozilla Public License 2.0. See [LICENSE](LICENSE).

