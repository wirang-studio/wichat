package utils

import (
	"context"
	"errors"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func shouldRetry(policy RetryPolicy, err error, attempt, maxRetries int) bool {
	if policy == RetryNone || err == nil {
		return false
	}
	if attempt >= maxRetries {
		return false
	}
	if isClientGRPCCode(err) {
		return false
	}
	if isRetriableGRPCCode(err) || isTransportError(err) {
		return true
	}

	return false
}

func retryDelay(attempt int, backoff time.Duration) time.Duration {
	// Every retriable error gets the same linear backoff, transport errors
	// included: a 0 delay used to fire all retries back-to-back in
	// milliseconds against the same stale address (e.g. a backend container
	// mid-recreate), before DNS had a chance to re-resolve. With backoff,
	// a later retry can land on the re-resolved address and succeed.
	return time.Duration(attempt+1) * backoff
}

func isClientGRPCCode(err error) bool {
	st, ok := status.FromError(err)
	if !ok {
		return false
	}
	switch st.Code() {
	case codes.InvalidArgument,
		codes.NotFound,
		codes.AlreadyExists,
		codes.PermissionDenied,
		codes.Unauthenticated,
		codes.FailedPrecondition,
		codes.OutOfRange,
		codes.Unimplemented:
		return true
	default:
		return false
	}
}

func isRetriableGRPCCode(err error) bool {
	st, ok := status.FromError(err)
	if !ok {
		return false
	}
	switch st.Code() {
	case codes.Unavailable, codes.ResourceExhausted, codes.Aborted, codes.DeadlineExceeded:
		if errors.Is(err, context.Canceled) {
			return false
		}

		return true
	default:
		return false
	}
}

func isTransportError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	st, ok := status.FromError(err)
	if ok && st.Code() == codes.Unavailable {
		return true
	}
	msg := strings.ToLower(err.Error())
	transportHints := []string{
		"connection refused",
		"connection reset",
		"connection closed",
		"eof",
		"broken pipe",
		"transport is closing",
	}
	for _, hint := range transportHints {
		if strings.Contains(msg, hint) {
			return true
		}
	}

	return false
}
