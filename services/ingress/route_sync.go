package ingress

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"orcn/models"
)

const (
	syncRequestTimeout  = 10 * time.Second
	syncStartupDelay    = time.Second
	defaultSyncInterval = 5 * time.Second
)

func (s *Server) syncRoutes() {
	deployments, err := s.fetchDeployments()
	if err != nil {
		ingressLog.Error("Error syncing routes from API: %v", err)
		return
	}

	table := buildRouteTable(deployments)

	s.mu.Lock()
	s.routes = table
	s.mu.Unlock()
	s.lastSyncNS.Store(time.Now().UnixNano())
}

func (s *Server) fetchDeployments() ([]models.Deployment, error) {
	req, err := http.NewRequest(http.MethodGet, s.apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build route request: %w", err)
	}
	if s.cfg.InternalAPIToken != "" {
		req.Header.Set(headerAuthorization, authorizationBearerPrefix+s.cfg.InternalAPIToken)
	}

	resp, err := s.syncClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch routes: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("route API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read route response: %w", err)
	}

	var deployments []models.Deployment
	if err := json.Unmarshal(body, &deployments); err != nil {
		return nil, fmt.Errorf("decode route response: %w", err)
	}
	return deployments, nil
}
