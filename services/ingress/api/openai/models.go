package openai

import (
	"net/http"

	"orcn/services/ingress/api"
)

// handleModels is a transparent proxy to the runtime's own model list. Orcien
// does not invent model metadata today; the future AI gateway will own a
// platform-level /v1/models endpoint instead.
func (p *provider) handleModels(
	ctx *api.RequestContext,
	w http.ResponseWriter,
	r *http.Request,
) {
	if err := p.forwarder.Forward(w, r, api.ForwardRequest{
		RouteKey:     ctx.RouteKey,
		UpstreamPath: PathModels,
	}); err != nil {
		api.WriteError(w, err)
	}
}
