// Package native exposes Orcien's first-party model-call endpoint.
//
// /chat/run accepts the same OpenAI-compatible chat body as
// /v1/chat/completions: messages, stream, temperature, tools, and any runtime
// extension fields. The model field is optional; ingress pins it to the model
// served by the selected deployment. Responses are returned from the runtime
// unchanged so clients can share one parser with the OpenAI endpoint.
package native

import (
	"net/http"

	"orcn/services/ingress/api"
)

const PathChatRun = "/chat/run"

type provider struct {
	forwarder    api.Forwarder
	maxBodyBytes int64
}

func New(forwarder api.Forwarder, maxBodyBytes int64) api.Provider {
	return &provider{
		forwarder:    forwarder,
		maxBodyBytes: maxBodyBytes,
	}
}

func (p *provider) Routes() []api.Route {
	return []api.Route{
		{
			Method:  http.MethodPost,
			Path:    PathChatRun,
			Handler: p.handleChatRun,
		},
	}
}
