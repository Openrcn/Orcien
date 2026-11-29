package openai

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestChatCompletionsPinsModel(t *testing.T) {
	forwarder := &recordingForwarder{}
	router := api.NewRouter(New(forwarder, 1<<20))

	body := `{"model":"client-model","messages":[{"role":"user","content":"hi"}],"top_k":7}`
	req := httptest.NewRequest(http.MethodPost, PathChatCompletions, strings.NewReader(body))
	req.Header.Set(api.HeaderContentType, api.ContentTypeJSON)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req, &api.RequestContext{
		RouteKey: "llama.default",
		ModelID:  "org/model",
		Task:     "text-generation",
	})

	if !forwarder.called {
		t.Fatal("forwarder was not called")
	}
	if forwarder.request.UpstreamPath != PathChatCompletions {
		t.Fatalf("upstream path = %q", forwarder.request.UpstreamPath)
	}
	if forwarder.request.ContentType != api.ContentTypeJSON {
		t.Fatalf("content type = %q", forwarder.request.ContentType)
	}

	var object map[string]json.RawMessage
	if err := json.Unmarshal(forwarder.request.Body, &object); err != nil {
		t.Fatal(err)
	}
	if string(object[api.FieldModel]) != `"org/model"` {
		t.Fatalf("model = %s", object[api.FieldModel])
	}
	if string(object["top_k"]) != "7" {
		t.Fatalf("top_k was not preserved: %s", object["top_k"])
	}
}

func TestChatCompletionsRejectsInvalidBody(t *testing.T) {
	forwarder := &recordingForwarder{}
	router := api.NewRouter(New(forwarder, 1<<20))

	rec := httptest.NewRecorder()
	router.ServeHTTP(
		rec,
		httptest.NewRequest(http.MethodPost, PathChatCompletions, strings.NewReader(`not json`)),
		&api.RequestContext{ModelID: "org/model", Task: "text-generation"},
	)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if forwarder.called {
		t.Fatal("invalid body must not reach the runtime")
	}
}

func TestChatCompletionsRejectsMissingModel(t *testing.T) {
	forwarder := &recordingForwarder{}
	router := api.NewRouter(New(forwarder, 1<<20))

	rec := httptest.NewRecorder()
	router.ServeHTTP(
		rec,
		httptest.NewRequest(
			http.MethodPost,
			PathChatCompletions,
			strings.NewReader(`{"messages":[{"role":"user","content":"hi"}]}`),
		),
		&api.RequestContext{Task: "text-generation"},
	)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if forwarder.called {
		t.Fatal("missing model must not reach the runtime")
	}
}

func TestChatCompletionsRejectsNonChatTask(t *testing.T) {
	forwarder := &recordingForwarder{}
	router := api.NewRouter(New(forwarder, 1<<20))

	rec := httptest.NewRecorder()
	router.ServeHTTP(
		rec,
		httptest.NewRequest(
			http.MethodPost,
			PathChatCompletions,
			strings.NewReader(`{"messages":[{"role":"user","content":"hi"}]}`),
		),
		&api.RequestContext{ModelID: "org/model", Task: "embedding"},
	)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if forwarder.called {
		t.Fatal("non-chat task must not reach the runtime")
	}
}

func TestModelsProxiesToRuntime(t *testing.T) {
	forwarder := &recordingForwarder{}
	router := api.NewRouter(New(forwarder, 1<<20))

	rec := httptest.NewRecorder()
	router.ServeHTTP(
		rec,
		httptest.NewRequest(http.MethodGet, PathModels, nil),
		&api.RequestContext{RouteKey: "llama.default", Task: "text-generation"},
	)

	if !forwarder.called {
		t.Fatal("forwarder was not called")
	}
	if forwarder.request.UpstreamPath != PathModels {
		t.Fatalf("upstream path = %q", forwarder.request.UpstreamPath)
	}
	if forwarder.request.Body != nil {
		t.Fatal("models request must stream without a replaced body")
	}
}

func TestModelsRejectsWrongMethod(t *testing.T) {
	forwarder := &recordingForwarder{}
	router := api.NewRouter(New(forwarder, 1<<20))

	rec := httptest.NewRecorder()
	router.ServeHTTP(
		rec,
		httptest.NewRequest(http.MethodPost, PathModels, nil),
		&api.RequestContext{},
	)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
