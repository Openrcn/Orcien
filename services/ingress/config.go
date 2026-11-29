package ingress

import (
	"strings"
	"time"

	appconfig "orcn/core/config"
)

const (
	defaultRouteStaleAfter = 300 * time.Second
	environmentDevelopment = "development"
	environmentDev         = "dev"
)

type Config struct {
	AppDomain string
	AppEnv    string

	SyncInterval     time.Duration
	RouteStaleAfter  time.Duration
	InternalAPIToken string
	MaxConnsPerHost  int

	// DevWildcard enables the /__dev raw passthrough. It is additionally
	// blocked unless IsDevelopment reports true.
	DevWildcard         bool
	MaxRequestBodyBytes int64

	// Ingress policy defaults and ceilings, sourced from .env via app config.
	// Kind is either "model_inference" or "workload".
	InferenceDefaultRPM        int
	InferenceDefaultBurst      int
	InferenceDefaultConcurrent int
	InferenceMaxRPM            int
	InferenceGlobalRPM         int
	InferenceGlobalConcurrent  int

	WorkloadDefaultRPM        int
	WorkloadDefaultBurst      int
	WorkloadDefaultConcurrent int
	WorkloadMaxRPM            int
	WorkloadGlobalRPM         int
	WorkloadGlobalConcurrent  int
}

func ConfigFromAppConfig(cfg *appconfig.Config) Config {
	return Config{
		AppDomain:        cfg.AppDomain,
		AppEnv:           cfg.AppEnv,
		SyncInterval:     time.Duration(cfg.GatewaySyncIntervalSec) * time.Second,
		RouteStaleAfter:  defaultRouteStaleAfter,
		InternalAPIToken: cfg.InternalAPIToken,
		MaxConnsPerHost:  cfg.MaxConnsPerHost,

		DevWildcard:         cfg.IngressDevWildcard,
		MaxRequestBodyBytes: cfg.IngressMaxRequestBodyBytes,

		InferenceDefaultRPM:        cfg.IngressInferenceDefaultRPM,
		InferenceDefaultBurst:      cfg.IngressInferenceDefaultBurst,
		InferenceDefaultConcurrent: cfg.IngressInferenceDefaultConcurrent,
		InferenceMaxRPM:            cfg.IngressInferenceMaxRPM,
		InferenceGlobalRPM:         cfg.IngressInferenceGlobalRPM,
		InferenceGlobalConcurrent:  cfg.IngressInferenceGlobalConcurrent,

		WorkloadDefaultRPM:        cfg.IngressWorkloadDefaultRPM,
		WorkloadDefaultBurst:      cfg.IngressWorkloadDefaultBurst,
		WorkloadDefaultConcurrent: cfg.IngressWorkloadDefaultConcurrent,
		WorkloadMaxRPM:            cfg.IngressWorkloadMaxRPM,
		WorkloadGlobalRPM:         cfg.IngressWorkloadGlobalRPM,
		WorkloadGlobalConcurrent:  cfg.IngressWorkloadGlobalConcurrent,
	}
}

// IsDevelopment reports whether the dev-only surface may be enabled. Any other
// environment (staging, production, ...) keeps it off even when an operator sets
// the opt-in flag by mistake.
func (c Config) IsDevelopment() bool {
	switch strings.ToLower(strings.TrimSpace(c.AppEnv)) {
	case "", environmentDevelopment, environmentDev:
		return true
	default:
		return false
	}
}
