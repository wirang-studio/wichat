package kafka_test

import (
	"crypto/tls"
	"strings"
	"testing"

	"github.com/segmentio/kafka-go/sasl/plain"
	wikafka "github.com/wichat/wichat/backend/wi-shared/infra/kafka"
	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
)

func testLogger() logger.Logger {
	return logger.New(logger.Options{Service: "kafka-test", Env: "test"})
}

func TestParseBrokers(t *testing.T) {
	t.Parallel()

	got := wikafka.ParseBrokers("broker-a:9092, broker-b:9092 ,,broker-c:9092")
	if len(got) != 3 || got[0] != "broker-a:9092" || got[1] != "broker-b:9092" || got[2] != "broker-c:9092" {
		t.Fatalf("ParseBrokers = %v", got)
	}
	if got := wikafka.ParseBrokers(""); len(got) != 0 {
		t.Fatalf("wikafka.ParseBrokers(\"\") = %v, want empty", got)
	}
	if got := wikafka.ParseBrokers(" , ,"); len(got) != 0 {
		t.Fatalf("wikafka.ParseBrokers(\" , ,\") = %v, want empty", got)
	}
}

func TestConfigValidate(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		cfg  wikafka.Config
		env  string
		want string // "" means no error; otherwise a substring of the error
	}{
		{name: "empty is valid (plain local dev)", cfg: wikafka.Config{}, env: "development"},
		{name: "paired credentials are valid", cfg: wikafka.Config{Username: "user", Password: "pass"}, env: "production"},
		{name: "explicit plain mechanism is valid", cfg: wikafka.Config{Username: "user", Password: "pass", SASLMechanism: "plain"}, env: "production"},
		{name: "mechanism is case-insensitive", cfg: wikafka.Config{Username: "user", Password: "pass", SASLMechanism: "PLAIN"}, env: "production"},
		{name: "username without password", cfg: wikafka.Config{Username: "user"}, env: "development", want: "must be set together"},
		{name: "password without username", cfg: wikafka.Config{Password: "pass"}, env: "development", want: "must be set together"},
		{name: "unsupported mechanism", cfg: wikafka.Config{Username: "user", Password: "pass", SASLMechanism: "scram-sha-256"}, env: "development", want: "unsupported KAFKA_SASL_MECHANISM"},
		{name: "skip verify allowed in development", cfg: wikafka.Config{TLSEnabled: true, TLSSkipVerify: true}, env: "development"},
		{name: "skip verify rejected in production", cfg: wikafka.Config{TLSEnabled: true, TLSSkipVerify: true}, env: "production", want: "KAFKA_TLS_SKIP_VERIFY"},
		{name: "skip verify rejected in staging", cfg: wikafka.Config{TLSEnabled: true, TLSSkipVerify: true}, env: "staging", want: "KAFKA_TLS_SKIP_VERIFY"},
		{name: "skip verify rejected when env is empty", cfg: wikafka.Config{TLSEnabled: true, TLSSkipVerify: true}, env: "", want: "KAFKA_TLS_SKIP_VERIFY"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.cfg.Validate(tc.env)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Validate() = nil, want error containing %q", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Validate() = %v, want error containing %q", err, tc.want)
			}
		})
	}
}

func TestConfigAuthEnabled(t *testing.T) {
	t.Parallel()

	if (wikafka.Config{}).AuthEnabled() {
		t.Fatal("AuthEnabled() = true for empty config")
	}
	if (wikafka.Config{Username: "user"}).AuthEnabled() {
		t.Fatal("AuthEnabled() = true for username without password")
	}
	if (wikafka.Config{Password: "pass"}).AuthEnabled() {
		t.Fatal("AuthEnabled() = true for password without username")
	}
	if !(wikafka.Config{Username: "user", Password: "pass"}).AuthEnabled() {
		t.Fatal("AuthEnabled() = false for paired credentials")
	}
}

func TestConfigDialer(t *testing.T) {
	t.Parallel()

	if d := (wikafka.Config{}).Dialer(); d != nil {
		t.Fatalf("dialer() = %v, want nil for plain config", d)
	}

	cfg := wikafka.Config{Username: "user", Password: "pass"}
	d := cfg.Dialer()
	if d == nil {
		t.Fatal("dialer() = nil, want a dialer for auth config")
	}
	mech, ok := d.SASLMechanism.(plain.Mechanism)
	if !ok {
		t.Fatalf("SASLMechanism = %T, want plain.Mechanism", d.SASLMechanism)
	}
	if mech.Username != "user" || mech.Password != "pass" {
		t.Fatalf("SASLMechanism = %+v, want user/pass", mech)
	}
	if d.TLS != nil {
		t.Fatalf("TLS = %v, want nil without TLSEnabled", d.TLS)
	}

	tlsCfg := wikafka.Config{TLSEnabled: true, TLSSkipVerify: true}.Dialer()
	if tlsCfg == nil || tlsCfg.TLS == nil {
		t.Fatal("dialer() TLS = nil, want a TLS config for TLSEnabled")
	}
	if tlsCfg.TLS.MinVersion != tls.VersionTLS12 {
		t.Fatalf("TLS.MinVersion = %v, want TLS 1.2", tlsCfg.TLS.MinVersion)
	}
	if !tlsCfg.TLS.InsecureSkipVerify {
		t.Fatal("TLS.InsecureSkipVerify = false, want true")
	}
	if tlsCfg.SASLMechanism != nil {
		t.Fatalf("SASLMechanism = %v, want nil without credentials", tlsCfg.SASLMechanism)
	}

	both := wikafka.Config{Username: "user", Password: "pass", TLSEnabled: true}.Dialer()
	if both == nil || both.SASLMechanism == nil || both.TLS == nil {
		t.Fatalf("dialer() = %+v, want SASL and TLS both set", both)
	}
}
