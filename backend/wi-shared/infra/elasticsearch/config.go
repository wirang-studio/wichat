package elasticsearch

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// Config wires the Elasticsearch HTTP API.
//
// Auth/TLS fields are opt-in: leave Username/Password empty and TLSEnabled
// false for the unauthenticated behavior local development uses today.
// Services wire the new fields from the environment in their own
// prod-ready PRs; the names they will use are:
// ELASTICSEARCH_USERNAME, ELASTICSEARCH_PASSWORD, ELASTICSEARCH_BACKEND,
// ELASTICSEARCH_TLS_ENABLED, ELASTICSEARCH_TLS_SKIP_VERIFY,
// ELASTICSEARCH_CA_CERT_FILE.
//
// OpenSearch seam: Backend "opensearch" is reserved for a future adapter
// and is rejected by Validate/New until that adapter exists. See the Client
// interface in client.go: go-elasticsearch/v8 does a product check and
// rejects OpenSearch servers, so swapping backends needs a new adapter
// implementing Client — not just a config change.
type Config struct {
	URL   string
	Index string

	// Backend selects the search backend: "" and "elasticsearch" both mean
	// Elasticsearch via go-elasticsearch/v8. "opensearch" is reserved and
	// rejected (not yet implemented).
	Backend string

	// Username and Password enable HTTP Basic authentication. They must be
	// set together; see Validate.
	Username string
	Password string

	// TLSEnabled forces TLS even for a non-https URL. An https URL enables
	// TLS on its own.
	TLSEnabled bool
	// TLSSkipVerify skips server certificate verification. Development
	// only: Validate rejects it outside development.
	TLSSkipVerify bool
	// CACertFile is a PEM file of CA certificates to trust instead of the
	// system roots. Setting it also enables TLS.
	CACertFile string
}

// Validate checks the backend/auth/TLS fields fail-closed for the given
// env. env is the service environment ("development", "staging",
// "production"); anything other than "development" is treated as
// non-development.
func (c Config) Validate(env string) error {
	if err := c.validateBasic(); err != nil {
		return err
	}
	if c.TLSSkipVerify && !isDevelopmentEnv(env) {
		return fmt.Errorf("elasticsearch: ELASTICSEARCH_TLS_SKIP_VERIFY must not be true when ENV=%s", strings.TrimSpace(env))
	}
	return nil
}

// validateBasic checks backend and credential pairing without an
// environment, so New can fail fast at construction time. It does not
// check TLSSkipVerify, which needs an env, or CACertFile, which needs the
// file read in transport().
func (c Config) validateBasic() error {
	switch strings.ToLower(strings.TrimSpace(c.Backend)) {
	case "", "elasticsearch":
	case "opensearch":
		return fmt.Errorf("elasticsearch: ELASTICSEARCH_BACKEND=%q is not yet implemented: the OpenSearch adapter does not exist yet (see Client in client.go)", c.Backend)
	default:
		return fmt.Errorf("elasticsearch: unsupported ELASTICSEARCH_BACKEND %q (want \"elasticsearch\" or \"opensearch\")", c.Backend)
	}
	user := strings.TrimSpace(c.Username)
	pass := strings.TrimSpace(c.Password)
	if (user == "") != (pass == "") {
		return fmt.Errorf("elasticsearch: ELASTICSEARCH_USERNAME and ELASTICSEARCH_PASSWORD must be set together")
	}
	return nil
}

// tlsEnabled reports whether this client must use TLS: an https URL, an
// explicit TLSEnabled, or a CA file all imply TLS.
func (c Config) tlsEnabled() bool {
	if c.TLSEnabled || strings.TrimSpace(c.CACertFile) != "" {
		return true
	}
	u, err := url.Parse(strings.TrimSpace(c.URL))
	return err == nil && strings.EqualFold(u.Scheme, "https")
}

// tlsConfig builds the *tls.Config for the HTTP transport, or nil when TLS
// is not enabled. A CA file is loaded into RootCAs; an unreadable file or
// a file with no certificates is an error, so a misconfigured client fails
// at startup instead of silently falling back to the system roots.
func (c Config) tlsConfig() (*tls.Config, error) {
	if !c.tlsEnabled() {
		return nil, nil
	}
	cfg := &tls.Config{
		MinVersion: tls.VersionTLS12,
		//nolint:gosec // G402: InsecureSkipVerify is an explicit, development-only
		// opt-in (ELASTICSEARCH_TLS_SKIP_VERIFY); Validate rejects it outside development.
		InsecureSkipVerify: c.TLSSkipVerify,
	}
	if path := strings.TrimSpace(c.CACertFile); path != "" {
		//nolint:gosec // G304: path comes from operator config
		// (ELASTICSEARCH_CA_CERT_FILE), not from request/user input; a
		// wrong path fails closed with an error below.
		pem, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("elasticsearch: read ELASTICSEARCH_CA_CERT_FILE %q: %w", path, err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("elasticsearch: no certificates parsed from ELASTICSEARCH_CA_CERT_FILE %q", path)
		}
		cfg.RootCAs = pool
	}
	return cfg, nil
}

// transport builds the HTTP transport for the client, or nil to keep the
// go-elasticsearch default when TLS is not enabled. When TLS is enabled
// the transport clones http.DefaultTransport, so proxy, keep-alive and
// timeout behavior stay the same and only the TLS config changes.
func (c Config) transport() (http.RoundTripper, error) {
	tlsCfg, err := c.tlsConfig()
	if err != nil {
		return nil, err
	}
	if tlsCfg == nil {
		return nil, nil
	}
	base, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return &http.Transport{TLSClientConfig: tlsCfg}, nil
	}
	cloned := base.Clone()
	cloned.TLSClientConfig = tlsCfg
	return cloned, nil
}

// Transport returns the configured HTTP transport (or nil for default).
func (c Config) Transport() (http.RoundTripper, error) {
	return c.transport()
}

// TLSConfig returns the configured TLS config (or nil when TLS is disabled).
func (c Config) TLSConfig() (*tls.Config, error) {
	return c.tlsConfig()
}

// isDevelopmentEnv mirrors config.IsDevelopmentEnv without pulling the
// viper-based config package into infra.
func isDevelopmentEnv(env string) bool {
	return strings.EqualFold(strings.TrimSpace(env), "development")
}
