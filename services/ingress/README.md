# Ingress

Public entrypoint. One request enters, gets split into the right lane by
address and deployment kind, and every lane merges again before a node is hit.

```mermaid
flowchart TD
    REQ["Request<br/>Host: llama.default.orcn.dev<br/>(client: OpenAI SDK / curl / browser)"]

    subgraph SPLIT_ADDR["Address split — org + deployment resolved HERE"]
        ADDR["address.go<br/>host → route key<br/>llama.default.orcn.dev → llama.default"]
        STALE{"route snapshot fresh?"}
        TABLE[("route table<br/>in-memory snapshot, synced from<br/>control plane every 5s")]
    end

    CTRL["Control plane<br/>/api/v1/internal/routes"] -.->|"periodic sync"| TABLE

    REQ --> ADDR
    ADDR -->|"unknown host"| E404["404 route_not_found"]
    ADDR --> STALE
    STALE -->|"stale"| E503["503 route_data_stale"]
    STALE -->|"fresh"| TABLE
    TABLE -->|"no such route"| E404

    subgraph SPLIT_KIND["Kind split — workload vs model"]
        KIND{"deployment kind"}
    end

    TABLE --> KIND

    subgraph SPLIT_API["API compatibility split — model deployments only"]
        APIR["api.Router — fixed allowlist<br/>anything unregistered → 404"]
        OPENAI["openai provider<br/>POST /v1/chat/completions"]
        NATIVE["native provider<br/>POST /chat/run"]
        MODELS["openai provider<br/>GET /v1/models<br/>(transparent to runtime's list)"]
        DEV["dev provider — dev-only, opt-in<br/>ANY /__dev/* raw passthrough"]
        GUARD["shared chat handler<br/>api.ServeChatCompletion<br/>task guard + pin model to deployment"]
    end

    KIND -->|"workload (nginx / UI)<br/>full surface kept"| PASS["passthrough<br/>path + body untouched"]
    KIND -->|"model_inference<br/>fixed surface only"| APIR

    APIR -->|"POST /v1/chat/completions"| OPENAI
    APIR -->|"POST /chat/run"| NATIVE
    APIR -->|"GET /v1/models"| MODELS
    APIR -->|"POST /__dev/*"| DEV
    APIR -->|"anything else / wrong method"| E405["404 / 405"]

    OPENAI --> GUARD
    NATIVE --> GUARD
    GUARD -->|"task not chat-capable"| E400["400 unsupported_task"]
    GUARD --> FWD

    subgraph FWD_LANE["Forwarding — every lane merges HERE"]
        FWD["Server.Forward<br/>forward.go"]
        ADM["admission<br/>RPM + concurrency per route<br/>(global ceilings apply)"]
        PICK["balancer pick<br/>round-robin over ready nodes"]
        PROXY["ReverseProxy<br/>proxy.go<br/>X-Orcn-Container / X-Orcn-Port<br/>SSE-safe streaming"]
    end

    PASS --> FWD
    MODELS --> FWD
    DEV --> FWD

    FWD --> ADM
    ADM -->|"over limit"| E429["429 + Retry-After"]
    ADM --> PICK
    PICK -->|"none ready"| E503N["503 no_healthy_nodes"]
    PICK --> PROXY
    PROXY -->|"dial / transport failure"| E502["502 upstream_unavailable"]

    NODE["node<br/>(node-agent proxy → container)"]
    PROXY --> NODE

    NODE -.->|"response / SSE streams back<br/>byte-for-byte, runtime errors untouched"| PROXY
    PROXY -.->|"admission slot released after response"| ADM
```

## The main boxes, in order

| # | Box | File | What splits/merges |
| --- | --- | --- | --- |
| 1 | Address resolution | `address.go` | **org + deployment split.** Host → route key. The only file allowed to parse the request address. |
| 2 | Route table | `route_table.go`, `route_sync.go` | Snapshot from control plane every 5s; stale → 503. |
| 3 | Kind split | `server.go` | **workload** → full passthrough lane; **model_inference** → fixed API lane. |
| 4 | API router | `api/router.go` | **Protocol split.** Only registered endpoints exist; rest is 404/405. |
| 5 | Providers | `api/openai/`, `api/native/`, `api/dev/` | One provider per protocol. New protocol = new package + one line in `apiProviders()`. |
| 6 | Shared chat impl | `api/chat.go` | `/v1/chat/completions` and `/chat/run` converge here; model pinned, unknown fields preserved. |
| 7 | Forward | `forward.go` | **All lanes merge.** Admission → balancer → proxy, identical for every front door. |
| 8 | Proxy | `proxy.go` | Node selected, `X-Orcn-*` headers added, streamed to the node. |

After the node, the response/SSE streams back through the same proxy
byte-for-byte — no rewriting, runtime errors pass through unchanged.

## Error exits

`404` unknown host/path · `503` stale snapshot · `405` wrong method ·
`400` non-chat task · `500` no model configured · `413` body too large ·
`429` admission limit · `503` no healthy nodes · `502` upstream failure.

All errors use the OpenAI-shaped envelope from `api.WriteError`.

## Package layout

```
services/ingress/
  server.go       entry, composition, apiProviders()
  address.go      request address → route key (single source of truth)
  route_sync.go   control-plane snapshot fetch
  route_table.go  snapshot → immutable route table
  forward.go      admission + node pick + proxy call
  proxy.go        transports + ReverseProxy builder
  headers.go      internal header constants
  config.go       env-derived settings
  admission.go    RPM/concurrency budgets
  api/            fixed public surface (see api/README.md)
```
