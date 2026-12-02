package elasticsearch_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/wichat/wichat/backend/wi-shared/infra/elasticsearch"
	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
)

func testLogger() logger.Logger {
	return logger.New(logger.Options{Service: "elasticsearch-test", Env: "test"})
}

func TestConfigValidate(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		cfg  elasticsearch.Config
		env  string
		want string // "" means no error; otherwise a substring of the error
	}{
		{name: "empty is valid (plain local dev)", cfg: elasticsearch.Config{}, env: "development"},
		{name: "explicit elasticsearch backend is valid", cfg: elasticsearch.Config{Backend: "elasticsearch"}, env: "production"},
		{name: "backend is case-insensitive", cfg: elasticsearch.Config{Backend: "Elasticsearch"}, env: "production"},
		{name: "paired credentials are valid", cfg: elasticsearch.Config{Username: "elastic", Password: "pass"}, env: "production"},
		{name: "opensearch backend is rejected", cfg: elasticsearch.Config{Backend: "opensearch"}, env: "development", want: "not yet implemented"},
		{name: "unknown backend is rejected", cfg: elasticsearch.Config{Backend: "solr"}, env: "development", want: "unsupported ELASTICSEARCH_BACKEND"},
		{name: "username without password", cfg: elasticsearch.Config{Username: "elastic"}, env: "development", want: "must be set together"},
		{name: "password without username", cfg: elasticsearch.Config{Password: "pass"}, env: "development", want: "must be set together"},
		{name: "skip verify allowed in development", cfg: elasticsearch.Config{TLSSkipVerify: true}, env: "development"},
		{name: "skip verify rejected in production", cfg: elasticsearch.Config{TLSSkipVerify: true}, env: "production", want: "ELASTICSEARCH_TLS_SKIP_VERIFY"},
		{name: "skip verify rejected in staging", cfg: elasticsearch.Config{TLSSkipVerify: true}, env: "staging", want: "ELASTICSEARCH_TLS_SKIP_VERIFY"},
		{name: "skip verify rejected when env is empty", cfg: elasticsearch.Config{TLSSkipVerify: true}, env: "", want: "ELASTICSEARCH_TLS_SKIP_VERIFY"},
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

func TestNewEmptyURL(t *testing.T) {
	t.Parallel()

	c, err := elasticsearch.New(elasticsearch.Config{}, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	if c != nil {
		t.Fatal("New with empty URL = non-nil, want nil")
	}
}

func TestNewRejectsOpenSearchBackend(t *testing.T) {
	t.Parallel()

	cfg := elasticsearch.Config{URL: "https://localhost:9200", Index: "messages", Backend: "opensearch"}
	if _, err := elasticsearch.New(cfg, testLogger()); err == nil {
		t.Fatal("New with opensearch backend = nil error, want error")
	}
	// Fails fast even when search is disabled (empty URL).
	if _, err := elasticsearch.New(elasticsearch.Config{Backend: "opensearch"}, testLogger()); err == nil {
		t.Fatal("New with opensearch backend and empty URL = nil error, want error")
	}
}

func TestNewRequiresIndex(t *testing.T) {
	t.Parallel()

	if _, err := elasticsearch.New(elasticsearch.Config{URL: "http://localhost:9200"}, testLogger()); err == nil {
		t.Fatal("New with URL but no index = nil error, want error")
	}
}

func TestNewRejectsUnpairedCredentials(t *testing.T) {
	t.Parallel()

	cfg := elasticsearch.Config{URL: "http://localhost:9200", Index: "messages", Username: "elastic"}
	if _, err := elasticsearch.New(cfg, testLogger()); err == nil {
		t.Fatal("New with username but no password = nil error, want error")
	}
}

func TestNewRejectsBadCACertFile(t *testing.T) {
	t.Parallel()

	cfg := elasticsearch.Config{URL: "http://localhost:9200", Index: "messages", TLSEnabled: true, CACertFile: "/nonexistent/ca.pem"}
	if _, err := elasticsearch.New(cfg, testLogger()); err == nil {
		t.Fatal("New with unreadable CA file = nil error, want error")
	}
}

func TestNewRejectsEmptyCACertFile(t *testing.T) {
	t.Parallel()

	path := writeTempFile(t, "not a pem certificate")
	cfg := elasticsearch.Config{URL: "https://localhost:9200", Index: "messages", CACertFile: path}
	if _, err := elasticsearch.New(cfg, testLogger()); err == nil {
		t.Fatal("New with a CA file holding no certificates = nil error, want error")
	}
}

func TestNewWithValidCACertFile(t *testing.T) {
	t.Parallel()

	cfg := elasticsearch.Config{URL: "https://localhost:9200", Index: "messages", CACertFile: testCACertFile(t)}
	c, err := elasticsearch.New(cfg, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	if c == nil {
		t.Fatal("New with https URL and valid CA file = nil, want a client")
	}
}

func TestNewPlainHTTP(t *testing.T) {
	t.Parallel()

	c, err := elasticsearch.New(elasticsearch.Config{URL: "http://localhost:9200", Index: "messages"}, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	if c == nil {
		t.Fatal("New with http URL = nil, want a client")
	}
}

func TestTransportFollowsTLS(t *testing.T) {
	t.Parallel()

	plain, err := (elasticsearch.Config{URL: "http://localhost:9200"}).Transport()
	if err != nil {
		t.Fatal(err)
	}
	if plain != nil {
		t.Fatalf("transport() = %v for http URL, want nil (default transport)", plain)
	}

	https, err := (elasticsearch.Config{URL: "https://localhost:9200"}).Transport()
	if err != nil {
		t.Fatal(err)
	}
	httpsTransport, ok := https.(*http.Transport)
	if !ok {
		t.Fatalf("transport() = %T for https URL, want *http.Transport", https)
	}
	if httpsTransport.TLSClientConfig == nil {
		t.Fatal("transport() TLSClientConfig = nil for https URL, want a TLS config")
	}
	if httpsTransport.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("transport() InsecureSkipVerify = true, want false by default")
	}

	forced, err := (elasticsearch.Config{URL: "http://localhost:9200", TLSEnabled: true, TLSSkipVerify: true}).Transport()
	if err != nil {
		t.Fatal(err)
	}
	forcedTransport, ok := forced.(*http.Transport)
	if !ok {
		t.Fatalf("transport() = %T for TLSEnabled, want *http.Transport", forced)
	}
	if !forcedTransport.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("transport() InsecureSkipVerify = false, want true for TLSSkipVerify")
	}
}

func TestTLSConfigLoadsCAFile(t *testing.T) {
	t.Parallel()

	cfg := elasticsearch.Config{URL: "https://localhost:9200", CACertFile: testCACertFile(t)}
	tlsCfg, err := cfg.TLSConfig()
	if err != nil {
		t.Fatal(err)
	}
	if tlsCfg == nil || tlsCfg.RootCAs == nil {
		t.Fatal("tlsConfig() RootCAs = nil, want the CA file loaded")
	}
	if tlsCfg.MinVersion != tls.VersionTLS12 {
		t.Fatalf("tlsConfig() MinVersion = %v, want TLS 1.2", tlsCfg.MinVersion)
	}
}

// testCACertFile writes a self-signed CA certificate to a temp PEM file.
func testCACertFile(t *testing.T) string {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "wi-shared test CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.CreateTemp(t.TempDir(), "ca-*.pem")
	if err != nil {
		t.Fatal(err)
	}
	if err := pem.Encode(f, &pem.Block{Type: "CERTIFICATE", Bytes: der}); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return f.Name()
}

func writeTempFile(t *testing.T, content string) string {
	t.Helper()

	f, err := os.CreateTemp(t.TempDir(), "bad-*.pem")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(content); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return f.Name()
}
