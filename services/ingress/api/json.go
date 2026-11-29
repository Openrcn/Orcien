package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

const (
	FieldModel    = "model"
	FieldMessages = "messages"
)

var (
	ErrEmptyBody       = errors.New("request body is empty")
	ErrBodyTooLarge    = errors.New("request body is too large")
	ErrInvalidJSON     = errors.New("request body is not valid JSON")
	ErrMessagesMissing = errors.New("messages is required")
	ErrMessagesInvalid = errors.New("messages must be an array")
)

// ReadJSONBody reads a bounded request body. A non-positive limit disables the
// bound, which is useful in tests and for callers that already enforce one.
func ReadJSONBody(w http.ResponseWriter, r *http.Request, limit int64) ([]byte, error) {
	if r.Body == nil {
		return nil, ErrEmptyBody
	}

	var reader io.Reader = r.Body
	if limit > 0 {
		reader = http.MaxBytesReader(w, r.Body, limit)
	}

	body, err := io.ReadAll(reader)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, ErrBodyTooLarge
		}
		return nil, fmt.Errorf("read request body: %w", err)
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, ErrEmptyBody
	}
	return body, nil
}

// NormalizeChatBody validates the shared chat request shape and pins the model
// to the deployment selected by the host. Unknown fields are preserved so
// runtime extensions (tools, guided decoding, reasoning options, ...) survive.
func NormalizeChatBody(body []byte, model string) ([]byte, error) {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(body, &object); err != nil {
		return nil, ErrInvalidJSON
	}
	if object == nil {
		return nil, ErrInvalidJSON
	}
	if err := requireMessages(object); err != nil {
		return nil, err
	}
	if current, ok := object[FieldModel]; ok {
		var value string
		if json.Unmarshal(current, &value) == nil && value == model {
			return body, nil
		}
	}

	encoded, err := json.Marshal(model)
	if err != nil {
		return nil, fmt.Errorf("encode model: %w", err)
	}
	object[FieldModel] = encoded
	normalized, err := json.Marshal(object)
	if err != nil {
		return nil, fmt.Errorf("encode chat body: %w", err)
	}
	return normalized, nil
}

func requireMessages(object map[string]json.RawMessage) error {
	raw, ok := object[FieldMessages]
	if !ok {
		return ErrMessagesMissing
	}
	var messages []json.RawMessage
	if err := json.Unmarshal(raw, &messages); err != nil {
		return ErrMessagesInvalid
	}
	if len(messages) == 0 {
		return ErrMessagesMissing
	}
	return nil
}

// WriteBodyError maps body-decoding errors to the public error envelope.
func WriteBodyError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrBodyTooLarge):
		WriteError(w, RequestTooLarge())
	case errors.Is(err, ErrEmptyBody):
		WriteError(w, EmptyBody())
	case errors.Is(err, ErrMessagesMissing):
		WriteError(w, MessagesRequired())
	case errors.Is(err, ErrMessagesInvalid):
		WriteError(w, MessagesInvalid())
	default:
		WriteError(w, InvalidJSON())
	}
}
