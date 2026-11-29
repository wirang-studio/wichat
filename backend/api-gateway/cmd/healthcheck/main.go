// Command healthcheck probes the api-gateway HTTP health endpoint and exits
// 0 on 200, 1 otherwise. It is the container HEALTHCHECK (and the CD smoke
// test's local equivalent): the gateway is plain HTTP, so the gRPC probe
// ms-user uses does not apply here. Built static (CGO_ENABLED=0) into the
// distroless image alongside the service binary.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	addr := strings.TrimSpace(os.Getenv("HEALTHCHECK_ADDR"))
	if addr == "" {
		addr = "http://127.0.0.1:3000/api/v1/healthz"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "healthcheck: %v\n", err)
		os.Exit(1)
	}
	//nolint:gosec // G107: addr comes from HEALTHCHECK_ADDR (operator env),
	// not from request/user input.
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "healthcheck: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "healthcheck: status %d\n", resp.StatusCode)
		os.Exit(1)
	}
}
