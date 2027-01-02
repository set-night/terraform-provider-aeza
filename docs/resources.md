# Resources and data sources

## `aeza_service`

Manages an Aeza service. `product_id`, purchase terms and SSH key IDs are
replacement fields. `name` and `auto_prolong` can be updated in place.

`allow_destroy` defaults to `false`. Set it to `true` only for a reviewed
destruction operation.

## `aeza_ipv4`

Buys and tracks one IPv4 attached to a service. The state stores the address,
gateway, mask and Aeza allocation key. `make_main` can switch the main address.

`allow_destroy` defaults to `false` because deleting the allocation can charge
the account.

Import IDs use the format `<service_id>/<ipv4_key>`, for example `123456/789`.

## `aeza_service_action`

Runs one explicit `resume`, `suspend` or `restart` action. Give each action a
stable `id` so a replacement in the configuration does not repeat an action by
accident.

## `aeza_services`

Reads the account service inventory without changing anything.

