# Development-only raw passthrough

`/__dev/<path>` is proxied verbatim to the deployment root, giving full access
to the runtime's own API for debugging. It bypasses the fixed model-call
surface.

## Enabling

1. `INGRESS_DEV_WILDCARD=1` (default `0`)
2. `APP_ENV` must be `development` (or empty/`dev`); any other environment
   blocks it even if the flag is set

To remove the endpoint entirely, comment out the dev block in
`services/ingress/server.go` → `apiProviders()`.

## Examples

```bash
# Runtime's own model list
curl http://llama.default.localhost:27101/__dev/v1/models

# Runtime's chat endpoint without any rewriting
curl http://llama.default.localhost:27101/__dev/v1/chat/completions \
  -H 'Content-Type: application/json' \
  -d '{"model": "org/model", "messages": [{"role": "user", "content": "hi"}]}'

# Anything else the deployment serves
curl http://llama.default.localhost:27101/__dev/health
```

## Warning

Full access, no auth, no path allowlist. Development only.
