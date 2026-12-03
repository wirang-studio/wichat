package kafka

import (
	"crypto/tls"
	"fmt"
	"strings"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl/plain"
)

// Config wires Kafka producers and consumers.
//
// SASL/TLS fields are opt-in: leave Username/Password empty and TLSEnabled
// false for the plain-TCP behavior local development clusters use today.
// Services wire the new fields from the environment in their own
// prod-ready PRs; the names they will use are:
// KAFKA_USERNAME, KAFKA_PASSWORD, KAFKA_SASL_MECHANISM,
// KAFKA_TLS_ENABLED, KAFKA_TLS_SKIP_VERIFY.
const (
	FirstOffset = kafka.FirstOffset
	LastOffset  = kafka.LastOffset
)

type Config struct {
	Brokers     []string
	Topic       string
	GroupID     string
	StartOffset int64

	// Username and Password enable SASL authentication. They must be set
	// together; see Validate.
	Username string
	Password string
	// SASLMechanism selects the SASL mechanism. "" means "plain" when a
	// username is set; "plain" is the only mechanism supported today.
	SASLMechanism string
	// TLSEnabled wraps broker connections in TLS (SASL_SSL). Brokers on a
	// TLS port require this.
	TLSEnabled bool
	// TLSSkipVerify skips broker certificate verification. Development
	// only: Validate rejects it outside development.
	TLSSkipVerify bool
}

// ParseBrokers splits a comma-separated broker list.
func ParseBrokers(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// AuthEnabled reports whether SASL credentials are configured. Validate
// must pass first: a username without a password (or vice versa) is a
// configuration error, not half-enabled auth.
func (c Config) AuthEnabled() bool {
	return strings.TrimSpace(c.Username) != "" && strings.TrimSpace(c.Password) != ""
}

// Validate checks the auth/TLS fields fail-closed for the given env.
// env is the service environment ("development", "staging", "production");
// anything other than "development" is treated as non-development.
func (c Config) Validate(env string) error {
	if err := c.validateBasic(); err != nil {
		return err
	}
	if c.TLSSkipVerify && !isDevelopmentEnv(env) {
		return fmt.Errorf("kafka: KAFKA_TLS_SKIP_VERIFY must not be true when ENV=%s", strings.TrimSpace(env))
	}
	return nil
}

// validateBasic checks credential pairing and mechanism without an
// environment, so NewProducer/NewConsumer can fail fast at construction
// time. It does not check TLSSkipVerify, which needs an env.
func (c Config) validateBasic() error {
	user := strings.TrimSpace(c.Username)
	pass := strings.TrimSpace(c.Password)
	if (user == "") != (pass == "") {
		return fmt.Errorf("kafka: KAFKA_USERNAME and KAFKA_PASSWORD must be set together")
	}
	switch strings.ToLower(strings.TrimSpace(c.SASLMechanism)) {
	case "", "plain":
	default:
		return fmt.Errorf("kafka: unsupported KAFKA_SASL_MECHANISM %q (only \"plain\" is supported)", c.SASLMechanism)
	}
	return nil
}

// dialer builds the kafka-go Dialer for this config, or nil when neither
// auth nor TLS is configured — in that case producers/consumers keep the
// previous plain-TCP behavior.
func (c Config) dialer() *kafka.Dialer {
	if !c.AuthEnabled() && !c.TLSEnabled {
		return nil
	}
	d := &kafka.Dialer{Timeout: 10 * time.Second}
	if c.AuthEnabled() {
		d.SASLMechanism = plain.Mechanism{
			Username: strings.TrimSpace(c.Username),
			Password: c.Password,
		}
	}
	if c.TLSEnabled {
		d.TLS = c.tlsConfig()
	}
	return d
}

// tlsConfig builds the TLS config for broker connections.
// InsecureSkipVerify is only reachable after Validate rejects it outside
// development; callers that build a dialer without Validate must check it
// themselves.
func (c Config) tlsConfig() *tls.Config {
	return &tls.Config{
		MinVersion: tls.VersionTLS12,
		//nolint:gosec // G402: InsecureSkipVerify is an explicit, development-only
		// opt-in (KAFKA_TLS_SKIP_VERIFY); Validate rejects it outside development.
		InsecureSkipVerify: c.TLSSkipVerify,
	}
}

// Dialer returns the configured Kafka dialer (or nil for plain connections).
func (c Config) Dialer() *kafka.Dialer {
	return c.dialer()
}

// isDevelopmentEnv mirrors config.IsDevelopmentEnv without pulling the
// viper-based config package into infra.
func isDevelopmentEnv(env string) bool {
	return strings.EqualFold(strings.TrimSpace(env), "development")
}
