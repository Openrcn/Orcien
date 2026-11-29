// Package api defines the fixed public model-call surface served by ingress.
//
// The package is deliberately transport-only: providers register exact routes,
// handlers validate the request, and a Forwarder performs admission, target
// selection, and streaming. Adding a new protocol (for example Anthropic or
// embeddings) means adding a provider package and registering it in
// services/ingress; routing and proxying do not change.
package api
