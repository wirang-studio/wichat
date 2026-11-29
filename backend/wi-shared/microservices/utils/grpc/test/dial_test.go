package grpc_test

import (
	"context"
	"net"
	"testing"

	grpcutil "github.com/wichat/wichat/backend/wi-shared/microservices/utils/grpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

func TestDialRejectsEmptyTarget(t *testing.T) {
	t.Parallel()

	if _, err := grpcutil.Dial("", grpcutil.DefaultDialOptions); err == nil {
		t.Fatal("expected error")
	}
}

func TestDialOptionsValidate(t *testing.T) {
	t.Parallel()

	// Validate is a startup helper only: it does not change Dial or
	// DefaultDialOptions, so insecure dev dials keep working.
	if err := grpcutil.DefaultDialOptions.Validate("development"); err != nil {
		t.Fatalf("DefaultDialOptions.Validate(development) = %v, want nil", err)
	}
	if err := grpcutil.DefaultDialOptions.Validate("production"); err == nil {
		t.Fatal("DefaultDialOptions.Validate(production) = nil, want error")
	}
	if err := grpcutil.DefaultDialOptions.Validate(""); err == nil {
		t.Fatal("DefaultDialOptions.Validate(\"\") = nil, want error (empty env is not development)")
	}
	if err := (grpcutil.DialOptions{Insecure: false}).Validate("production"); err != nil {
		t.Fatalf("secure DialOptions.Validate(production) = %v, want nil", err)
	}
}

func TestDialBufconn(t *testing.T) {
	t.Parallel()

	lis := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(func() { srv.Stop() })

	dialer := func(context.Context, string) (net.Conn, error) { return lis.Dial() }
	conn, err := grpcutil.Dial(
		"passthrough:///bufnet",
		grpcutil.DefaultDialOptions,
		grpc.WithContextDialer(dialer),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
}
