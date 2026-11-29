package ingress

import "testing"

func TestRouteKeyForHost(t *testing.T) {
	server := &Server{cfg: Config{AppDomain: "orcn.dev"}}

	tests := []struct {
		name      string
		host      string
		wantKey   string
		wantMatch bool
	}{
		{name: "base domain", host: "orcn.dev", wantKey: "", wantMatch: true},
		{name: "deployment host", host: "llama.default.orcn.dev", wantKey: "llama.default", wantMatch: true},
		{name: "deployment host with port", host: "llama.default.orcn.dev:27101", wantKey: "llama.default", wantMatch: true},
		{name: "deployment host with trailing dot", host: "llama.default.orcn.dev.", wantKey: "llama.default", wantMatch: true},
		{name: "case normalized", host: "LLAMA.Default.orcn.dev", wantKey: "llama.default", wantMatch: true},
		{name: "localhost", host: "localhost", wantKey: "", wantMatch: true},
		{name: "localhost route", host: "llama.default.localhost", wantKey: "llama.default", wantMatch: true},
		{name: "localhost route with port", host: "llama.default.localhost:27101", wantKey: "llama.default", wantMatch: true},
		{name: "unknown host", host: "example.com", wantKey: "", wantMatch: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			key, matched := server.routeKeyForHost(test.host)
			if key != test.wantKey || matched != test.wantMatch {
				t.Fatalf("got (%q, %v), want (%q, %v)", key, matched, test.wantKey, test.wantMatch)
			}
		})
	}
}
