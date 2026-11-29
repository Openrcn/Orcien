package api

import (
	"encoding/json"
	"errors"
	"net/http"
)

const (
	ContentTypeJSON = "application/json"

	ErrorTypeInvalidRequest = "invalid_request_error"
	ErrorTypeServer         = "server_error"

	ErrorCodeRouteNotFound       = "route_not_found"
	ErrorCodeRouteDataStale      = "route_data_stale"
	ErrorCodeMethodNotAllowed    = "method_not_allowed"
	ErrorCodeInvalidJSON         = "invalid_json"
	ErrorCodeEmptyBody           = "empty_body"
	ErrorCodeMessagesRequired    = "messages_required"
	ErrorCodeMessagesInvalid     = "messages_invalid"
	ErrorCodeRequestTooLarge     = "request_too_large"
	ErrorCodeUnsupportedTask     = "unsupported_task"
	ErrorCodeModelNotConfigured  = "model_not_configured"
	ErrorCodeNoHealthyNodes      = "no_healthy_nodes"
	ErrorCodeTooManyRequests     = "too_many_requests"
	ErrorCodeUpstreamUnavailable = "upstream_unavailable"
	ErrorCodeInternal            = "internal_error"
)

// Error is an HTTP error that serializes to the OpenAI error envelope so every
// model-call client sees a consistent response shape.
type Error struct {
	Status  int    `json:"-"`
	Message string `json:"message"`
	Type    string `json:"type"`
	Param   any    `json:"param"`
	Code    string `json:"code,omitempty"`
}

func (e *Error) Error() string {
	return e.Message
}

func NewError(status int, errType, code, message string) *Error {
	return &Error{
		Status:  status,
		Message: message,
		Type:    errType,
		Code:    code,
	}
}

func RouteNotFound() *Error {
	return NewError(
		http.StatusNotFound,
		ErrorTypeInvalidRequest,
		ErrorCodeRouteNotFound,
		"No model route matches this host.",
	)
}

func RouteDataStale() *Error {
	return NewError(
		http.StatusServiceUnavailable,
		ErrorTypeServer,
		ErrorCodeRouteDataStale,
		"Ingress route data is stale.",
	)
}

func MethodNotAllowed() *Error {
	return NewError(
		http.StatusMethodNotAllowed,
		ErrorTypeInvalidRequest,
		ErrorCodeMethodNotAllowed,
		"This method is not allowed for the requested endpoint.",
	)
}

func InvalidJSON() *Error {
	return NewError(
		http.StatusBadRequest,
		ErrorTypeInvalidRequest,
		ErrorCodeInvalidJSON,
		"Request body must be a JSON object.",
	)
}

func EmptyBody() *Error {
	return NewError(
		http.StatusBadRequest,
		ErrorTypeInvalidRequest,
		ErrorCodeEmptyBody,
		"Request body is empty.",
	)
}

func MessagesRequired() *Error {
	return NewError(
		http.StatusBadRequest,
		ErrorTypeInvalidRequest,
		ErrorCodeMessagesRequired,
		"messages is required and must be a non-empty array.",
	)
}

func MessagesInvalid() *Error {
	return NewError(
		http.StatusBadRequest,
		ErrorTypeInvalidRequest,
		ErrorCodeMessagesInvalid,
		"messages must be an array.",
	)
}

func RequestTooLarge() *Error {
	return NewError(
		http.StatusRequestEntityTooLarge,
		ErrorTypeInvalidRequest,
		ErrorCodeRequestTooLarge,
		"Request body is too large.",
	)
}

func UnsupportedTask() *Error {
	return NewError(
		http.StatusBadRequest,
		ErrorTypeInvalidRequest,
		ErrorCodeUnsupportedTask,
		"This deployment does not serve chat completions.",
	)
}

func ModelNotConfigured() *Error {
	return NewError(
		http.StatusInternalServerError,
		ErrorTypeServer,
		ErrorCodeModelNotConfigured,
		"This deployment has no model configured.",
	)
}

func NoHealthyNodes() *Error {
	return NewError(
		http.StatusServiceUnavailable,
		ErrorTypeServer,
		ErrorCodeNoHealthyNodes,
		"No healthy nodes are available for this model.",
	)
}

func TooManyRequests() *Error {
	return NewError(
		http.StatusTooManyRequests,
		ErrorTypeServer,
		ErrorCodeTooManyRequests,
		"Request rejected by ingress admission policy.",
	)
}

func UpstreamUnavailable() *Error {
	return NewError(
		http.StatusBadGateway,
		ErrorTypeServer,
		ErrorCodeUpstreamUnavailable,
		"The model runtime did not respond.",
	)
}

func Internal() *Error {
	return NewError(
		http.StatusInternalServerError,
		ErrorTypeServer,
		ErrorCodeInternal,
		"Internal server error.",
	)
}

// WriteError writes err using the OpenAI error envelope. Unknown errors are
// deliberately reduced to a generic 500 so internal details never leak.
func WriteError(w http.ResponseWriter, err error) {
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		apiErr = Internal()
	}

	w.Header().Set(HeaderContentType, ContentTypeJSON)
	w.WriteHeader(apiErr.Status)
	_ = json.NewEncoder(w).Encode(struct {
		Error *Error `json:"error"`
	}{Error: apiErr})
}
