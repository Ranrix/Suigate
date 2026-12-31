# Gateway model registry

Gateway can read enabled models and Provider mappings from the Admin PostgreSQL database. Apply Admin migrations `admin/migrations/0001_ai_providers.sql` and `0002_ai_models.sql` to that database first. If it is the same database Gateway already uses for tenants and usage, configure:

```dotenv
MODEL_REGISTRY_ENABLED=true
MODEL_REGISTRY_REFRESH_SECONDS=10
PROVIDER_CREDENTIAL_KEY=<same-base64-32-byte-key-used-by-admin>
```

Registry mode reuses Gateway's existing `POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, and `POSTGRES_SSLMODE` configuration. If Admin tables are in a different database, set `MODEL_REGISTRY_DSN` to that database connection string. `PROVIDER_CREDENTIAL_KEY` must exactly match the Admin key. Keep that key stable across Admin and Gateway restarts; changing it makes stored Provider credentials unreadable.

With registry mode enabled, the Admin model registry replaces the static `models` route list. Gateway loads routes at startup and refreshes them every 10 seconds by default. Only enabled models, mappings, and Providers are routable. The lowest numeric priority tier is used; mappings at that priority are selected randomly in proportion to their `weight` (default 1). If every route in a tier is unhealthy, Gateway tries the next priority tier. Two upstream 5xx responses open that mapping's per-instance circuit for 20 seconds; after the cooldown, a request probes it and a non-5xx response restores it. If a refresh fails, Gateway keeps its last successfully loaded snapshot.

Apply Admin migration `0003_mapping_weight.sql` before setting non-default weights. Apply Gateway migrations `0004_usage_request_details.sql` and `0005_usage_provider_mapping.sql` to populate request path, error summary, and the selected mapping in the Admin logs. Provider health in the operations dashboard is derived from request results over the previous 15 minutes: below 90% non-5xx responses is unavailable, below 98% is degraded, and otherwise healthy. Providers without recent traffic show unknown. Circuit state remains local to each Gateway instance and is learned from live inference traffic; no synthetic health probes are sent.

The client sends the public model ID in the request body. Gateway replaces it with the mapped Provider model ID before forwarding, applies the Provider credential as a Bearer token, and records usage against the public model ID. Provider endpoint path prefixes are preserved, so OpenAI-compatible endpoints can include `/v1`.

Example smoke request after creating a tenant API key and model mapping:

```sh
curl http://localhost:8080/v1/chat/completions \
  -H 'Authorization: Bearer <tenant-api-key>' \
  -H 'Content-Type: application/json' \
  -d '{"model":"chat-pro","messages":[{"role":"user","content":"hello"}],"stream":false}'
```
