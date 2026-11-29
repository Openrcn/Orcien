package api

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestNormalizeChatBodyPinsModelAndPreservesExtensions(t *testing.T) {
	body := []byte(`{
		"model": "client-model",
		"messages": [{"role": "user", "content": "hi"}],
		"top_k": 7,
		"custom": {"a": 1}
	}`)

	got, err := NormalizeChatBody(body, "org/model")
	if err != nil {
		t.Fatal(err)
	}

	var object map[string]json.RawMessage
	if err := json.Unmarshal(got, &object); err != nil {
		t.Fatal(err)
	}
	if string(object[FieldModel]) != `"org/model"` {
		t.Fatalf("model = %s, want %q", object[FieldModel], "org/model")
	}
	if string(object["top_k"]) != "7" {
		t.Fatalf("top_k = %s, want 7", object["top_k"])
	}
	if string(object["custom"]) != `{"a":1}` {
		t.Fatalf("custom = %s, want {\"a\":1}", object["custom"])
	}
	if string(object[FieldMessages]) != `[{"role":"user","content":"hi"}]` {
		t.Fatalf("messages were not preserved: %s", object[FieldMessages])
	}
}

func TestNormalizeChatBodyKeepsMatchingBody(t *testing.T) {
	body := []byte(`{"model":"m","messages":[{"role":"user","content":"hi"}]}`)

	got, err := NormalizeChatBody(body, "m")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(body) {
		t.Fatalf("body changed: %s", got)
	}
}

func TestNormalizeChatBodyRequiresMessages(t *testing.T) {
	_, err := NormalizeChatBody([]byte(`{"model":"m"}`), "m")
	if !errors.Is(err, ErrMessagesMissing) {
		t.Fatalf("got %v, want ErrMessagesMissing", err)
	}
}

func TestNormalizeChatBodyRejectsEmptyMessages(t *testing.T) {
	_, err := NormalizeChatBody([]byte(`{"messages":[]}`), "m")
	if !errors.Is(err, ErrMessagesMissing) {
		t.Fatalf("got %v, want ErrMessagesMissing", err)
	}
}

func TestNormalizeChatBodyRejectsNonArrayMessages(t *testing.T) {
	_, err := NormalizeChatBody([]byte(`{"messages":"hi"}`), "m")
	if !errors.Is(err, ErrMessagesInvalid) {
		t.Fatalf("got %v, want ErrMessagesInvalid", err)
	}
}

func TestNormalizeChatBodyRejectsInvalidJSON(t *testing.T) {
	_, err := NormalizeChatBody([]byte(`not json`), "m")
	if !errors.Is(err, ErrInvalidJSON) {
		t.Fatalf("got %v, want ErrInvalidJSON", err)
	}
}
