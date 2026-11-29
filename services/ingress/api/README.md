# Ingress model-call API surface

Fixed public endpoints served by ingress on model deployment hosts. Workload
deployments (web apps/UIs) keep their full HTTP surface; model deployments get
only what is registered here.

| Package | Endpoints | Doc |
| --- | --- | --- |
| `openai/` | `POST /v1/chat/completions`, `GET /v1/models` | [openai/README.md](openai/README.md) |
| `native/` | `POST /chat/run` | [native/README.md](native/README.md) |
| `dev/` | `ANY /__dev/<path>` (dev-only, opt-in) | [dev/README.md](dev/README.md) |

## Contract

- `services/ingress/address.go` is the single place that resolves the request
  address to a route key. Providers never parse URLs or hosts.
- Ingress feeds every handler an `api.RequestContext`
  (`RouteKey`, `DeploymentID`, `DeploymentName`, `OrganizationID`, `ModelID`,
  `Task`, `Kind`, `RuntimeID`).
- Providers register exact routes via `api.Provider`; anything unregistered
  gets a JSON 404.
- `api.ServeChatCompletion` is the shared chat implementation behind
  `/v1/chat/completions` and `/chat/run`.
- `api.Forwarder` (implemented by the ingress server) performs admission, node
  selection, and streaming proxying. Handlers never dial upstreams themselves.

## Adding a new protocol (e.g. Anthropic)

1. Create `api/anthropic/` with a `Provider` implementation
2. Register it in `services/ingress/server.go` → `apiProviders()`

No changes to routing, admission, or proxying.
