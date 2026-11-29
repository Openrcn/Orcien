package ingress

import (
	"bytes"
	"errors"
	"io"
	"net/http"

	"orcn/services/ingress/api"
)

// Forward admits, selects a ready node, and proxies one request. It is the
// single place where admission, load balancing, and transport selection meet,
// so every front door gets identical behavior.
func (s *Server) Forward(
	w http.ResponseWriter,
	r *http.Request,
	req api.ForwardRequest,
) error {
	route, ok := s.lookupRoute(req.RouteKey)
	if !ok {
		return api.RouteNotFound()
	}

	release, err := s.admission.Acquire(route.Name, route.Kind, route.Policy)
	if err != nil {
		switch {
		case errors.Is(err, ErrRateLimited):
			w.Header().Set(headerRetryAfter, retryAfterRateLimited)
			return api.TooManyRequests()
		case errors.Is(err, ErrConcurrencyLimited):
			w.Header().Set(headerRetryAfter, retryAfterConcurrency)
			return api.TooManyRequests()
		default:
			ingressLog.Error("Admission error route=%s: %v", route.Name, err)
			return api.Internal()
		}
	}
	defer release()

	if route.Balancer == nil {
		return api.NoHealthyNodes()
	}
	node, err := route.Balancer.Pick(route.Nodes)
	if err != nil {
		return api.NoHealthyNodes()
	}

	outReq := r.Clone(r.Context())
	outReq.RequestURI = ""
	if req.UpstreamPath != "" {
		outReq.URL.Path = req.UpstreamPath
		outReq.URL.RawPath = ""
	}
	if req.Body != nil {
		outReq.Body = io.NopCloser(bytes.NewReader(req.Body))
		outReq.ContentLength = int64(len(req.Body))
		outReq.TransferEncoding = nil
		outReq.Header.Del(headerContentLength)
	}
	if req.ContentType != "" {
		outReq.Header.Set(api.HeaderContentType, req.ContentType)
	}

	s.newReverseProxy(route, node).ServeHTTP(w, outReq)
	return nil
}

func (s *Server) lookupRoute(routeKey string) (*CachedRoute, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	route, ok := s.routes[routeKey]
	return route, ok
}
