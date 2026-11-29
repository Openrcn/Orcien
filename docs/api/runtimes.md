# Runtimes API

This API exposes the registered inference runtimes (e.g. vLLM, Ollama) and their configuration schemas.

## 1. List Runtimes
Returns every runtime registered in the gateway together with the model tasks (modalities) it supports. This is the single source of truth for the runtime and modality selectors in clients, so adding a new runtime plugin only requires registering it in `services/gateway/main.go` — no API or frontend changes.

**Endpoint:** `GET /api/v1/runtimes`

### cURL Example
```bash
curl -X GET "http://localhost:27100/api/v1/runtimes"
```

### Response Example
```json
{
  "runtimes": [
    {
      "id": "ollama",
      "name": "Ollama",
      "tasks": [
        { "id": "text-generation", "name": "Text Generation", "description": "Autoregressive chat and completion models." },
        { "id": "multimodal", "name": "Multimodal", "description": "Models that accept image, video or audio alongside text." },
        { "id": "embedding", "name": "Embedding", "description": "Models that turn text into dense vector representations." },
        { "id": "decision", "name": "Decision", "description": "Fast, typed classification models for routing and decisions." }
      ],
      "capabilities": [
        { "id": "tools", "name": "Tool use", "description": "Models that can call tools / function calling." },
        { "id": "thinking", "name": "Thinking", "description": "Models with explicit reasoning traces." },
        { "id": "vision", "name": "Vision", "description": "Models that accept images alongside text." }
      ]
    },
    {
      "id": "vllm",
      "name": "vLLM",
      "tasks": [
        { "id": "text-generation", "name": "Text Generation", "description": "Autoregressive chat and completion models." },
        { "id": "multimodal", "name": "Multimodal", "description": "Models that accept image, video or audio alongside text." },
        { "id": "embedding", "name": "Embedding", "description": "Models that turn text into dense vector representations." },
        { "id": "score", "name": "Reranker", "description": "Cross-encoder models that score query-document pairs." }
      ],
      "capabilities": []
    }
  ],
  "tasks": [
    { "id": "text-generation", "name": "Text Generation", "description": "Autoregressive chat and completion models." },
    { "id": "multimodal", "name": "Multimodal", "description": "Models that accept image, video or audio alongside text." },
    { "id": "embedding", "name": "Embedding", "description": "Models that turn text into dense vector representations." },
    { "id": "score", "name": "Reranker", "description": "Cross-encoder models that score query-document pairs." }
  ]
}
```
> [!NOTE]
> `runtimes[].tasks` is scoped per runtime; the top-level `tasks` array is the de-duplicated union of all tasks in display order. Clients should render the modality selector from the tasks of the selected runtime (e.g. picking vLLM hides `decision`, which only Ollama serves) and the runtime selector from the runtimes that support the selected task. `runtimes[].capabilities` lists the generic facets (`tools`, `thinking`, `vision`) each runtime can filter on during search.

---

## 2. Get Runtime Schema
Retrieves the "Advanced Configuration" schema for a specific runtime. This schema defines the parameters (e.g., memory utilization, prefix caching) that the frontend should display when configuring a workload.

**Endpoint:** `GET /api/v1/runtimes/schema`

### Query Parameters
*   `runtime` (string, required): The ID of the runtime (e.g., `vllm`, `ollama`).

### cURL Example
```bash
curl -X GET "http://localhost:27100/api/v1/runtimes/schema?runtime=vllm"
```

### Response Example
```json
{
  "runtime": "vllm",
  "schema": [
    {
      "key": "gpu_memory_utilization",
      "name": "GPU Memory Utilization",
      "description": "Fraction of GPU VRAM to allocate for the model and KV cache.",
      "type": "range",
      "default": "0.80",
      "min": 0.1,
      "max": 1.0,
      "step": 0.05,
      "important": true,
      "options": null
    },
    {
      "key": "max_model_len",
      "name": "Max Context Length",
      "description": "Maximum sequence length. Leave empty to let vLLM automatically use the model's default maximum.",
      "type": "number",
      "default": "",
      "min": 512,
      "max": null,
      "step": null,
      "important": true,
      "options": null
    },
    {
      "key": "tensor_parallel",
      "name": "Tensor Parallel Size",
      "description": "Number of GPUs to use (0=Disable, 2, 4, 8).",
      "type": "select",
      "default": "0",
      "min": null,
      "max": null,
      "step": null,
      "important": true,
      "options": [
        "0",
        "2",
        "4",
        "8"
      ]
    },
    {
      "key": "kv_cache_dtype",
      "name": "KV Cache Data Type",
      "description": "Optional KV cache precision.",
      "type": "select",
      "default": "auto",
      "min": null,
      "max": null,
      "step": null,
      "important": false,
      "options": [
        "auto",
        "fp8"
      ]
    }
  ]
}
```
> [!NOTE]
> The schema directly matches the `core.ConfigOption` struct. The frontend uses this array to dynamically build the settings form during workload creation.
>
> - `important: true` marks options that belong in the always-visible settings card; the rest collapse into "Advanced settings". It is a display hint only — it never implies the value is required (empty values fall back to the runtime default).
> - `type: "range"` renders a slider; clients without slider support should fall back to a plain number input. `min`/`max`/`step` carry the slider bounds.
