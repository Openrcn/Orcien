# Orcien native model API

Orcien's first-party model-call surface. It does the same work as
`/v1/chat/completions`: the request body is the OpenAI-compatible chat shape,
ingress pins `model` to the deployment's model, and responses are returned from
the runtime unchanged so one parser serves both endpoints.

```text
Base:  http://<deployment>.<org>.<APP_DOMAIN>[:INGRESS_PORT]
Local: http://llama.default.localhost:27101
```

## Endpoints

### `POST /chat/run`

```bash
curl http://llama.default.localhost:27101/chat/run \
  -H 'Content-Type: application/json' \
  -d '{
    "messages": [{"role": "user", "content": "hi"}],
    "stream": false,
    "temperature": 0.7,
    "max_tokens": 256
  }'
```

- `messages` is required and must be a non-empty array
- `model` is optional and is ignored; the deployment decides
- all other fields (`tools`, `response_format`, runtime extensions, ...) are
  forwarded unchanged
- `stream: true` streams the runtime's SSE bytes as-is

## Errors

Same envelope and codes as the OpenAI-compatible endpoint
(see `../openai/README.md`).

## Roadmap (paths only)

Naming is finalized when each surface is implemented:

- `POST /embeddings/run` — embedding models
- `POST /rerank/run` — reranker / cross-encoder scoring
- `POST /images/run` — image generation
- `POST /videos/run` — video generation
