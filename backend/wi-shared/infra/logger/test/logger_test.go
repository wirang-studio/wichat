package logger_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
)

func TestNewProductionJSON(t *testing.T) {
	l := logger.New(logger.Options{Service: "test", Env: "production", Level: "info"})
	l.Info("hello", "key", "value")
	l.Debug("debug", "k", "v")
	l.Warn("warn", "k", "v")
	child := l.With("trace", "1")
	child.Error("child", "k", "v")
}

func TestPIIRedaction(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer
	l := logger.NewWithWriter(&buf, logger.Options{Service: "test", Env: "production", Level: "info"})
	l.Info("auth attempt",
		"email", "alice@example.com",
		"ip_address", "203.0.113.42",
		"access_token", "secret-jwt",
		"safe", "ok",
	)

	out := buf.String()
	if strings.Contains(out, "alice@example.com") {
		t.Fatalf("raw email leaked in logs: %s", out)
	}
	if !strings.Contains(out, "a***@example.com") {
		t.Fatalf("expected masked email in logs: %s", out)
	}
	if strings.Contains(out, "203.0.113.42") || strings.Contains(out, "secret-jwt") {
		t.Fatalf("PII/token leaked in logs: %s", out)
	}
	if !strings.Contains(out, `"safe":"ok"`) {
		t.Fatalf("non-PII field missing: %s", out)
	}
}

func TestHTTPWriteErrorLogger(t *testing.T) {
	l := logger.New(logger.Options{Service: "test", Env: "development", Level: "error"})
	fn := logger.HTTPWriteErrorLogger(l)
	fn(nil)
	fn(testingErr())
}

type testErr struct{}

func (testErr) Error() string { return "boom" }

func testingErr() error { return testErr{} }
