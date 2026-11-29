package openai

import (
	"net/http"

	"orcn/services/ingress/api"
)

func (p *provider) handleChatCompletions(
	ctx *api.RequestContext,
	w http.ResponseWriter,
	r *http.Request,
) {
	api.ServeChatCompletion(p.forwarder, ctx, w, r, p.maxBodyBytes, PathChatCompletions)
}
