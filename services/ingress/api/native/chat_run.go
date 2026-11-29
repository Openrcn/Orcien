package native

import (
	"net/http"

	"orcn/services/ingress/api"
	"orcn/services/ingress/api/openai"
)

func (p *provider) handleChatRun(
	ctx *api.RequestContext,
	w http.ResponseWriter,
	r *http.Request,
) {
	api.ServeChatCompletion(p.forwarder, ctx, w, r, p.maxBodyBytes, openai.PathChatCompletions)
}
