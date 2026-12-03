package logger

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Logger is the application logging interface (inject into service, repository, delivery).
type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
	With(args ...any) Logger
}

type slogLogger struct {
	log *slog.Logger
}

// New builds a stdout logger with service/env labels and PII/secret redaction.
// Production uses JSON; other envs use text for local readability.
func New(opts Options) Logger {
	return NewWithWriter(os.Stdout, opts)
}

// NewWithWriter builds a logger writing to w with PII/secret redaction.
func NewWithWriter(w io.Writer, opts Options) Logger {
	if w == nil {
		w = os.Stdout
	}
	level := ParseLevel(opts.Level)
	handlerOpts := &slog.HandlerOptions{
		Level:       level,
		ReplaceAttr: redactPIIAttr,
	}

	var handler slog.Handler
	if stringsEqualFold(opts.Env, "production") {
		handler = slog.NewJSONHandler(w, handlerOpts)
	} else {
		handler = slog.NewTextHandler(w, handlerOpts)
	}

	base := slog.New(handler).With(
		slog.String("service", opts.Service),
		slog.String("env", opts.Env),
	)

	return &slogLogger{log: base}
}

const redactedValue = "[REDACTED]"

func redactPIIAttr(_ []string, a slog.Attr) slog.Attr {
	key := strings.ToLower(strings.TrimSpace(a.Key))
	switch key {
	case "email", "user_email", "to_email", "email_address":
		if a.Value.Kind() == slog.KindString {
			return slog.String(a.Key, MaskEmail(a.Value.String()))
		}
		return slog.String(a.Key, redactedValue)
	case "ip", "ip_address", "client_ip", "remote_addr", "x_forwarded_for",
		"token", "access_token", "refresh_token", "id_token", "reset_token", "invite_token",
		"authorization", "cookie", "set_cookie", "password", "secret", "totp_secret", "otp", "birth_date":
		return slog.String(a.Key, redactedValue)
	default:
		return a
	}
}

// MaskEmail masks an email address for safe logging (e.g. "alice@example.com" -> "a***@example.com").
func MaskEmail(email string) string {
	email = strings.TrimSpace(email)
	if email == "" {
		return ""
	}
	at := strings.IndexByte(email, '@')
	if at <= 0 || at >= len(email)-1 {
		return redactedValue
	}
	local := email[:at]
	domain := email[at+1:]
	return local[:1] + "***@" + domain
}

func (l *slogLogger) Debug(msg string, args ...any) { l.log.Debug(msg, args...) }
func (l *slogLogger) Info(msg string, args ...any)  { l.log.Info(msg, args...) }
func (l *slogLogger) Warn(msg string, args ...any)  { l.log.Warn(msg, args...) }
func (l *slogLogger) Error(msg string, args ...any) { l.log.Error(msg, args...) }

func (l *slogLogger) With(args ...any) Logger {
	return &slogLogger{log: l.log.With(args...)}
}

func stringsEqualFold(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// HTTPWriteErrorLogger adapts Logger for response/http.WithLogger.
func HTTPWriteErrorLogger(l Logger) func(error) {
	return func(err error) {
		if err == nil || errors.Is(err, context.Canceled) {
			return
		}
		if st, ok := status.FromError(err); ok && st.Code() == codes.Canceled {
			return
		}
		l.Error("http error response", "err", err)
	}
}
