# wi-shared

Shared libraries for WiChat backend services.

## Module READMEs

| Module | Description |
|--------|-------------|
| [config/README.md](config/README.md) | Viper load: defaults, `.env`, environment |
| [exception/README.md](exception/README.md) | Semantic errors, i18n codes, HTTP/gRPC kinds |
| [response/README.md](response/README.md) | JSON envelopes; `http` and `grpc` writers |
| [infra/logger/README.md](infra/logger/README.md) | `slog` logger (`Logger`, `New`) |
| [infra/minio/README.md](infra/minio/README.md) | S3/MinIO `Client` (upload, get, copy, delete) |
| [models/README.md](models/README.md) | Protobuf contracts, `make proto` |
| [microservices/README.md](microservices/README.md) | Outbound `Open`, `User.GRPC.*`, `utils` |
| `chat-events/` | Kafka JSON payloads (`chatEvents`) for topic `chat-events` |

## Kafka SASL + Elasticsearch auth (production-ready)

`infra/kafka` and `infra/elasticsearch` accept auth/TLS config; both keep
plain local-dev behavior when the new fields are empty. No new
dependencies: SASL/PLAIN lives in kafka-go itself, TLS in the standard
library.

### Kafka (`infra/kafka.Config`)

- `Username` + `Password` enable SASL/PLAIN. They must be set together;
  `Validate(env)` and `NewProducer`/`NewConsumer` fail fast otherwise.
- `SASLMechanism`: `""` (default, means plain when credentials are set) or
  `"plain"`. Anything else is rejected.
- `TLSEnabled` wraps broker connections in TLS (SASL_SSL). `TLSSkipVerify`
  is development-only: `Validate` rejects it outside `development`.
- Without auth/TLS, producers use the default transport and consumers use
  `kafka.DefaultDialer` — the previous plain-TCP behavior.

Env names services will use (wiring them is each service's prod-ready PR,
not this library): `KAFKA_USERNAME`, `KAFKA_PASSWORD`,
`KAFKA_SASL_MECHANISM`, `KAFKA_TLS_ENABLED`, `KAFKA_TLS_SKIP_VERIFY`.

### Elasticsearch (`infra/elasticsearch.Config`)

- `Username` + `Password` enable HTTP Basic auth (paired, same rule as
  Kafka). TLS is active for an `https://` URL, for `TLSEnabled`, or when
  `CACertFile` is set; the transport clones `http.DefaultTransport`, so
  proxy/keep-alive/timeout behavior is unchanged.
- `CACertFile` is a PEM file of CA certificates to trust instead of the
  system roots. An unreadable file, or one with no certificates, fails at
  `New` instead of silently falling back.
- `TLSSkipVerify` is development-only, same rule as Kafka.
- `Backend`: `""` / `"elasticsearch"` mean Elasticsearch via
  go-elasticsearch/v8. `"opensearch"` is reserved and rejected with "not
  yet implemented".

Env names services will use: `ELASTICSEARCH_USERNAME`,
`ELASTICSEARCH_PASSWORD`, `ELASTICSEARCH_BACKEND`,
`ELASTICSEARCH_TLS_ENABLED`, `ELASTICSEARCH_TLS_SKIP_VERIFY`,
`ELASTICSEARCH_CA_CERT_FILE`.

### OpenSearch seam (not implemented)

The `elasticsearch.Client` interface is the swap point for a future
OpenSearch/Aiven backend. go-elasticsearch/v8 does a product check and
rejects OpenSearch servers, so swapping backends needs a new adapter
implementing `Client` (e.g. on opensearch-go) plus a `NewOpenSearch`
constructor — not just a config change. Do not point this client at an
OpenSearch URL.

### gRPC plaintext (known P2, unchanged)

`microservices/utils/grpc.DialOptions` gained a `Validate(env)` helper
that rejects `Insecure: true` outside `development`. It is a startup-check
helper only: `Dial` and `DefaultDialOptions` (insecure, dev-only) are
unchanged, and no caller is forced to use it. TLS for service-to-service
gRPC is not wired yet.

### Known config footgun (unchanged, documented)

`config.Load` / `applyExplicitConfig`: an env var that is set but empty
falls back to the struct default (with a `slog.Warn`). That means an
explicitly-cleared secret can silently become the default value. This PR
deliberately does not change that behavior — it is load-bearing for
existing services and too risky to alter here. Services should treat
empty-but-set credentials as a startup error in their own validation.

## Architecture docs

- Errors and API envelopes: [docs/architecture/error-handling.md](../../docs/architecture/error-handling.md)
- Logging: [docs/architecture/logging.md](../../docs/architecture/logging.md)
- Service-to-service clients: [docs/architecture/microservices.md](../../docs/architecture/microservices.md)

Service layout in `ms-*` / gateway: `.cursor/rules/wichat-go-layers.mdc`.

From `backend/wi-shared/`: `make check`, `make proto` (requires [buf](https://buf.build/docs/installation)).
