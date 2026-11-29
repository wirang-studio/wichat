package grpc

import (
	"fmt"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
)

// DialOptions configures a shared outbound gRPC connection.
type DialOptions struct {
	// Insecure uses plaintext gRPC (default for local dev).
	Insecure bool
	// InternalToken is sent as x-wichat-internal-token metadata when non-empty.
	InternalToken string
}

// DefaultDialOptions enables insecure transport for development compose setups.
// Development only: do not use in staging/production. DialOptions.Validate
// rejects Insecure outside development, and Dial itself is unchanged.
var DefaultDialOptions = DialOptions{Insecure: true}

// Validate rejects an insecure (plaintext) dial outside development.
// It is a helper for service startup checks only: Dial and
// DefaultDialOptions are unchanged, and no caller is forced to use it.
// Plaintext gRPC in production is a known P2 (TLS for service-to-service
// gRPC is not wired yet); services should call Validate at startup so the
// gap is explicit instead of silent.
func (o DialOptions) Validate(env string) error {
	if o.Insecure && !isDevelopmentEnv(env) {
		return fmt.Errorf("microservices/utils/grpc: insecure gRPC dial must not be used when ENV=%s", strings.TrimSpace(env))
	}
	return nil
}

// isDevelopmentEnv mirrors config.IsDevelopmentEnv without pulling the
// viper-based config package into microservices/utils.
func isDevelopmentEnv(env string) bool {
	return strings.EqualFold(strings.TrimSpace(env), "development")
}

// Dial opens a client connection with request ID propagation. Optional extra grpc.DialOption values append after defaults.
func Dial(target string, opts DialOptions, extra ...grpc.DialOption) (*grpc.ClientConn, error) {
	if target == "" {
		return nil, fmt.Errorf("microservices/utils/grpc: dial target is empty")
	}

	dialOpts := make([]grpc.DialOption, 0, len(extra)+5)
	dialOpts = append(dialOpts, extra...)
	dialOpts = append(dialOpts, grpc.WithConnectParams(grpc.ConnectParams{
		Backoff: backoff.Config{
			BaseDelay:  200 * time.Millisecond,
			Multiplier: 1.6,
			Jitter:     0.2,
			MaxDelay:   3 * time.Second,
		},
		MinConnectTimeout: 3 * time.Second,
	}))
	dialOpts = append(dialOpts, grpc.WithKeepaliveParams(keepalive.ClientParameters{
		Time:                30 * time.Second,
		Timeout:             5 * time.Second,
		PermitWithoutStream: true,
	}))
	dialOpts = append(dialOpts, grpc.WithChainUnaryInterceptor(
		UnaryClientRequestID(),
		UnaryClientInternalToken(opts.InternalToken),
	))
	if opts.Insecure {
		dialOpts = append(dialOpts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}

	conn, err := grpc.NewClient(target, dialOpts...)
	if err != nil {
		return nil, fmt.Errorf("microservices/utils/grpc: dial %s: %w", target, err)
	}

	return conn, nil
}
