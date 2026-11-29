# ms-chat

Channel messages, outbox relay, and Elasticsearch indexing for WiChat.

## Domains

| Domain | Path | Delivery |
|--------|------|----------|
| `message` | `internal/message/` | gRPC (`MessageService`) |
| `outbox` | `internal/outbox/` | background relay → Kafka |
| `search` | `internal/search/` | Kafka consumer indexer (query API deferred) |
| `general` | `internal/general/` | gRPC health only |

## Shared database migrations

Goose runs from **ms-user** (`internal/migrations/`), but several migrations are **owned by ms-chat** data (comments in SQL):

| Migration | Schema |
|-----------|--------|
| `00021_messages.sql` | `messages`, reactions, attachments |
| `00049_message_channel_seq_outbox.sql` | `messages.channel_seq`, `channels.message_seq`, `event_outbox` |
| `00054_drop_messages_channel_seq_redundant_idx.sql` | drop duplicate `channel_seq` btree indexes (keep unique key) |

Apply with:

```bash
cd backend && make migrate-up
```

Both **ms-user** and **ms-chat** use the same `DATABASE_URL` (single Postgres instance).

## Local checks

```bash
cd backend/ms-chat && make check
```

## Production

Image: `wichat/ms-chat:<sha>` (multi-stage Go 1.27, distroless
nonroot). Build context is `backend/` (ms-chat + wi-shared via the
`replace` directive in `go.mod`).

```bash
# From backend/ms-chat:
make docker-build
# From the repo root on wistudio (CD does this):
MS_CHAT_IMAGE=wichat/ms-chat:<sha> docker compose -f deploy/compose/ms-chat.yml up -d --wait
```

Health: the standard gRPC health service (`grpc-health-probe
-addr=:3002`, also the image HEALTHCHECK). The probe reports SERVING
only while Postgres + ms-user answer; `General.Health` reports the same
state. Port 3002 is bound to `127.0.0.1` only — ms-chat is internal-only,
reached by the api-gateway over the Docker network, never exposed publicly.

**No migrations run for ms-chat at deploy time.** Its tables live in the
shared database whose goose migrations are owned by ms-user and already
applied (v58) by the ms-user CD block — running goose again for ms-chat
would be a duplicate no-op at best.

### Config: Kafka, Elasticsearch, MinIO

- **Kafka** — the outbox relay (producer) and the search indexer
  (consumer) share one config from `wi-shared/infra/kafka`
  (`KAFKA_USERNAME`, `KAFKA_PASSWORD`, `KAFKA_SASL_MECHANISM`,
  `KAFKA_TLS_ENABLED`, `KAFKA_TLS_SKIP_VERIFY`). Production Kafka is
  SASL_PLAINTEXT, so TLS stays off and skip-verify is rejected outside
  development. `KAFKA_USERNAME`/`KAFKA_PASSWORD` are **required**
  outside development — ms-chat fails `Validate` at startup without them.
- **Elasticsearch** — the indexer and the search query service use
  `wi-shared/infra/elasticsearch` (`ELASTICSEARCH_BACKEND`,
  `ELASTICSEARCH_USERNAME`, `ELASTICSEARCH_PASSWORD`,
  `ELASTICSEARCH_TLS_ENABLED`, `ELASTICSEARCH_TLS_SKIP_VERIFY`,
  `ELASTICSEARCH_CA_CERT_FILE`). Production Elasticsearch has xpack
  security on, so username/password are **required** outside development.
  `ELASTICSEARCH_BACKEND=opensearch` is rejected: the OpenSearch adapter
  does not exist yet, so ms-chat must **not** be pointed at Aiven. The
  indexer proves the credentials live at startup — its first
  `EnsureIndex` call is an authenticated request (a 401 there is logged
  and retried, not silent).
- **MinIO** — channel attachments use `wi-shared/infra/minio`. Empty
  `MINIO_ENDPOINT` disables uploads (disabled client). With an endpoint
  set, `MINIO_BUCKET` is required, and outside development the access/secret
  keys are required too. Public attachment URLs use
  `MINIO_PUBLIC_BASE_URL` = `https://wichat.my.id/files/wichat-public`.

### Vault keys (wistudio/wichat/wichat-ms-chat)

CD writes the whole `.env` from this path; see `.env.example` for the full
list. Production values that matter most:

| Key | Production value |
|-----|------------------|
| `ENV` | `production` |
| `PORT` | `3002` |
| `GRPC_BIND` | `0.0.0.0` |
| `MS_USER_HOST` | `ms-user:3001` |
| `INTERNAL_GRPC_TOKEN` | **Same value as ms-user's** — never generate a new one for ms-chat |
| `DATABASE_URL` | Postgres `wichat` database via `postgres:5432` |
| `KAFKA_BROKERS` | `kafka:9092` |
| `KAFKA_USERNAME` / `KAFKA_PASSWORD` | Kafka SASL credentials from `wistudio/infra/kafka` |
| `KAFKA_SASL_MECHANISM` | `plain` |
| `ELASTICSEARCH_URL` | `http://elasticsearch:9200` |
| `ELASTICSEARCH_BACKEND` | `elasticsearch` |
| `ELASTICSEARCH_USERNAME` / `ELASTICSEARCH_PASSWORD` | Elasticsearch credentials from `wistudio/infra/elasticsearch` |
| `MINIO_ENDPOINT` / `MINIO_BUCKET` / `MINIO_PUBLIC_BASE_URL` | `minio:9000` / `wichat-public` / `https://wichat.my.id/files/wichat-public` |
| `MINIO_ACCESS_KEY` / `MINIO_SECRET_KEY` | MinIO credentials from `wistudio/infra/minio` |

**Status: the Vault path is already complete (v2, 30 keys)** — Kafka SASL,
ES auth, and MinIO keys were written from the user's local env with the
production adaptations in this table before this PR. No Vault change is
needed for this PR unless a key proves missing at deploy time.

### What is verified vs not

- Verified locally: `go build`, `go vet`, `go test ./...`, scoped coverage
  gate (floor 4% in `.coverage-min` — ms-chat coverage is low by design
  for now, see the P0 note in the deploy-readiness review); CI runs
  lint → test → build → docker build.
- Verified by reading the code (not live): Kafka producer/consumer and ES
  client construction from the new env vars via `wi-shared`, config
  validation, health-probe wiring.
- **Not verified:** live Kafka SASL produce/consume against production,
  live ES auth (indexer `EnsureIndex`), actual deploy (CD block runs only
  after merge).
