// Package openai exposes the OpenAI-compatible model API for a deployment.
package openai

import (
	"net/http"

	"orcn/services/ingress/api"
)

const (
	PathChatCompletions = "/v1/chat/completions"
	PathModels          = "/v1/models"
)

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
			Path:    PathChatCompletions,
			Handler: p.handleChatCompletions,
		},
		{
			Method:  http.MethodGet,
			Path:    PathModels,
			Handler: p.handleModels,
		},
	}
}
