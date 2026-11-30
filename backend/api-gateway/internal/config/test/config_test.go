package test

import (
	"testing"

	"github.com/wichat/wichat/backend/api-gateway/internal/config"
)

func TestTurnstileVerifySecretToggle(t *testing.T) {
	t.Parallel()

	cfg := config.Defaults
	cfg.TurnstileSecretKey = "secret-key"
	cfg.TurnstileSiteKey = "site-key"
	if got := cfg.TurnstileVerifySecret(); got != "secret-key" {
		t.Fatalf("enabled: got %q", got)
	}
	if got := cfg.TurnstileClientSiteKey(); got != "site-key" {
		t.Fatalf("enabled site key: got %q", got)
	}

	cfg.TurnstileEnabled = false
	if got := cfg.TurnstileVerifySecret(); got != "" {
		t.Fatalf("disabled verify secret: got %q", got)
	}
	cfg.TurnstileSiteKey = "site-key"
	if got := cfg.TurnstileClientSiteKey(); got != "" {
		t.Fatalf("disabled client site key: got %q", got)
	}
}

func TestConfigValidateProduction(t *testing.T) {
	t.Parallel()

	dev := config.Defaults
	if err := dev.Validate(); err != nil {
		t.Fatalf("dev defaults should validate: %v", err)
	}

	cases := []struct {
		name    string
		mutate  func(*config.Config)
		wantErr bool
	}{
		{
			name: "valid production",
			mutate: func(c *config.Config) {
				c.Env = "production"
				c.WebOrigin = "https://chat.example.com"
				c.TurnstileSecretKey = "0x4AAAAAAA_real_secret_key"
				c.InternalGrpcToken = "prod-grpc-secret"
				c.KafkaUsername = "wichat"
				c.KafkaPassword = "prod-kafka-password"
			},
		},
		{
			name: "missing kafka credentials rejected in prod",
			mutate: func(c *config.Config) {
				c.Env = "production"
				c.WebOrigin = "https://chat.example.com"
				c.TurnstileSecretKey = "0x4AAAAAAA_real_secret_key"
				c.InternalGrpcToken = "prod-grpc-secret"
			},
			wantErr: true,
		},
		{
			name: "half kafka credentials rejected",
			mutate: func(c *config.Config) {
				c.KafkaUsername = "wichat"
			},
			wantErr: true,
		},
		{
			name: "kafka skip verify rejected in prod",
			mutate: func(c *config.Config) {
				c.Env = "production"
				c.WebOrigin = "https://chat.example.com"
				c.TurnstileSecretKey = "0x4AAAAAAA_real_secret_key"
				c.InternalGrpcToken = "prod-grpc-secret"
				c.KafkaUsername = "wichat"
				c.KafkaPassword = "prod-kafka-password"
				c.KafkaTLSEnabled = true
				c.KafkaTLSSkipVerify = true
			},
			wantErr: true,
		},
		{
			name: "unsupported kafka mechanism rejected",
			mutate: func(c *config.Config) {
				c.KafkaUsername = "wichat"
				c.KafkaPassword = "prod-kafka-password"
				c.KafkaSASLMechanism = "scram-sha-256"
			},
			wantErr: true,
		},
		{
			name: "opensearch backend rejected",
			mutate: func(c *config.Config) {
				c.ElasticsearchBackend = "opensearch"
			},
			wantErr: true,
		},
		{
			name: "half elasticsearch credentials rejected",
			mutate: func(c *config.Config) {
				c.ElasticsearchUsername = "elastic"
			},
			wantErr: true,
		},
		{
			name: "elasticsearch skip verify rejected in prod",
			mutate: func(c *config.Config) {
				c.Env = "production"
				c.WebOrigin = "https://chat.example.com"
				c.TurnstileSecretKey = "0x4AAAAAAA_real_secret_key"
				c.InternalGrpcToken = "prod-grpc-secret"
				c.KafkaUsername = "wichat"
				c.KafkaPassword = "prod-kafka-password"
				c.ElasticsearchTLSSkipVerify = true
			},
			wantErr: true,
		},
		{
			name: "minio endpoint without bucket rejected",
			mutate: func(c *config.Config) {
				c.MinioEndpoint = "minio:9000"
			},
			wantErr: true,
		},
		{
			name: "http web origin rejected in prod",
			mutate: func(c *config.Config) {
				c.Env = "production"
				c.WebOrigin = "http://chat.example.com"
				c.TurnstileSecretKey = "0x4AAAAAAA_real_secret_key"
			},
			wantErr: true,
		},
		{
			name: "empty turnstile secret rejected in prod",
			mutate: func(c *config.Config) {
				c.Env = "production"
				c.WebOrigin = "https://chat.example.com"
				c.TurnstileSecretKey = ""
			},
			wantErr: true,
		},
		{
			name: "dummy turnstile test secret rejected in prod",
			mutate: func(c *config.Config) {
				c.Env = "production"
				c.WebOrigin = "https://chat.example.com"
				c.TurnstileSecretKey = "1x0000000000000000000000000000000AA"
			},
			wantErr: true,
		},
		{
			name: "turnstile disabled allowed in prod (temporary)",
			mutate: func(c *config.Config) {
				c.Env = "production"
				c.WebOrigin = "https://chat.example.com"
				c.TurnstileEnabled = false
				c.TurnstileSecretKey = "0x4AAAAAAA_real_secret_key"
				c.InternalGrpcToken = "prod-grpc-secret"
				c.KafkaUsername = "wichat"
				c.KafkaPassword = "prod-kafka-password"
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := config.Defaults
			tc.mutate(&cfg)
			err := cfg.Validate()
			if tc.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestInfraConfigMapping(t *testing.T) {
	t.Parallel()

	cfg := config.Defaults
	cfg.KafkaBrokers = "kafka:9092"
	cfg.KafkaUsername = "wichat"
	cfg.KafkaPassword = "kafka-password"
	cfg.KafkaSASLMechanism = "plain"
	cfg.ElasticsearchURL = "http://elasticsearch:9200"
	cfg.ElasticsearchUsername = "elastic"
	cfg.ElasticsearchPassword = "es-password"
	cfg.MinioEndpoint = "minio:9000"
	cfg.MinioAccessKey = "wichat"
	cfg.MinioSecretKey = "minio-password"
	cfg.MinioBucket = "wichat-public"
	cfg.MinioPublicBaseURL = "https://wichat.my.id/files/wichat-public"

	kafkaCfg := cfg.KafkaConfig()
	if len(kafkaCfg.Brokers) != 1 || kafkaCfg.Brokers[0] != "kafka:9092" {
		t.Fatalf("kafka brokers = %v", kafkaCfg.Brokers)
	}
	if !kafkaCfg.AuthEnabled() || kafkaCfg.SASLMechanism != "plain" {
		t.Fatalf("kafka auth not mapped: %+v", kafkaCfg)
	}
	if cfg.KafkaConfig().Topic != "chat-events" {
		t.Fatalf("kafka topic = %q", cfg.KafkaConfig().Topic)
	}

	esCfg := cfg.ElasticsearchConfig()
	if esCfg.URL != "http://elasticsearch:9200" || esCfg.Username != "elastic" || esCfg.Password != "es-password" {
		t.Fatalf("elasticsearch config not mapped: %+v", esCfg)
	}

	if !cfg.MinioEnabled() {
		t.Fatal("minio should be enabled with endpoint + bucket")
	}
	minioCfg := cfg.MinioConfig()
	if minioCfg.Endpoint != "minio:9000" || minioCfg.Bucket != "wichat-public" ||
		minioCfg.PublicBaseURL != "https://wichat.my.id/files/wichat-public" {
		t.Fatalf("minio config not mapped: %+v", minioCfg)
	}

	cfg.MinioEndpoint = ""
	if cfg.MinioEnabled() {
		t.Fatal("minio should be disabled without endpoint")
	}
}
