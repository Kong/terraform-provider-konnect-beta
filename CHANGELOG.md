# Changelog

## 0.23.0
> Released on 2026/10/??

### BREAKING CHANGES
* `konnect_ai_gateway_identity_provider` resource is removed - use `konnect_ai_gateway_auth_strategy` instead
* `config` in `key_auth` and `openid_connect` of `konnect_ai_gateway_auth_strategy` resource is now a structured object instead of a JSON string, and the top-level read-only `config` attribute is removed
* `spec` field is removed from `konnect_api` resource - use `spec_content` instead
* `environments` in `konnect_api` resource is now a list instead of a map keyed by environment name, with each element exposing `id`, `name` and `version`
* `spec.provider` is removed from `konnect_api_version` resource
* `environment` in `konnect_api_publication` resource is now an object with `id` and `name` instead of a string
* `assume_role` in `sasl_aws_iam` authentication of `konnect_event_gateway_backend_cluster` resource is flattened - `assume_role.assume_role.arn` is now `assume_role.arn`, and likewise for `session_name`
* Mesh resources now target the Kong Mesh 3.0 API
  * `konnect_mesh_gateway`, `konnect_mesh_global_rate_limit`, `konnect_mesh_zone_egress` and `konnect_mesh_zone_ingress` resources are removed
  * `konnect_mesh` resource no longer has `constraints`, `logging`, `metrics`, `mtls`, `networking`, `routing`, `tracing` and `skip_creating_initial_policies` - use `konnect_mesh_identity`, `konnect_mesh_trust` and policy resources instead
  * `mesh_services.mode` in `konnect_mesh` resource is now a string instead of an object with `str` / `integer`
  * `rules.access` in `konnect_mesh_access_role` and `konnect_mesh_access_audit` resources is now a list of strings instead of a list of objects with `str` / `integer`
  * `rules.when` in `konnect_mesh_access_role` resource no longer has `destinations`, `selectors` and `sources`, and its `target_ref` uses `labels` instead of `mesh` and `tags`
  * `target_ref` (top-level and in `to`) of all mesh policies only accepts `kind`, `labels` and `section_name` - `mesh`, `name`, `namespace`, `proxy_types` and `tags` are removed
  * `backend_refs` in `konnect_mesh_http_route` and `konnect_mesh_tcp_route` resources, and `filters.request_mirror.backend_ref` in `konnect_mesh_http_route`, no longer have `mesh`, `name`, `namespace`, `proxy_types` and `tags`
  * `spec.from` is removed from `konnect_mesh_access_log`, `konnect_mesh_circuit_breaker`, `konnect_mesh_fault_injection`, `konnect_mesh_rate_limit`, `konnect_mesh_timeout`, `konnect_mesh_tls` and `konnect_mesh_traffic_permission` resources - use `spec.rules` instead
  * `open_telemetry.endpoint` is removed from backends in `konnect_mesh_access_log`, `konnect_mesh_metric` and `konnect_mesh_trace` resources - use `open_telemetry.backend_ref` instead
  * `inline`, `inline_string` and `secret` are removed from data sources in `konnect_mesh_external_service` (`spec.tls.verification.ca_cert`, `client_cert`, `client_key`) and `konnect_mesh_opa` (`agent_config`, `append_policies[].rego`) - use `type` with `insecure_inline`, `secret_ref`, `env_var` or `file` instead
  * `hash_policies` is removed from `load_balancer.maglev` and `load_balancer.ring_hash` in `konnect_mesh_load_balancing_strategy` resource - use `spec.to[].default.hash_policies` instead
  * `spec.to[].default.healthy_panic_threshold` is removed from `konnect_mesh_health_check` resource
  * `spec.selector.dataplane_tags` is removed from `konnect_mesh_service` resource
  * `spec.origin` is removed from `konnect_mesh_trust` resource

### Features
* Add support for new Event Gateway Policies
  * `konnect_event_gateway_cluster_policy_request_rule_validator`
  * `konnect_event_gateway_consume_policy_mask_fields`
  * `konnect_event_gateway_consume_policy_transcode`
  * `konnect_event_gateway_produce_policy_mask_fields`
  * `konnect_event_gateway_produce_policy_transcode`
* Add support for `konnect_ai_gateway_custom_policy` resource, using which you can manage custom policies in an AI Gateway
* Add support for `konnect_portal_team_developer` resource, using which you can add a developer to a portal team
* Add support for Token Vault, using which `konnect_ai_gateway_auth_strategy`, `konnect_ai_gateway_mcp_server` and `konnect_ai_gateway_model_provider` resources can resolve upstream credentials dynamically from a Datastore and cache them in Redis, instead of storing credentials statically (requires runtime version 2.3)
* Add support for new model providers in `konnect_ai_gateway_model_provider` resource
* Add support for `condition` and `datastores` in `konnect_ai_gateway_policy` resource
* Add support for CEL-based conditional access rules (`allow_when`, `deny_when`) in access control lists for `konnect_ai_gateway_agent` and `konnect_ai_gateway_model` resources
* Add support for `min_runtime_version` and `runtime_auto_upgrade` in `konnect_ai_gateway` resource, to control the minimum AI Gateway data plane runtime version and whether it's automatically raised as the data plane fleet upgrades
* Add support for filtering and grouping dashboard charts by AI Gateway 2.0 entities in `konnect_dashboard` resource
* Add support for `spec_format` in `konnect_api_version` resource
* Add support for the Try It UI and spec renderer customization in `konnect_api_publication` and `konnect_portal_customization` resources
* Add support for inline Avro/JSON schemas and a unified `failure_mode` in `konnect_event_gateway_consume_policy_schema_validation` and `konnect_event_gateway_produce_policy_schema_validation` resources
* Add support for `environment_id` and `group_id` in `konnect_portal_application` resource, to bind an application to an environment or join an existing application group
* Add support for `back_channel_logout_enabled` in `konnect_portal_identity_provider` resource
* Add support for Kong Mesh 3.0
  * Add `konnect_mesh_global_secret`, `konnect_mesh_global_secret_alias` and `konnect_mesh_zone` resources
  * Add read-only `kri` to `konnect_mesh_access_audit`, `konnect_mesh_access_role` and `konnect_mesh_access_role_binding` resources
  * Add `filters` to `spec.to[].rules[].default.backend_refs` in `konnect_mesh_http_route` resource
  * Add read-only `status.trust_domain` to `konnect_mesh_identity` resource

## 0.22.0
> Released on 2026/08/31

### BREAKING CHANGES
* Vertex model and provider support is removed from `konnect_ai_gateway_*` resources
* `dcr_default_access_token_duration` is now nested under `dcr` field in `konnect_identity_auth_server` resource as `dcr.default_access_token_duration`
* `environment` field is renamed to `environment_id` in `konnect_api_implementation` resource
* Tool definitions have been adjusted based on `listener` type in `konnect_ai_gateway_mcp_server` resource

### Features
* Add support for more AI Gateway 2.0 resources 
  - `konnect_ai_gateway_auth_strategy` which replaces the deprecated `konnect_ai_gateway_identity_provider` resource
  - `konnect_ai_gateway_ca_certificate`
  - `konnect_ai_gateway_certificate`
  - `konnect_ai_gateway_sni`
* Add support for `konnect_portal_identity_provider` and `konnect_portal_identity_provider_team_group_mapping` resources, using which you can manage Developer Portal Identity Providers, as well as Identity Provider Group <> Portal Team mapping

## 0.21.0
> Released on 2026/08/18

### BREAKING CHANGES
* A new chart type `table` for has been introduced in `konnect_dashboard` resource, and the chart tile definition is nested under `{chart_type}_visualization` key
* `konnect_portal.mcp_server_enabled` is now removed - use `konnect_portal.ai.features.mcp_server.enabled` instead

### Features
* Add support for AI Gateway 2.0 using which you can configure AI Gateway, MCP servers, AI Model Providers and AI Models
  * `konnect_ai_gateway`
  * `konnect_ai_gateway_agent`
  * `konnect_ai_gateway_config_store`
  * `konnect_ai_gateway_config_store_secret`
  * `konnect_ai_gateway_consumer`
  * `konnect_ai_gateway_consumer_credential`
  * `konnect_ai_gateway_consumer_group`
  * `konnect_ai_gateway_consumer_group_member`
  * `konnect_ai_gateway_data_plane_certificate`
  * `konnect_ai_gateway_identity_provider`
  * `konnect_ai_gateway_mcp_server`
  * `konnect_ai_gateway_model`
  * `konnect_ai_gateway_model_provider`
  * `konnect_ai_gateway_policy`
  * `konnect_ai_gateway_vault`
* Add support for `konnect_portal_developer`, `konnect_portal_application` and `konnect_portal_application_registration` resources, using which you can manage developer accounts in a portal, the applications owned by those developers, and the registration of those applications against APIs published to the portal
* Add support for `konnect_identity_auth_server_client_secret` resource, using which you can create and rotate client secrets for an identity auth server client
* Add support for `konnect_organization_personal_access_token_settings` resource, using which governance can be set up on PATs for an organizations
* Add support for new Mesh resources
  * `konnect_mesh_zone_address`
  * `konnect_mesh_open_telemetry_backend`

## 0.20.0
> Released on 2026/06/26

### Features
* Add support for `konnect_identity_directory` resource

### Bug Fixes
* Fix documentation for `condition` field in `topic_aliases` to indicate runtime version 1.2 requirement in `konnect_event_gateway_virtual_cluster`

## 0.19.1
> Released on 2026/06/18

### Bug Fixes
* Fix `konnect_event_gateway_consume_policy_schema_validation` schema to match the produce policy

## 0.19.0
> Released on 2026/06/11

### BREAKING CHANGES
* `filters` for Agentic Usage in `konnect_dashboard` resource have been simplified to match existing.

### Features
* Add support for new Event Gateway Policies
  * `konnect_event_gateway_consume_policy_decrypt_fields`
  * `konnect_event_gateway_produce_policy_encrypt_fields`
* Add support for `konnect_portal_ip_allow_list` resource

## 0.18.0
> Released on 2026/05/15

### BREAKING CHANGES
* The following resources have been renamed:  
  - konnect_auth_server -> konnect_identity_auth_server
  - konnect_auth_server_scopes -> konnect_identity_auth_server_scope
  - konnect_auth_server_claims -> konnect_identity_auth_server_claim
  - konnect_auth_server_clients -> konnect_identity_auth_server_client

### Features
* Add support for `konnect_portal_audit_log_webhook` resource
* Add support for `topic_aliases` in `konnect_event_gateway_virtual_cluster` resource
* Add support for updates, and larger cache sizes for `konnect_cloud_gateway_addon` resource
* Add support for different providers for API spec in `konnect_api`, and `konnect_api_version` resources

## 0.17.0
> Released on 2026/03/26

### Features
* Add support for client authentication on `konnect_event_gateway_listener_policy_tls_server` using `konnect_event_gateway_tls_trust_bundle` resource

## 0.16.0
> Released on 2026/03/02

### BREAKING CHANGES
* `event_gateway_listener_id` renamed to `listener_id` in `konnect_event_gateway_listener_policy_forward_to_virtual_cluster` and `konnect_event_gateway_listener_policy_tls_server`
* Schema registry references simplified to use `id` directly instead of `schema_registry_reference_by_id`/`schema_registry_reference_by_name` in `konnect_event_gateway_consume_policy_schema_validation` and `konnect_event_gateway_produce_policy_schema_validation`
* Virtual cluster references simplified to use `id` directly instead of `virtual_cluster_reference_by_id`/`virtual_cluster_reference_by_name` in `konnect_event_gateway_listener_policy_forward_to_virtual_cluster`
* Static key references simplified to use `id` directly instead of `reference_by_id`/`reference_by_name` in `konnect_event_gateway_produce_policy_encrypt`

### Features
* Add support for configuring Managed Cache in Cloud Gateway using `konnect_cloud_gateway_addon` resource

## 0.15.0
> Released on 2026/02/16

### Features
* Support giving `id` and `client_secret` as input to `konnect_auth_server_clients` resource
* Support creating default content for `konnect_portal` resource
* Support new mesh resources - `konnect_mesh_access_audit`, `konnect_mesh_access_role`, `konnect_mesh_access_role_binding`
* Support linking API to control plane using `konnect_api_implementation` resource

### Bug fixes
* Fix drift in `konnect_portal_auth` resource
* Fix drift in Event Gateway resources due to default string values

## 0.14.0
> Released on 2025/12/18

### Features
* Support setting `min_runtime_version` on `konnect_event_gateway` resource

### Bug fixes
* Properties related to IDP, SAML and OIDC are deprecated in `konnect_portal_auth` resource

## 0.13.0
> Released on 2025/11/26

### Features
* Support `force_destroy` parameter to optionally delete resources associated with `konnect_auth_server`

### Bug fixes
* Fix update operation on `konnect_event_gateway_virtual_cluster` resource when `sasl_plain` authentication scheme is used

## 0.12.1
> Released on 2025/11/13

### Bug fixes
* Fix `kuma.io/sidecar-injection` label being autogenerated on Mesh resources by bumping `shared-speakeasy/shared-speakeasy/customtypes` to `v0.2.4`
* Fix ZoneIngress and ZoneEgress resources not being Mesh scoped by bumping `shared-speakeasy/generators/resource_plan_modifier` to `v0.0.12`

## 0.12.0
> Released on 2025/11/06

### BREAKING CHANGES
* `config.decrypt` is removed from `konnect_event_gateway_consume_policy_decrypt`. Now, `part_of_record` is a child of `config`
* `config.encrypt` and `config.key_sources` are removed from `konnect_event_gateway_produce_policy_encrypt` resource.

### Features
* Add support for secrets, Zone Ingress, and Zone Egress endpoints in Mesh resources
* Add support for `skip_ca_check` in `konnect_portal_custom_domain` resource
* Add support for `konnect_event_gateway_static_key` resource

## 0.11.2
> Released on 2025/10/17

### Bug fixes
* Allow removing `namespace` in `konnect_event_gateway_virtual_cluster`
* Fix invalid plans for computed attributes in mesh resources

## 0.11.1
> Released on 2025/10/10

### Features
* Add support for `tls` in `konnect_event_gateway_backend_cluster`

## 0.11.0
> Released on 2025/10/09

### Features
* Add support for `oneOf` types in mesh-related resource

## 0.10.0
> Released on 2025/10/08

### Features
* Add support for inbound fault injection configuration in `konnect_mesh_fault_injection` resource

## 0.9.0
> Released on 2025/10/02

### Features
* Add support for `konnect_mesh_identity` and `konnect_mesh_trust` resources

### Bug Fixes
* Fields that are nullable can be set to null

## 0.8.0
> Released on 2025/08/12

### BREAKING CHANGES
* `service` field in `konnect_api_implementation` resource is now nested under `service_reference` field.
* `spec` field in `konnect_api_version` resource is now required

### Features
* Add support for the `konnect_portal_logo`, `konnect_portal_favicon` and `konnect_dashboard` resources

## 0.7.2
> Released on 2025/07/11

### Bug Fixes
* fix default mesh hook that did not set features (MeshCreation, HostnameGeneratorCreation) and "skip-initial-policies" for a new Mesh Control Plane and Mesh

## 0.7.1
> Released on 2025/07/10

### BREAKING CHANGES
* `labels` field is now removed from `konnect_api_document`.

## 0.7.0
> Released on 2025/06/25

### BREAKING CHANGES
* `auth_strategy_sync_error` read only field removed from `konnect_api`.

### Features
* `current_version_summary` is now available on the `konnect_api` resource
* `attributes` can now be set on the `konnect_api` resource

### Bug Fixes
* `service` is now optional in `konnect_api_implementation`

## 0.6.1
> Released on 2025/06/12

### Bug Fixes
* Fix empty labels in Mesh resources causing an error

## 0.6.0
> Released on 2025/06/05

### BREAKING CHANGES
* The `deprecated` field has been removed from the `konnect_api` resource

### Features
* Add support for the Konnect IDP server. Adds the `konnect_auth_server`, `konnect_auth_server_claims`, `konnect_auth_server_scopes`, and `konnect_auth_server_clients` resources
* A new `konnect_api_version` resource has been added. This is a replacement for the deprecated `konnect_api_specification` resource.
* Add retries to all 404 returned from the API to combat replication lag
* Add retries to other retriable status codes (408, 429, 500, 502, 503, 504)
* Add retries to 400 returned from the API on DELETE Mesh Control Plane to wait for the zone to disconnect

## 0.5.2

> Released on 2025/06/05

### Bug Fixes
* Fix `terraform apply` for the `konnect_api` resource by ignoring the removed `deprecated` field

### Update dependencies
* Bump `shared-speakeasy/hooks/mesh_defaults` to `v0.0.3`

## 0.5.1
> Released on 2025/06/05

### Bug fixes

* Correctly define dependencies in gen.yaml under `terraform` and not `go`

## 0.5.0
> Released on 2025/05/27

### Features
* Use `kumalabels` custom type in Mesh resources to ignore autogenerated labels

## 0.4.1
> Released on 2025/05/21

### Bug fixes

* Updates generator to capture fixes for mismatched attribute names
 
## 0.4.0
> Released on 2025/05/21

### Features
* Add `MeshControlPlanes` data source to list all control planes
* Add a meaningful message when a user forgets to import a resource

## 0.3.0
> Released on 2025/05/19

### BREAKING CHANGES

* Removed `public_labels` from `konnect_api`

### Features

* Add `spec_content` to `konnect_api` to allow publishing of specifications when creating an API
* Add `force_destroy` option to `konnect_portal` to allow deletion of Portals with child resources


## 0.2.1
> Released on 2025/04/29

### Improvements

* Use common test cases for Kong Mesh and Konnect via shared-speakeasy

## 0.2.0
> Released on 2025/04/28

### Features

* Add support for OAS2 docs in Portal

### Bug fixes

* Fix plan output for non-computed entities in Mesh
* Support sending empty arrays in Mesh

## 0.1.3
> Released on 2025/04/24

### Bug fixes

* Fix more "Replace if changed" logic for Mesh entities
* Add integration tests

## 0.1.2
> Released on 2025/04/22

### Bug fixes

* Fix "Replace if changed" logic for Mesh entities

## 0.1.1
> Released on 2025/03/19

### Bug fixes

* Switch to PUT rather than PATCH when managing Mesh entities

## 0.1.0
> Released on 2025/03/11

### Features

* Beta support for Kong Mesh
* Beta support for Developer Portal v3

