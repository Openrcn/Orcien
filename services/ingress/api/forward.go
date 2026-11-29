package api

import "net/http"

// ForwardRequest is the ingress-side description of an upstream model call.
// An empty UpstreamPath keeps the original request path and escaped path; an
// empty Body streams the original request body. Non-empty values replace them.
type ForwardRequest struct {
	RouteKey     string
	UpstreamPath string
	Body         []byte
	ContentType  string
}

// Forwarder is implemented by the ingress server. Keeping it as an interface
// lets every API provider stay independent of routing, admission, and proxying.
type Forwarder interface {
	Forward(w http.ResponseWriter, r *http.Request, req ForwardRequest) error
}
