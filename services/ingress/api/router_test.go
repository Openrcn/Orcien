package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type staticProvider []Route

func (p staticProvider) Routes() []Route { return p }

func TestRouterDispatchesExactRoute(t *testing.T) {
	called := false
	router := NewRouter(staticProvider{{
		Method: http.MethodPost,
		Path:   "/v1/test",
		Handler: func(ctx *RequestContext, w http.ResponseWriter, r *http.Request) {
			called = true
			if ctx.RouteKey != "llama.default" {
				t.Fatalf("route key = %q", ctx.RouteKey)
			}
			w.WriteHeader(http.StatusNoContent)
		},
	}})

	rec := httptest.NewRecorder()
	router.ServeHTTP(
		rec,
		httptest.NewRequest(http.MethodPost, "/v1/test?x=1", nil),
		&RequestContext{RouteKey: "llama.default"},
	)

	if !called {
		t.Fatal("handler was not called")
	}
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
}

func TestRouterUnknownPathReturnsJSON404(t *testing.T) {
	router := NewRouter(staticProvider{{
		Method:  http.MethodPost,
		Path:    "/v1/test",
		Handler: func(*RequestContext, http.ResponseWriter, *http.Request) {},
	}})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/secrets", nil), &RequestContext{})

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	if got := rec.Header().Get(HeaderContentType); got != ContentTypeJSON {
		t.Fatalf("content type = %q", got)
	}

	var envelope struct {
		Error Error `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Error.Code != ErrorCodeRouteNotFound {
		t.Fatalf("code = %q, want %q", envelope.Error.Code, ErrorCodeRouteNotFound)
	}
}

func TestRouterWrongMethodReturns405WithAllow(t *testing.T) {
	router := NewRouter(staticProvider{{
		Method:  http.MethodGet,
		Path:    "/v1/test",
		Handler: func(*RequestContext, http.ResponseWriter, *http.Request) {},
	}})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/test", nil), &RequestContext{})

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
	if got := rec.Header().Get(HeaderAllow); got != http.MethodGet {
		t.Fatalf("allow = %q, want %q", got, http.MethodGet)
	}
}

func TestRouterPrefixRoute(t *testing.T) {
	called := false
	router := NewRouter(staticProvider{{
		Method: MethodAny,
		Path:   "/__dev/",
		Prefix: true,
		Handler: func(*RequestContext, http.ResponseWriter, *http.Request) {
			called = true
		},
	}})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/__dev/v1/models", nil), &RequestContext{})

	if !called {
		t.Fatal("prefix handler was not called")
	}
}

func TestRouterMethodAny(t *testing.T) {
	called := false
	router := NewRouter(staticProvider{{
		Method: MethodAny,
		Path:   "/v1/test",
		Handler: func(*RequestContext, http.ResponseWriter, *http.Request) {
			called = true
		},
	}})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPatch, "/v1/test", nil), &RequestContext{})

	if !called {
		t.Fatal("handler was not called")
	}
}
