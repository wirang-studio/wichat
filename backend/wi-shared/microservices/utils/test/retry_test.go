package utils_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wichat/wichat/backend/wi-shared/microservices/utils"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestCallUnaryRetriesTransportErrorWithBackoff(t *testing.T) {
	// Regression test for the 30 Nov 2026 login 500: when ms-user was
	// mid-recreate, the gateway's 3 retries all hit the stale address
	// within milliseconds because transport errors got a 0 delay. A
	// "connection refused" must now consume the normal linear backoff
	// (20ms + 40ms = 60ms for 2 retries), giving DNS time to re-resolve.
	cfg := utils.CallConfig{
		PerAttemptTimeout: 500 * time.Millisecond,
		OverallTimeout:    2 * time.Second,
		MaxRetries:        2,
		RetryBackoff:      20 * time.Millisecond,
		RetryPolicy:       utils.RetryIdempotent,
	}
	var calls atomic.Int32
	start := time.Now()
	err := utils.CallUnary(context.Background(), cfg, nil, "test.Method", func(context.Context) error {
		calls.Add(1)
		return status.Error(codes.Unavailable, "transport: Error while dialing: dial tcp 172.18.0.137:3001: connect: connection refused")
	})
	elapsed := time.Since(start)
	st, ok := status.FromError(err)
	if !ok || st.Code() != codes.Unavailable {
		t.Fatalf("unexpected err %v", err)
	}
	if calls.Load() != 3 {
		t.Fatalf("expected 3 calls (1 + 2 retries), got %d", calls.Load())
	}
	if elapsed < 40*time.Millisecond {
		t.Fatalf("expected >= 40ms of backoff for transport errors, took %v", elapsed)
	}
}

func TestCallUnaryRetriesUnavailable(t *testing.T) {
	cfg := utils.CallConfig{
		PerAttemptTimeout: 50 * time.Millisecond,
		OverallTimeout:    500 * time.Millisecond,
		MaxRetries:        2,
		RetryBackoff:      1 * time.Millisecond,
		RetryPolicy:       utils.RetryIdempotent,
	}
	var calls atomic.Int32
	err := utils.CallUnary(context.Background(), cfg, nil, "test.Method", func(context.Context) error {
		calls.Add(1)
		return status.Error(codes.Unavailable, "down")
	})
	st, ok := status.FromError(err)
	if !ok || st.Code() != codes.Unavailable {
		t.Fatalf("unexpected err %v", err)
	}
	if calls.Load() != 3 {
		t.Fatalf("expected 3 calls (1 + 2 retries), got %d", calls.Load())
	}
}
