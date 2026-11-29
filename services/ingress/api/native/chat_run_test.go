package native

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"orcn/services/ingress/api"
	"orcn/services/ingress/api/openai"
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

func TestChatRunUsesOpenAIUpstreamAndPinsModel(t *testing.T) {
	forwarder := &recordingForwarder{}
	router := api.NewRouter(New(forwarder, 1<<20))

	body := `{"model":"ignored","messages":[{"role":"user","content":"hi"}],"stream":true}`
	req := httptest.NewRequest(http.MethodPost, PathChatRun, strings.NewReader(body))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req, &api.RequestContext{
		RouteKey: "llama.default",
		ModelID:  "org/model",
		Task:     "text-generation",
	})

	if !forwarder.called {
		t.Fatal("forwarder was not called")
	}
	if forwarder.request.UpstreamPath != openai.PathChatCompletions {
		t.Fatalf("upstream path = %q, want %q", forwarder.request.UpstreamPath, openai.PathChatCompletions)
	}

	var object map[string]json.RawMessage
	if err := json.Unmarshal(forwarder.request.Body, &object); err != nil {
		t.Fatal(err)
	}
	if string(object[api.FieldModel]) != `"org/model"` {
		t.Fatalf("model = %s", object[api.FieldModel])
	}
	if string(object["stream"]) != "true" {
		t.Fatalf("stream was not preserved: %s", object["stream"])
	}
}

func TestChatRunRequiresMessages(t *testing.T) {
	forwarder := &recordingForwarder{}
	router := api.NewRouter(New(forwarder, 1<<20))

	rec := httptest.NewRecorder()
	router.ServeHTTP(
		rec,
		httptest.NewRequest(http.MethodPost, PathChatRun, strings.NewReader(`{"model":"x"}`)),
		&api.RequestContext{ModelID: "org/model", Task: "text-generation"},
	)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if forwarder.called {
		t.Fatal("invalid body must not reach the runtime")
	}
}
