package config_test

import (
	"testing"

	sharedconfig "github.com/wichat/wichat/backend/wi-shared/config"
)

func TestRequireInternalGrpcToken(t *testing.T) {
	t.Parallel()
	if err := sharedconfig.RequireInternalGrpcToken("development", ""); err == nil {
		t.Fatal("expected error when token missing in development")
	}
	if err := sharedconfig.RequireInternalGrpcToken("production", "secret"); err != nil {
		t.Fatalf("prod ok: %v", err)
	}
	if err := sharedconfig.RequireInternalGrpcToken("production", ""); err == nil {
		t.Fatal("expected error when token missing in prod")
	}
	if err := sharedconfig.RequireInternalGrpcToken("production", "dev-internal-grpc-token"); err == nil {
		t.Fatal("expected error for dev default token in prod")
	}
	if err := sharedconfig.RequireInternalGrpcToken("staging", "dev-internal-grpc-token"); err == nil {
		t.Fatal("expected error for dev default token in staging")
	}
	if err := sharedconfig.RequireInternalGrpcToken("development", "dev-internal-grpc-token"); err != nil {
		t.Fatalf("dev default token must stay allowed in development: %v", err)
	}
}
