package config

import (
	"fmt"
	"strings"
)

// devInternalGrpcToken is the development default shipped in service
// .env.example files. It must never authenticate production traffic.
const devInternalGrpcToken = "dev-internal-grpc-token"

// RequireInternalGrpcToken enforces a shared secret for service-to-service gRPC (all envs).
// The development default is rejected outside development, so a service that
// forgets to set INTERNAL_GRPC_TOKEN in production fails closed instead of
// silently accepting the well-known dev value.
func RequireInternalGrpcToken(env, token string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return fmt.Errorf("INTERNAL_GRPC_TOKEN is required")
	}
	if !IsDevelopmentEnv(env) && token == devInternalGrpcToken {
		return fmt.Errorf("INTERNAL_GRPC_TOKEN must not be the development default when ENV=%s", env)
	}
	return nil
}

// IsDevelopmentEnv reports whether env is local development.
func IsDevelopmentEnv(env string) bool {
	return strings.EqualFold(strings.TrimSpace(env), "development")
}
