package ingress

import (
	"net"
	"strings"

	"orcn/pkg/routing"
)

const (
	localhostHost      = "localhost"
	hostLabelSeparator = "."
)

// This file is the single place that turns an incoming request address into a
// route key. If addressing ever changes (host-based today, path-based like
// /<org>/<deployment>/v1/... tomorrow, a gateway URL, ...), edit this file and
// the call site in server.go only. API providers never parse URLs; they receive
// the resolved identity in api.RequestContext.
//
// routeKeyForHost maps a public Host header to a route key. The bool reports
// whether the host belongs to this ingress at all; an empty key with a true
// bool means the base domain was requested and no route can be selected.
func (s *Server) routeKeyForHost(host string) (string, bool) {
	host = hostWithoutPort(host)

	switch {
	case host == s.cfg.AppDomain:
		return "", true
	case strings.HasSuffix(host, hostLabelSeparator+s.cfg.AppDomain):
		return routing.NormalizeRouteKey(strings.TrimSuffix(host, hostLabelSeparator+s.cfg.AppDomain)), true
	case host == localhostHost:
		return "", true
	case strings.HasSuffix(host, hostLabelSeparator+localhostHost):
		return routing.NormalizeRouteKey(strings.TrimSuffix(host, hostLabelSeparator+localhostHost)), true
	default:
		return "", false
	}
}

func hostWithoutPort(host string) string {
	if withoutPort, _, err := net.SplitHostPort(host); err == nil {
		host = withoutPort
	}
	return strings.TrimSuffix(host, ".")
}
