package ingress

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"orcn/models"
	"orcn/pkg/balancer"
	"orcn/services/ingress/api"
)

func testForwardServer(t *testing.T, route *CachedRoute) *Server {
	t.Helper()
	cfg := testAdmissionConfig()
	return &Server{
		cfg:                cfg,
		routes:             map[string]*CachedRoute{route.Name: route},
		admission:          NewAdmissionController(cfg),
		workloadTransport:  newTransport(cfg),
		inferenceTransport: newTransport(cfg),
	}
}

func newTestRoute(t *testing.T, upstreamURL string) *CachedRoute {
	t.Helper()
	parsed, err := url.Parse(upstreamURL)
	if err != nil {
		t.Fatal(err)
	}
	return &CachedRoute{
		Name:     "llama.default",
		Kind:     models.WorkloadTypeModelInference,
		ModelID:  "org/model",
		Balancer: balancer.New[*CachedNode](balancer.StrategyRoundRobin),
		Nodes: []*CachedNode{{
			ID:          "node1",
			TargetURL:   parsed,
			ContainerID: "engine",
			Port:        8000,
		}},
	}
}

func closedServerURL(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	return "http://" + address
}

func TestForwardProxiesRequestToSelectedNode(t *testing.T) {
	var gotPath, gotQuery, gotContainer, gotPort, gotBody string

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		gotContainer = r.Header.Get(headerContainer)
		gotPort = r.Header.Get(headerPort)
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer upstream.Close()

	server := testForwardServer(t, newTestRoute(t, upstream.URL))
	req := httptest.NewRequest(
		http.MethodPost,
		"http://llama.default.orcn.dev/v1/chat/completions?x=1",
		strings.NewReader("original"),
	)
	rec := httptest.NewRecorder()

	err := server.Forward(rec, req, api.ForwardRequest{
		RouteKey:     "llama.default",
		UpstreamPath: "/v1/chat/completions",
		Body:         []byte(`{"messages":[]}`),
		ContentType:  api.ContentTypeJSON,
	})
	if err != nil {
		t.Fatal(err)
	}

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if gotPath != "/v1/chat/completions" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotQuery != "x=1" {
		t.Fatalf("query = %q", gotQuery)
	}
	if gotContainer != "engine" {
		t.Fatalf("container header = %q", gotContainer)
	}
	if gotPort != "8000" {
		t.Fatalf("port header = %q", gotPort)
	}
	if gotBody != `{"messages":[]}` {
		t.Fatalf("body = %q", gotBody)
	}
}

func TestForwardEmptyUpstreamPathPreservesOriginalPathAndBody(t *testing.T) {
	var gotPath, gotBody string

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	route := newTestRoute(t, upstream.URL)
	route.Kind = models.WorkloadTypeWorkload
	server := testForwardServer(t, route)
	req := httptest.NewRequest(
		http.MethodPost,
		"http://ui.default.orcn.dev/assets/app.js",
		strings.NewReader("original"),
	)
	rec := httptest.NewRecorder()

	err := server.Forward(rec, req, api.ForwardRequest{RouteKey: route.Name})
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/assets/app.js" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotBody != "original" {
		t.Fatalf("body = %q", gotBody)
	}
}

func TestForwardUnknownRouteReturnsNotFound(t *testing.T) {
	server := testForwardServer(t, newTestRoute(t, "http://127.0.0.1:1"))
	rec := httptest.NewRecorder()

	err := server.Forward(
		rec,
		httptest.NewRequest(http.MethodPost, "http://llama.default.orcn.dev/v1/chat/completions", nil),
		api.ForwardRequest{RouteKey: "missing"},
	)

	var apiErr *api.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("got %v, want api error", err)
	}
	if apiErr.Status != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", apiErr.Status, http.StatusNotFound)
	}
}

func TestForwardNoNodesReturnsServiceUnavailable(t *testing.T) {
	route := newTestRoute(t, "http://127.0.0.1:1")
	route.Nodes = nil
	server := testForwardServer(t, route)
	rec := httptest.NewRecorder()

	err := server.Forward(
		rec,
		httptest.NewRequest(http.MethodPost, "http://llama.default.orcn.dev/v1/chat/completions", nil),
		api.ForwardRequest{RouteKey: route.Name, UpstreamPath: "/v1/chat/completions"},
	)

	var apiErr *api.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("got %v, want api error", err)
	}
	if apiErr.Status != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", apiErr.Status, http.StatusServiceUnavailable)
	}
}

func TestForwardRateLimitReturns429AndRetryAfter(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()

	route := newTestRoute(t, upstream.URL)
	route.Policy = AdmissionPolicy{RequestsPerMinute: 1, BurstRequests: 1}
	server := testForwardServer(t, route)

	forward := func() (*httptest.ResponseRecorder, error) {
		rec := httptest.NewRecorder()
		err := server.Forward(
			rec,
			httptest.NewRequest(http.MethodPost, "http://llama.default.orcn.dev/v1/chat/completions", nil),
			api.ForwardRequest{RouteKey: route.Name, UpstreamPath: "/v1/chat/completions"},
		)
		return rec, err
	}

	if _, err := forward(); err != nil {
		t.Fatal(err)
	}

	rec, err := forward()
	var apiErr *api.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("got %v, want api error", err)
	}
	if apiErr.Status != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want %d", apiErr.Status, http.StatusTooManyRequests)
	}
	if got := rec.Header().Get(headerRetryAfter); got != retryAfterRateLimited {
		t.Fatalf("retry-after = %q, want %q", got, retryAfterRateLimited)
	}
}

func TestForwardUpstreamFailureReturnsJSON502(t *testing.T) {
	server := testForwardServer(t, newTestRoute(t, closedServerURL(t)))
	rec := httptest.NewRecorder()

	err := server.Forward(
		rec,
		httptest.NewRequest(http.MethodPost, "http://llama.default.orcn.dev/v1/chat/completions", nil),
		api.ForwardRequest{RouteKey: "llama.default", UpstreamPath: "/v1/chat/completions"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadGateway)
	}

	var envelope struct {
		Error api.Error `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Error.Code != api.ErrorCodeUpstreamUnavailable {
		t.Fatalf("code = %q", envelope.Error.Code)
	}
}
