package config

import (
	"fmt"
	"strings"

	sharedconfig "github.com/wichat/wichat/backend/wi-shared/config"
	wies "github.com/wichat/wichat/backend/wi-shared/infra/elasticsearch"
	wikafka "github.com/wichat/wichat/backend/wi-shared/infra/kafka"
	wiminio "github.com/wichat/wichat/backend/wi-shared/infra/minio"
)

// Config is ms-chat service configuration.
type Config struct {
	Env                  string `mapstructure:"env"`
	LogLevel             string `mapstructure:"log_level"`
	Port                 string `mapstructure:"port"`
	GrpcBind             string `mapstructure:"grpc_bind"`
	DatabaseURL          string `mapstructure:"database_url"`
	MSUserHost           string `mapstructure:"ms_user_host"`
	KafkaBrokers         string `mapstructure:"kafka_brokers"`
	KafkaChatEventsTopic string `mapstructure:"kafka_chat_events_topic"`
	KafkaConsumerGroup   string `mapstructure:"kafka_consumer_group"`
	// Kafka SASL/TLS (wi-shared/infra/kafka). No dev defaults: empty means
	// plain-TCP local development. Production Kafka requires SASL, so
	// Validate requires Username/Password outside development.
	KafkaUsername            string `mapstructure:"kafka_username"`
	KafkaPassword            string `mapstructure:"kafka_password"`
	KafkaSASLMechanism       string `mapstructure:"kafka_sasl_mechanism"`
	KafkaTLSEnabled          bool   `mapstructure:"kafka_tls_enabled"`
	KafkaTLSSkipVerify       bool   `mapstructure:"kafka_tls_skip_verify"`
	ElasticsearchURL         string `mapstructure:"elasticsearch_url"`
	ElasticsearchMessagesIdx string `mapstructure:"elasticsearch_messages_index"`
	// Elasticsearch auth/TLS (wi-shared/infra/elasticsearch). No dev
	// defaults: empty means unauthenticated local development. Production
	// Elasticsearch has xpack security on, so Validate requires
	// Username/Password outside development.
	ElasticsearchBackend       string `mapstructure:"elasticsearch_backend"`
	ElasticsearchUsername      string `mapstructure:"elasticsearch_username"`
	ElasticsearchPassword      string `mapstructure:"elasticsearch_password"`
	ElasticsearchTLSEnabled    bool   `mapstructure:"elasticsearch_tls_enabled"`
	ElasticsearchTLSSkipVerify bool   `mapstructure:"elasticsearch_tls_skip_verify"`
	ElasticsearchCACertFile    string `mapstructure:"elasticsearch_ca_cert_file"`
	MinioEndpoint              string `mapstructure:"minio_endpoint"`
	MinioAccessKey             string `mapstructure:"minio_access_key"`
	MinioSecretKey             string `mapstructure:"minio_secret_key"`
	MinioBucket                string `mapstructure:"minio_bucket"`
	MinioPublicBaseURL         string `mapstructure:"minio_public_base_url"`
	MinioUseSSL                bool   `mapstructure:"minio_use_ssl"`
	MinioRegion                string `mapstructure:"minio_region"`
	InternalGrpcToken          string `mapstructure:"internal_grpc_token"`
}

// Defaults are applied when env / .env do not set a value.
var Defaults = Config{
	Env:                      "development",
	LogLevel:                 "info",
	Port:                     "3002",
	GrpcBind:                 "127.0.0.1",
	InternalGrpcToken:        "dev-internal-grpc-token",
	DatabaseURL:              "postgres://wichat:wichat@localhost:5432/wichat?sslmode=disable",
	MSUserHost:               "localhost:3001",
	KafkaBrokers:             "localhost:9092",
	KafkaChatEventsTopic:     "chat-events",
	KafkaConsumerGroup:       "ms-chat-search-indexer",
	ElasticsearchURL:         "http://localhost:9200",
	ElasticsearchMessagesIdx: "wichat-messages",
}

// Load reads configuration from defaults, optional envFile, and environment.
func Load(envFile string) (Config, error) {
	var cfg Config

	if err := sharedconfig.Load(envFile, &cfg, Defaults); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// ListenAddr returns the address for net.Listen (e.g. "127.0.0.1:3002").
func (c Config) ListenAddr() string {
	return sharedconfig.GrpcListenAddress(c.GrpcBind, c.Port)
}

// KafkaConfig maps ms-chat config onto the wi-shared Kafka config used by
// both the outbox producer and the search-index consumer.
func (c Config) KafkaConfig() wikafka.Config {
	return wikafka.Config{
		Brokers:       wikafka.ParseBrokers(c.KafkaBrokers),
		Topic:         strings.TrimSpace(c.KafkaChatEventsTopic),
		GroupID:       strings.TrimSpace(c.KafkaConsumerGroup),
		Username:      strings.TrimSpace(c.KafkaUsername),
		Password:      strings.TrimSpace(c.KafkaPassword),
		SASLMechanism: strings.TrimSpace(c.KafkaSASLMechanism),
		TLSEnabled:    c.KafkaTLSEnabled,
		TLSSkipVerify: c.KafkaTLSSkipVerify,
	}
}

// ElasticsearchConfig maps ms-chat config onto the wi-shared ES config
// used by the search indexer and the search query service.
func (c Config) ElasticsearchConfig() wies.Config {
	return wies.Config{
		URL:           strings.TrimSpace(c.ElasticsearchURL),
		Index:         strings.TrimSpace(c.ElasticsearchMessagesIdx),
		Backend:       strings.TrimSpace(c.ElasticsearchBackend),
		Username:      strings.TrimSpace(c.ElasticsearchUsername),
		Password:      strings.TrimSpace(c.ElasticsearchPassword),
		TLSEnabled:    c.ElasticsearchTLSEnabled,
		TLSSkipVerify: c.ElasticsearchTLSSkipVerify,
		CACertFile:    strings.TrimSpace(c.ElasticsearchCACertFile),
	}
}

// MinioConfig maps ms-chat config onto the wi-shared MinIO client config
// used for channel attachments. Empty Endpoint disables uploads.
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
	if sharedconfig.IsDevelopmentEnv(c.Env) {
		return nil
	}
	// Production Kafka is SASL_PLAINTEXT: an unauthenticated producer /
	// consumer cannot reach chat-events, so fail closed here instead of
	// at runtime.
	if strings.TrimSpace(c.KafkaUsername) == "" || strings.TrimSpace(c.KafkaPassword) == "" {
		return fmt.Errorf("KAFKA_USERNAME and KAFKA_PASSWORD are required when ENV=%s", c.Env)
	}
	// Production Elasticsearch has xpack security on: anonymous requests
	// are rejected, so the indexer would retry EnsureIndex forever.
	if strings.TrimSpace(c.ElasticsearchUsername) == "" || strings.TrimSpace(c.ElasticsearchPassword) == "" {
		return fmt.Errorf("ELASTICSEARCH_USERNAME and ELASTICSEARCH_PASSWORD are required when ENV=%s", c.Env)
	}
	// MinIO credentials are only meaningful with an endpoint; with one
	// set, empty keys would fail every upload at runtime instead.
	if strings.TrimSpace(c.MinioEndpoint) != "" &&
		(strings.TrimSpace(c.MinioAccessKey) == "" || strings.TrimSpace(c.MinioSecretKey) == "") {
		return fmt.Errorf("MINIO_ACCESS_KEY and MINIO_SECRET_KEY are required when MINIO_ENDPOINT is set and ENV=%s", c.Env)
	}
	return nil
}
