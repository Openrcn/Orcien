// Package dev provides a development-only raw passthrough to a deployment.
//
// It is never registered in production. When enabled, /__dev/<path> is proxied
// verbatim to the deployment root, giving full access to the runtime's own API
// for debugging. Registration lives in services/ingress/server.go.
package dev

import (
	"net/http"
	"strings"

	"orcn/services/ingress/api"
)

const (
	PathPrefix = "/__dev/"
	pathRoot   = "/"
)

type provider struct {
	forwarder api.Forwarder
}

func New(forwarder api.Forwarder) api.Provider {
	return &provider{forwarder: forwarder}
}

func (p *provider) Routes() []api.Route {
	return []api.Route{
		{
			Method:  api.MethodAny,
			Path:    PathPrefix,
			Prefix:  true,
			Handler: p.handleWildcard,
		},
	}
}

func (p *provider) handleWildcard(
	ctx *api.RequestContext,
	w http.ResponseWriter,
	r *http.Request,
) {
	upstreamPath := strings.TrimPrefix(r.URL.Path, PathPrefix)
	switch {
	case upstreamPath == "":
		upstreamPath = pathRoot
	case !strings.HasPrefix(upstreamPath, pathRoot):
		upstreamPath = pathRoot + upstreamPath
	}

	if err := p.forwarder.Forward(w, r, api.ForwardRequest{
		RouteKey:     ctx.RouteKey,
		UpstreamPath: upstreamPath,
	}); err != nil {
		api.WriteError(w, err)
	}
}
