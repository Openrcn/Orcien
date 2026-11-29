package api

import "net/http"

// ServeChatCompletion is the shared implementation behind /v1/chat/completions
// and /chat/run. Both front doors accept the same body, pin the model to the
// selected deployment, and forward to the runtime's OpenAI endpoint.
func ServeChatCompletion(
	forwarder Forwarder,
	ctx *RequestContext,
	w http.ResponseWriter,
	r *http.Request,
	maxBodyBytes int64,
	upstreamPath string,
) {
	if err := RequireChatTask(ctx.Task); err != nil {
		WriteError(w, err)
		return
	}
	if ctx.ModelID == "" {
		WriteError(w, ModelNotConfigured())
		return
	}

	body, err := ReadJSONBody(w, r, maxBodyBytes)
	if err != nil {
		WriteBodyError(w, err)
		return
	}

	body, err = NormalizeChatBody(body, ctx.ModelID)
	if err != nil {
		WriteBodyError(w, err)
		return
	}

	if err := forwarder.Forward(w, r, ForwardRequest{
		RouteKey:     ctx.RouteKey,
		UpstreamPath: upstreamPath,
		Body:         body,
		ContentType:  ContentTypeJSON,
	}); err != nil {
		WriteError(w, err)
	}
}
