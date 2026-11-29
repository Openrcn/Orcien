package ingress

import (
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"orcn/core/logger"
	"orcn/models"
	"orcn/services/ingress/api"
	"orcn/services/ingress/api/dev"
	"orcn/services/ingress/api/native"
	"orcn/services/ingress/api/openai"
)

var ingressLog = logger.New("INGRESS")

type Server struct {
	apiURL    string
	cfg       Config
	apiRouter *api.Router

	mu         sync.RWMutex
	routes     map[string]*CachedRoute
	admission  *AdmissionController
	syncClient *http.Client
	lastSyncNS atomic.Int64

	workloadTransport  *http.Transport
	inferenceTransport *http.Transport
}

func New(apiURL string, cfg Config) *Server {
	s := &Server{
		apiURL:             apiURL,
		cfg:                cfg,
		routes:             make(map[string]*CachedRoute),
		admission:          NewAdmissionController(cfg),
		syncClient:         &http.Client{Timeout: syncRequestTimeout},
		workloadTransport:  newTransport(cfg),
		inferenceTransport: newTransport(cfg),
	}
	s.apiRouter = api.NewRouter(s.apiProviders()...)
	s.StartCacheSync()
	return s
}

// apiProviders lists every public model-call protocol. Adding Anthropic later
// means adding one package here and nothing else.
func (s *Server) apiProviders() []api.Provider {
	providers := []api.Provider{
		openai.New(s, s.cfg.MaxRequestBodyBytes),
		native.New(s, s.cfg.MaxRequestBodyBytes),
	}

	// Development-only raw passthrough. It is opt-in and blocked outside a
	// development environment. Comment this block out to remove the endpoint
	// entirely.
	if s.cfg.DevWildcard && s.cfg.IsDevelopment() {
		providers = append(providers, dev.New(s))
	}

	return providers
}

func (s *Server) StartCacheSync() {
	ingressLog.Info("Starting highly-optimized memory cache sync...")
	go func() {
		time.Sleep(syncStartupDelay)
		s.syncRoutes()

		interval := s.cfg.SyncInterval
		if interval <= 0 {
			interval = defaultSyncInterval
		}
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			s.syncRoutes()
		}
	}()
}

func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		routeKey, matched := s.routeKeyForHost(r.Host)
		if !matched || routeKey == "" {
			api.WriteError(w, api.RouteNotFound())
			return
		}

		if s.routesAreStale() {
			api.WriteError(w, api.RouteDataStale())
			return
		}

		route, ok := s.lookupRoute(routeKey)
		if !ok {
			api.WriteError(w, api.RouteNotFound())
			return
		}

		// Workloads (web apps, UIs) keep their full HTTP surface. Model
		// deployments are restricted to the fixed API router below.
		if route.Kind == models.WorkloadTypeWorkload {
			if err := s.Forward(w, r, api.ForwardRequest{
				RouteKey: route.Name,
			}); err != nil {
				api.WriteError(w, err)
			}
			return
		}

		s.apiRouter.ServeHTTP(w, r, &api.RequestContext{
			RouteKey:       route.Name,
			DeploymentID:   route.DeploymentID,
			DeploymentName: route.DeploymentName,
			OrganizationID: route.OrganizationID,

			Host:      r.Host,
			ModelID:   route.ModelID,
			Task:      route.Task,
			Kind:      route.Kind,
			RuntimeID: route.RuntimeID,
		})
	})
}

func (s *Server) routesAreStale() bool {
	if s.cfg.RouteStaleAfter <= 0 {
		return false
	}
	last := s.lastSyncNS.Load()
	return last == 0 || time.Since(time.Unix(0, last)) > s.cfg.RouteStaleAfter
}
