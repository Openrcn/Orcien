package ingress

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"orcn/core"
	"orcn/models"
	"orcn/pkg/balancer"
	"orcn/pkg/routing"
)

const (
	schemeHTTP      = "http"
	schemeHTTPS     = "https"
	schemeSeparator = "://"

	defaultEndpointProtocol = schemeHTTP
	nodeShortIDLength       = 8

	nodeRouteKeyFormat     = "%s.%s"
	nodePortRouteKeyFormat = "%s-%d.%s"
)

type CachedNode struct {
	ID          string
	TargetURL   *url.URL
	ContainerID string
	Port        int
	Active      int32
}

type CachedRoute struct {
	Name           string
	DeploymentID   string
	DeploymentName string

	OrganizationID string

	ModelID   string
	Kind      string
	Task      string
	RuntimeID string

	Policy   AdmissionPolicy
	Nodes    []*CachedNode
	Balancer balancer.LoadBalancer[*CachedNode]
}

type routeMeta struct {
	organizationID string
	deploymentID   string
	deploymentName string

	modelID   string
	kind      string
	task      string
	runtimeID string
	policy    AdmissionPolicy
}

type routeTarget struct {
	nodeID      string
	targetURL   *url.URL
	containerID string
	port        int
}

// buildRouteTable is a pure transformation from the control-plane deployment
// snapshot into the immutable route table served by ingress. Keeping it pure
// makes route publication testable without a database or HTTP server.
func buildRouteTable(deployments []models.Deployment) map[string]*CachedRoute {
	table := make(map[string]*CachedRoute)

	for _, deployment := range deployments {
		routeKey := routing.NormalizeRouteKey(deployment.RouteKey)
		if routeKey == "" {
			continue
		}

		meta := routeMeta{
			organizationID: deployment.OrganizationID,
			deploymentID:   deployment.ID,
			deploymentName: deployment.Name,

			modelID:   deployment.ModelID,
			kind:      deployment.WorkloadType,
			task:      deployment.Task,
			runtimeID: deployment.RuntimeID,
			policy: AdmissionPolicy{
				RequestsPerMinute:     deployment.RequestsPerMinute,
				BurstRequests:         deployment.BurstRequests,
				MaxConcurrentRequests: deployment.MaxConcurrentRequests,
			},
		}

		for _, node := range deployment.Nodes {
			if node.AppStatus != models.AppReady {
				continue
			}

			endpoints, err := parseEndpoints(node.EndpointsJSON)
			if err != nil || len(endpoints) == 0 {
				continue
			}

			shortID := shortNodeID(node.ID)
			if target, ok := targetFromEndpoint(node.ID, primaryEndpoint(endpoints)); ok {
				addRouteTarget(table, routeKey, meta, target)
				if shortID != "" {
					addRouteTarget(table, nodeRouteKey(shortID, routeKey), meta, target)
				}
			}

			if shortID == "" {
				continue
			}
			for _, endpoint := range endpoints {
				if endpoint.Port <= 0 {
					continue
				}
				target, ok := targetFromEndpoint(node.ID, endpoint)
				if !ok {
					continue
				}
				addRouteTarget(table, nodePortRouteKey(shortID, endpoint.Port, routeKey), meta, target)
			}
		}
	}

	return table
}

func addRouteTarget(
	table map[string]*CachedRoute,
	routeName string,
	meta routeMeta,
	target routeTarget,
) {
	routeKey := routing.NormalizeRouteKey(routeName)
	if routeKey == "" {
		return
	}

	route := table[routeKey]
	if route == nil {
		route = &CachedRoute{
			Name:           routeKey,
			DeploymentID:   meta.deploymentID,
			DeploymentName: meta.deploymentName,

			OrganizationID: meta.organizationID,

			ModelID:   meta.modelID,
			Kind:      meta.kind,
			Task:      meta.task,
			RuntimeID: meta.runtimeID,

			Policy:   meta.policy,
			Balancer: balancer.New[*CachedNode](balancer.StrategyRoundRobin),
		}
		table[routeKey] = route
	}

	for _, node := range route.Nodes {
		if node.ID == target.nodeID {
			return
		}
	}

	route.Nodes = append(route.Nodes, &CachedNode{
		ID:          target.nodeID,
		TargetURL:   target.targetURL,
		ContainerID: target.containerID,
		Port:        target.port,
	})
}

func parseEndpoints(raw string) ([]core.Endpoint, error) {
	var endpoints []core.Endpoint
	if err := json.Unmarshal([]byte(raw), &endpoints); err != nil {
		return nil, err
	}
	return endpoints, nil
}

func primaryEndpoint(endpoints []core.Endpoint) core.Endpoint {
	for _, endpoint := range endpoints {
		if endpoint.Primary {
			return endpoint
		}
	}
	return endpoints[0]
}

func targetFromEndpoint(nodeID string, endpoint core.Endpoint) (routeTarget, bool) {
	if endpoint.BaseURL == "" {
		return routeTarget{}, false
	}
	targetURL, err := endpointURL(endpoint)
	if err != nil {
		return routeTarget{}, false
	}
	return routeTarget{
		nodeID:      nodeID,
		targetURL:   targetURL,
		containerID: endpoint.ContainerID,
		port:        endpoint.Port,
	}, true
}

func endpointURL(endpoint core.Endpoint) (*url.URL, error) {
	baseURL := endpoint.BaseURL
	if !strings.HasPrefix(baseURL, schemeHTTP+schemeSeparator) &&
		!strings.HasPrefix(baseURL, schemeHTTPS+schemeSeparator) {
		protocol := endpoint.Protocol
		if protocol == "" {
			protocol = defaultEndpointProtocol
		}
		baseURL = protocol + schemeSeparator + baseURL
	}

	parsed, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}
	if parsed.Host == "" {
		return nil, fmt.Errorf("endpoint %q has no host", endpoint.BaseURL)
	}
	return parsed, nil
}

func shortNodeID(nodeID string) string {
	id := strings.ToLower(nodeID)
	if len(id) > nodeShortIDLength {
		id = id[:nodeShortIDLength]
	}
	return id
}

func nodeRouteKey(shortID, routeKey string) string {
	return fmt.Sprintf(nodeRouteKeyFormat, shortID, routeKey)
}

func nodePortRouteKey(shortID string, port int, routeKey string) string {
	return fmt.Sprintf(nodePortRouteKeyFormat, shortID, port, routeKey)
}
