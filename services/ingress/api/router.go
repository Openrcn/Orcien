package api

import (
	"net/http"
	"sort"
	"strings"
)

// MethodAny registers a route for every HTTP method.
const MethodAny = ""

// RequestContext is the identity feed for API handlers. Ingress resolves it
// once from the request address (services/ingress/address.go) and hands it to
// every provider. Handlers must never parse the URL or host themselves; if
// addressing changes, only ingress resolution changes.
type RequestContext struct {
	// Public address identity. RouteKey is the resolved route; the rest is
	// authoritative data from the control-plane snapshot.
	RouteKey       string
	DeploymentID   string
	DeploymentName string
	OrganizationID string

	// Deployment metadata for gating and upstream calls.
	Host      string
	ModelID   string
	Task      string
	Kind      string
	RuntimeID string
}

type Handler func(ctx *RequestContext, w http.ResponseWriter, r *http.Request)

// Route is one fixed public endpoint. Prefix routes are reserved for the
// development-only wildcard; production routes must be exact paths.
type Route struct {
	Method  string
	Path    string
	Prefix  bool
	Handler Handler
}

// Provider contributes a group of routes. Adding a protocol (for example
// Anthropic) means adding one provider package and registering it once.
type Provider interface {
	Routes() []Route
}

type prefixRoute struct {
	method  string
	path    string
	handler Handler
}

// Router dispatches only the registered endpoints. Everything else receives a
// JSON 404, which is what closes the deployment's full API surface.
type Router struct {
	exact    map[string]map[string]Handler
	prefixes []prefixRoute
}

func NewRouter(providers ...Provider) *Router {
	router := &Router{exact: make(map[string]map[string]Handler)}
	for _, provider := range providers {
		for _, route := range provider.Routes() {
			router.register(route)
		}
	}
	return router
}

func (r *Router) register(route Route) {
	method := normalizeMethod(route.Method)
	if route.Prefix {
		r.prefixes = append(r.prefixes, prefixRoute{
			method:  method,
			path:    route.Path,
			handler: route.Handler,
		})
		return
	}

	methods := r.exact[route.Path]
	if methods == nil {
		methods = make(map[string]Handler)
		r.exact[route.Path] = methods
	}
	methods[method] = route.Handler
}

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request, ctx *RequestContext) {
	if methods, ok := r.exact[req.URL.Path]; ok {
		if handler, ok := methods[req.Method]; ok {
			handler(ctx, w, req)
			return
		}
		if handler, ok := methods[MethodAny]; ok {
			handler(ctx, w, req)
			return
		}
		w.Header().Set(HeaderAllow, strings.Join(allowedMethods(methods), ", "))
		WriteError(w, MethodNotAllowed())
		return
	}

	for _, prefix := range r.prefixes {
		if !strings.HasPrefix(req.URL.Path, prefix.path) {
			continue
		}
		if prefix.method == MethodAny || prefix.method == req.Method {
			prefix.handler(ctx, w, req)
			return
		}
		w.Header().Set(HeaderAllow, prefix.method)
		WriteError(w, MethodNotAllowed())
		return
	}

	WriteError(w, RouteNotFound())
}

func normalizeMethod(method string) string {
	if method == "" {
		return MethodAny
	}
	return strings.ToUpper(method)
}

func allowedMethods(methods map[string]Handler) []string {
	set := make(map[string]struct{})
	for method := range methods {
		if method == MethodAny {
			for _, methodName := range []string{
				http.MethodGet,
				http.MethodHead,
				http.MethodPost,
				http.MethodPut,
				http.MethodPatch,
				http.MethodDelete,
				http.MethodOptions,
			} {
				set[methodName] = struct{}{}
			}
			continue
		}
		set[method] = struct{}{}
	}

	allowed := make([]string, 0, len(set))
	for method := range set {
		allowed = append(allowed, method)
	}
	sort.Strings(allowed)
	return allowed
}
