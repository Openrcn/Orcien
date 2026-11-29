package dev

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"orcn/services/ingress/api"
)

type recordingForwarder struct {
	request api.ForwardRequest
	called  bool
}

func (f *recordingForwarder) Forward(
	_ http.ResponseWriter,
	_ *http.Request,
	req api.ForwardRequest,
) error {
	f.request = req
	f.called = true
	return nil
}

func TestWildcardStripsDevPrefix(t *testing.T) {
	forwarder := &recordingForwarder{}
	router := api.NewRouter(New(forwarder))

	rec := httptest.NewRecorder()
	router.ServeHTTP(
		rec,
		httptest.NewRequest(http.MethodGet, PathPrefix+"v1/models", nil),
		&api.RequestContext{RouteKey: "llama.default"},
	)

	if !forwarder.called {
		t.Fatal("forwarder was not called")
	}
	if forwarder.request.UpstreamPath != "/v1/models" {
		t.Fatalf("upstream path = %q", forwarder.request.UpstreamPath)
	}
}

func TestWildcardRoot(t *testing.T) {
	forwarder := &recordingForwarder{}
	router := api.NewRouter(New(forwarder))

	rec := httptest.NewRecorder()
	router.ServeHTTP(
		rec,
		httptest.NewRequest(http.MethodPost, PathPrefix, nil),
		&api.RequestContext{RouteKey: "llama.default"},
	)

	if !forwarder.called {
		t.Fatal("forwarder was not called")
	}
	if forwarder.request.UpstreamPath != pathRoot {
		t.Fatalf("upstream path = %q", forwarder.request.UpstreamPath)
	}
}

func TestWildcardAllowsAnyMethod(t *testing.T) {
	forwarder := &recordingForwarder{}
	router := api.NewRouter(New(forwarder))

	rec := httptest.NewRecorder()
	router.ServeHTTP(
		rec,
		httptest.NewRequest(http.MethodDelete, PathPrefix+"v1/models", nil),
		&api.RequestContext{RouteKey: "llama.default"},
	)

	if !forwarder.called {
		t.Fatal("forwarder was not called")
	}
}
