# Changelog

## Unreleased

- Added OpenTofu/Terraform Plugin Framework provider for Aeza API v2.
- Added guarded service and IPv4 resources.
- Added service inventory data source and lifecycle action resource.
- Added async service creation polling and bilingual documentation.
- Retry idempotent GET requests on transient 429 and 5xx responses.
- Paginate the service inventory instead of truncating it at 1000 records.
- Encode the IPv4 deletion key using the numeric API contract.
- Apply PTR changes and `make_main` transitions on IPv4 updates.
- Added regression tests for retries, pagination and IPv4 request encoding.
- Stop inventory pagination safely when an API response omits `total`.
- Support importing IPv4 allocations with `<service_id>/<ipv4_key>` IDs.
- Preserve structured HTTP status information for future resource not-found handling.
- Remove externally deleted services and IPv4 allocations from Terraform state during refresh.
- Treat already absent paid resources as successful deletes.
- Publish Registry-compatible archives, versioned binaries and manifest metadata.

