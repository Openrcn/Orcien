package ingress

import (
	"net"
	"net/http"
	"net/http/httputil"
	"strconv"
	"time"

	"orcn/models"
	"orcn/services/ingress/api"
)

const (
	proxyFlushInterval = 100 * time.Millisecond

	defaultMaxConnsPerHost = 200
	maxIdleConns           = 1000
	dialTimeout            = 15 * time.Second
	keepAliveInterval      = 30 * time.Second
	idleConnTimeout        = 90 * time.Second
	tlsHandshakeTimeout    = 10 * time.Second
	expectContinueTimeout  = 1 * time.Second
)

func (s *Server) newReverseProxy(route *CachedRoute, node *CachedNode) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(node.TargetURL)
			pr.Out.Host = node.TargetURL.Host
			pr.SetXForwarded()

			if node.ContainerID != "" {
				pr.Out.Header.Set(headerContainer, node.ContainerID)
			}
			if node.Port != 0 {
				pr.Out.Header.Set(headerPort, strconv.Itoa(node.Port))
			}
		},
		Transport:     s.transportFor(route.Kind),
		FlushInterval: proxyFlushInterval,
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			ingressLog.Error("Proxy error route=%s node=%s: %v", route.Name, node.ID, err)
			api.WriteError(w, api.UpstreamUnavailable())
		},
	}
}

func (s *Server) transportFor(kind string) *http.Transport {
	if kind == models.WorkloadTypeWorkload {
		return s.workloadTransport
	}
	return s.inferenceTransport
}

func newTransport(cfg Config) *http.Transport {
	maxConns := cfg.MaxConnsPerHost
	if maxConns <= 0 {
		maxConns = defaultMaxConnsPerHost
	}
	return &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   dialTimeout,
			KeepAlive: keepAliveInterval,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          maxIdleConns,
		MaxIdleConnsPerHost:   maxConns,
		MaxConnsPerHost:       maxConns,
		IdleConnTimeout:       idleConnTimeout,
		TLSHandshakeTimeout:   tlsHandshakeTimeout,
		ExpectContinueTimeout: expectContinueTimeout,
	}
}
