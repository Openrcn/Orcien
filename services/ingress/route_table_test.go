package ingress

import (
	"testing"

	"orcn/core"
	"orcn/models"
)

func TestBuildRouteTablePublishesPrimaryNodeAndPortRoutes(t *testing.T) {
	deployment := models.Deployment{
		RouteKey:              "llama.default",
		ModelID:               "org/model",
		WorkloadType:          models.WorkloadTypeModelInference,
		Task:                  string(core.TaskTextGeneration),
		RuntimeID:             "vllm",
		RequestsPerMinute:     10,
		BurstRequests:         5,
		MaxConcurrentRequests: 2,
		Nodes: []models.Node{{
			ID:        "abcdef123456",
			AppStatus: models.AppReady,
			EndpointsJSON: `[
				{"port": 8000, "base_url": "127.0.0.1:8080", "protocol": "http", "container_id": "engine", "primary": true}
			]`,
		}},
	}

	table := buildRouteTable([]models.Deployment{deployment})

	wantKeys := []string{
		"llama.default",
		"abcdef12.llama.default",
		"abcdef12-8000.llama.default",
	}
	if len(table) != len(wantKeys) {
		t.Fatalf("route count = %d, want %d: %#v", len(table), len(wantKeys), table)
	}
	for _, key := range wantKeys {
		if _, ok := table[key]; !ok {
			t.Fatalf("missing route %q", key)
		}
	}

	route := table["llama.default"]
	if route.ModelID != "org/model" {
		t.Fatalf("model = %q", route.ModelID)
	}
	if route.DeploymentName != deployment.Name {
		t.Fatalf("deployment name = %q", route.DeploymentName)
	}
	if route.OrganizationID != deployment.OrganizationID {
		t.Fatalf("organization = %q", route.OrganizationID)
	}
	if route.Task != string(core.TaskTextGeneration) {
		t.Fatalf("task = %q", route.Task)
	}
	if route.RuntimeID != "vllm" {
		t.Fatalf("runtime = %q", route.RuntimeID)
	}
	if route.Policy.RequestsPerMinute != 10 ||
		route.Policy.BurstRequests != 5 ||
		route.Policy.MaxConcurrentRequests != 2 {
		t.Fatalf("policy = %+v", route.Policy)
	}
	if len(route.Nodes) != 1 {
		t.Fatalf("nodes = %d", len(route.Nodes))
	}
	if got := route.Nodes[0].TargetURL.String(); got != "http://127.0.0.1:8080" {
		t.Fatalf("target = %q", got)
	}
	if route.Nodes[0].ContainerID != "engine" {
		t.Fatalf("container = %q", route.Nodes[0].ContainerID)
	}
}

func TestBuildRouteTableSkipsDeploymentWithoutRouteKey(t *testing.T) {
	deployment := models.Deployment{
		RouteKey: "",
		Nodes: []models.Node{{
			ID:            "node1",
			AppStatus:     models.AppReady,
			EndpointsJSON: `[{"port": 8000, "base_url": "127.0.0.1:8080"}]`,
		}},
	}

	table := buildRouteTable([]models.Deployment{deployment})
	if len(table) != 0 {
		t.Fatalf("expected no routes, got %#v", table)
	}
}

func TestBuildRouteTableSkipsNonReadyNodes(t *testing.T) {
	deployment := models.Deployment{
		RouteKey: "llama.default",
		Nodes: []models.Node{{
			ID:            "node1",
			AppStatus:     models.AppStarting,
			EndpointsJSON: `[{"port": 8000, "base_url": "127.0.0.1:8080"}]`,
		}},
	}

	table := buildRouteTable([]models.Deployment{deployment})
	if len(table) != 0 {
		t.Fatalf("expected no routes, got %#v", table)
	}
}

func TestBuildRouteTablePrefersPrimaryEndpoint(t *testing.T) {
	deployment := models.Deployment{
		RouteKey: "llama.default",
		Nodes: []models.Node{{
			ID:        "node1",
			AppStatus: models.AppReady,
			EndpointsJSON: `[
				{"port": 8000, "base_url": "127.0.0.1:8000"},
				{"port": 9000, "base_url": "127.0.0.1:9000", "primary": true}
			]`,
		}},
	}

	table := buildRouteTable([]models.Deployment{deployment})
	route := table["llama.default"]
	if len(route.Nodes) != 1 {
		t.Fatalf("nodes = %d", len(route.Nodes))
	}
	if got := route.Nodes[0].TargetURL.String(); got != "http://127.0.0.1:9000" {
		t.Fatalf("primary target = %q", got)
	}
}

func TestBuildRouteTableSkipsInvalidEndpointsJSON(t *testing.T) {
	deployment := models.Deployment{
		RouteKey: "llama.default",
		Nodes: []models.Node{{
			ID:            "node1",
			AppStatus:     models.AppReady,
			EndpointsJSON: `not json`,
		}},
	}

	table := buildRouteTable([]models.Deployment{deployment})
	if len(table) != 0 {
		t.Fatalf("expected no routes, got %#v", table)
	}
}
