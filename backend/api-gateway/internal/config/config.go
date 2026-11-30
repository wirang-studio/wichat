package config

import (
	"fmt"
	"os"
	"strings"

	sharedconfig "github.com/wichat/wichat/backend/wi-shared/config"
	wies "github.com/wichat/wichat/backend/wi-shared/infra/elasticsearch"
	wikafka "github.com/wichat/wichat/backend/wi-shared/infra/kafka"
	wiminio "github.com/wichat/wichat/backend/wi-shared/infra/minio"
	"github.com/wichat/wichat/backend/wi-shared/microservices/utils"
)

// Config is api-gateway service configuration.
type Config struct {
	Env                        string `mapstructure:"env"`
	LogLevel                   string `mapstructure:"log_level"`
	Port                       string `mapstructure:"port"`
	UserHost                   string `mapstructure:"ms_user_host"`
	ChatHost                   string `mapstructure:"ms_chat_host"`
	NotificationHost           string `mapstructure:"ms_notification_host"`
	WebOrigin                  string `mapstructure:"web_origin"`
	KafkaBrokers               string `mapstructure:"kafka_brokers"`
	KafkaChatEventsTopic       string `mapstructure:"kafka_chat_events_topic"`
	KafkaRealtimeConsumerGroup string `mapstructure:"kafka_realtime_consumer_group"`
	// Kafka SASL/TLS (wi-shared/infra/kafka). No dev defaults: empty means
	// plain-TCP local development. Production Kafka requires SASL, so
	// Validate requires Username/Password outside development.
	KafkaUsername      string `mapstructure:"kafka_username"`
	KafkaPassword      string `mapstructure:"kafka_password"`
	KafkaSASLMechanism string `mapstructure:"kafka_sasl_mechanism"`
	KafkaTLSEnabled    bool   `mapstructure:"kafka_tls_enabled"`
	KafkaTLSSkipVerify bool   `mapstructure:"kafka_tls_skip_verify"`
	// Elasticsearch auth/TLS (wi-shared/infra/elasticsearch). The gateway
	// holds no ES client today — message/file search goes through ms-chat
	// over gRPC, which owns the index — but the config is validated here so
	// a misconfigured backend, unpaired credentials, or Backend=opensearch
	// (reserved, no adapter yet) fails closed at startup instead of
	// silently applying when a direct search client lands.
	ElasticsearchURL           string `mapstructure:"elasticsearch_url"`
	ElasticsearchBackend       string `mapstructure:"elasticsearch_backend"`
	ElasticsearchUsername      string `mapstructure:"elasticsearch_username"`
	ElasticsearchPassword      string `mapstructure:"elasticsearch_password"`
	ElasticsearchTLSEnabled    bool   `mapstructure:"elasticsearch_tls_enabled"`
	ElasticsearchTLSSkipVerify bool   `mapstructure:"elasticsearch_tls_skip_verify"`
	ElasticsearchCACertFile    string `mapstructure:"elasticsearch_ca_cert_file"`
	// MinIO object storage (wi-shared/infra/minio) for the /files/* proxy.
	// Empty Endpoint disables the proxy (503). Bucket is the single bucket
	// served; PublicBaseURL is the public URL prefix for its objects
	// (https://wichat.my.id/files/wichat-public in production).
	MinioEndpoint      string         `mapstructure:"minio_endpoint"`
	MinioAccessKey     string         `mapstructure:"minio_access_key"`
	MinioSecretKey     string         `mapstructure:"minio_secret_key"`
	MinioBucket        string         `mapstructure:"minio_bucket"`
	MinioPublicBaseURL string         `mapstructure:"minio_public_base_url"`
	MinioUseSSL        bool           `mapstructure:"minio_use_ssl"`
	MinioRegion        string         `mapstructure:"minio_region"`
	InstanceID         string         `mapstructure:"instance_id"`
	TrustedProxies     string         `mapstructure:"trusted_proxies"`
	TurnstileEnabled   bool           `mapstructure:"turnstile_enabled"`
	TurnstileSiteKey   string         `mapstructure:"turnstile_site_key"`
	TurnstileSecretKey string         `mapstructure:"turnstile_secret_key"`
	InternalGrpcToken  string         `mapstructure:"internal_grpc_token"`
	InviteOnly         bool           `mapstructure:"invite_only"`
	Microservices      utils.Settings `mapstructure:",squash"`
}

// Defaults are applied when env / .env do not set a value.
var Defaults = Config{
	Env:                        "development",
	LogLevel:                   "info",
	Port:                       "3000",
	UserHost:                   "localhost:3001",
	ChatHost:                   "localhost:3002",
	NotificationHost:           "localhost:3005",
	WebOrigin:                  "http://localhost:8080",
	KafkaBrokers:               "localhost:9092",
	KafkaChatEventsTopic:       "chat-events",
	KafkaRealtimeConsumerGroup: "api-gateway-realtime",
	InstanceID:                 "local",
	TurnstileEnabled:           true,
	Microservices:              utils.DefaultSettings,
	InternalGrpcToken:          "dev-internal-grpc-token",
}

// Load reads configuration from defaults, optional envFile, and environment.
func Load(envFile string) (Config, error) {
	var cfg Config

	if err := sharedconfig.Load(envFile, &cfg, Defaults); err != nil {
		return Config{}, err
	}

	if strings.TrimSpace(cfg.InstanceID) == "" || cfg.InstanceID == "local" {
		if host, err := os.Hostname(); err == nil && strings.TrimSpace(host) != "" {
			cfg.InstanceID = host
		}
	}

	return cfg, nil
}

// HTTPListenAddr returns the address for net/http.Server (e.g. ":3000").
func (c Config) HTTPListenAddr() string {
	return sharedconfig.ListenAddress(c.Port)
}

// SecureCookies is false for local HTTP development.
func (c Config) SecureCookies() bool {
	return !strings.EqualFold(strings.TrimSpace(c.Env), "development")
}

// TurnstileVerifySecret is empty when verification is disabled (see TURNSTILE_ENABLED).
func (c Config) TurnstileVerifySecret() string {
	if !c.TurnstileEnabled {
		return ""
	}
	return strings.TrimSpace(c.TurnstileSecretKey)
}

// TurnstileClientSiteKey is exposed to the web client; empty when Turnstile is disabled.
func (c Config) TurnstileClientSiteKey() string {
	if !c.TurnstileEnabled {
		return ""
	}
	return strings.TrimSpace(c.TurnstileSiteKey)
}

// KafkaConfig maps gateway config onto the wi-shared Kafka consumer config.
func (c Config) KafkaConfig() wikafka.Config {
	return wikafka.Config{
		Brokers:       wikafka.ParseBrokers(c.KafkaBrokers),
		Topic:         strings.TrimSpace(c.KafkaChatEventsTopic),
		GroupID:       c.RealtimeKafkaGroupID(),
		Username:      strings.TrimSpace(c.KafkaUsername),
		Password:      strings.TrimSpace(c.KafkaPassword),
		SASLMechanism: strings.TrimSpace(c.KafkaSASLMechanism),
		TLSEnabled:    c.KafkaTLSEnabled,
		TLSSkipVerify: c.KafkaTLSSkipVerify,
	}
}

// ElasticsearchConfig maps gateway config onto the wi-shared ES config.
// No client is built from it yet (see the field comment); Validate still
// runs so bad values fail fast.
func (c Config) ElasticsearchConfig() wies.Config {
	return wies.Config{
		URL:           strings.TrimSpace(c.ElasticsearchURL),
		Backend:       strings.TrimSpace(c.ElasticsearchBackend),
		Username:      strings.TrimSpace(c.ElasticsearchUsername),
		Password:      strings.TrimSpace(c.ElasticsearchPassword),
		TLSEnabled:    c.ElasticsearchTLSEnabled,
		TLSSkipVerify: c.ElasticsearchTLSSkipVerify,
		CACertFile:    strings.TrimSpace(c.ElasticsearchCACertFile),
	}
}

// MinioConfig maps gateway config onto the wi-shared MinIO client config.
func (c Config) MinioConfig() wiminio.Config {
	return wiminio.Config{
		Endpoint:      strings.TrimSpace(c.MinioEndpoint),
		AccessKey:     strings.TrimSpace(c.MinioAccessKey),
		SecretKey:     strings.TrimSpace(c.MinioSecretKey),
		Bucket:        strings.TrimSpace(c.MinioBucket),
		PublicBaseURL: strings.TrimSpace(c.MinioPublicBaseURL),
		UseSSL:        c.MinioUseSSL,
		Region:        strings.TrimSpace(c.MinioRegion),
	}
}

// MinioEnabled reports whether the /files/* proxy can serve objects.
func (c Config) MinioEnabled() bool {
	return strings.TrimSpace(c.MinioEndpoint) != "" && strings.TrimSpace(c.MinioBucket) != ""
}

// Validate enforces production safety invariants when Env is not development.
func (c Config) Validate() error {
	if err := sharedconfig.RequireInternalGrpcToken(c.Env, c.InternalGrpcToken); err != nil {
		return err
	}
	if err := c.KafkaConfig().Validate(c.Env); err != nil {
		return err
	}
	if err := c.ElasticsearchConfig().Validate(c.Env); err != nil {
		return err
	}
	if strings.TrimSpace(c.MinioEndpoint) != "" && strings.TrimSpace(c.MinioBucket) == "" {
		return fmt.Errorf("MINIO_BUCKET is required when MINIO_ENDPOINT is set")
	}
	if !c.SecureCookies() {
		return nil
	}
	// Production Kafka is SASL_PLAINTEXT: an unauthenticated consumer
	// cannot read chat-events, so fail closed here instead of at runtime.
	if strings.TrimSpace(c.KafkaUsername) == "" || strings.TrimSpace(c.KafkaPassword) == "" {
		return fmt.Errorf("KAFKA_USERNAME and KAFKA_PASSWORD are required when ENV=%s", c.Env)
	}
	origin := strings.ToLower(strings.TrimSpace(c.WebOrigin))
	if !strings.HasPrefix(origin, "https://") {
		return fmt.Errorf("WEB_ORIGIN must use https:// when ENV=%s", c.Env)
	}
	// TEMPORARY (2026-11-30): Turnstile may be disabled while its widget
	// is broken ("Invalid sitekey" on /sign-in blocks login entirely).
	// Production normally runs with Turnstile enabled; revert this
	// allowance once the Cloudflare widget is fixed.
	if !c.TurnstileEnabled {
		return nil
	}
	secret := strings.TrimSpace(c.TurnstileSecretKey)
	if secret == "" {
		return fmt.Errorf("TURNSTILE_SECRET_KEY is required when ENV=%s", c.Env)
	}
	if strings.HasPrefix(secret, "1x0000") || strings.HasPrefix(secret, "2x0000") || strings.HasPrefix(secret, "3x0000") {
		return fmt.Errorf("TURNSTILE_SECRET_KEY must not use Cloudflare test keys when ENV=%s", c.Env)
	}
	return nil
}

// RealtimeKafkaGroupID is a per-instance consumer group for broadcast fanout.
func (c Config) RealtimeKafkaGroupID() string {
	prefix := strings.TrimSpace(c.KafkaRealtimeConsumerGroup)
	if prefix == "" {
		prefix = "api-gateway-realtime"
	}
	instance := strings.TrimSpace(c.InstanceID)
	if instance == "" {
		instance = "unknown"
	}
	return fmt.Sprintf("%s-%s", prefix, instance)
}
