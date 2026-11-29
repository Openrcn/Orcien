# OpenAI-compatible model API

Served by ingress on a deployment host. Only the fixed endpoints below are
served; every other path returns a JSON 404.

```text
Base:  http://<deployment>.<org>.<APP_DOMAIN>[:INGRESS_PORT]
Local: http://llama.default.localhost:27101
```

## Endpoints

### `POST /v1/chat/completions`

Full OpenAI-compatible chat completions, including SSE streaming. The request
`model` field is optional — ingress pins it to the model served by the selected
deployment. Runtime-specific fields (`top_k`, `guided_json`, tool parsers, ...)
are forwarded unchanged.

```bash
curl http://llama.default.localhost:27101/v1/chat/completions \
  -H 'Content-Type: application/json' \
  -d '{
    "model": "anything",
    "messages": [{"role": "user", "content": "hi"}],
    "stream": false
  }'
```

Streaming uses `stream: true` and returns the runtime's SSE bytes as-is.

### `GET /v1/models`

Transparent proxy to the runtime's own model list (vLLM, SGLang, Ollama).
Orcien does not invent model metadata today; the future AI gateway will own a
platform-level `/v1/models` endpoint instead.

```bash
curl http://llama.default.localhost:27101/v1/models
```

## Errors

```json
{
  "error": {
    "message": "No model route matches this host.",
    "type": "invalid_request_error",
    "param": null,
    "code": "route_not_found"
  }
}
```

| Status | Code | Meaning |
| --- | --- | --- |
| 400 | `invalid_json` / `messages_required` | Body problem |
| 400 | `unsupported_task` | Deployment is not a chat-capable model |
| 404 | `route_not_found` | Unknown path or host |
| 405 | `method_not_allowed` | Wrong method |
| 413 | `request_too_large` | Body exceeds `INGRESS_MAX_REQUEST_BODY_BYTES` |
| 429 | `too_many_requests` | Admission limit |
| 502 | `upstream_unavailable` | Runtime did not respond |
| 503 | `no_healthy_nodes` / `route_data_stale` | No replica ready / cache stale |

## Roadmap (paths only)

- `POST /v1/embeddings`
- `POST /v1/images/generations`
- `POST /v1/images/edits`
- `POST /v1/audio/transcriptions`
- `POST /v1/audio/speech`

Auth/API keys are part of the future AI gateway, not this surface.
