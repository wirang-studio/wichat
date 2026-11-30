# api-gateway

Public HTTP API (REST `/api/v1/`, auth today). Outbound: `microservices.Open` → `ms.User.GRPC.*`.

```bash
cp .env.example .env   # optional overrides
make dev    # Air live reload (start ms-user if gateway calls it)
make run    # single run
make check  # fmt, lint, test
```

From `backend/`: `make dev-api-gateway`.

## Layout

| Path | Role |
|------|------|
| `cmd/` | `main`, `healthcheck` (HTTP probe binary for the image HEALTHCHECK) |
| `internal/config/` | Service config (`config.Load`, `utils.Settings` squash) |
| `internal/server/` | HTTP listen, `microservices.Open`, route wiring |
| `internal/files/delivery/http/` | MinIO file proxy (`GET /files/{bucket}/{key...}`) |
| `internal/middleware/` | Request ID, CORS, rate limit, recover |
| `internal/auth/delivery/http/` | `handler.go`, `routes.go` — see [internal/auth/README.md](internal/auth/README.md) |
| `pkg/` | Gateway-only helpers — see [pkg/README.md](pkg/README.md) |

Default listen: **`PORT=3000`**.

## Production

Image: `wichat/api-gateway:<sha>` (multi-stage Go 1.26, distroless
nonroot). Build context is `backend/` (api-gateway + wi-shared + ms-user
via the `replace` directives in `go.mod` — the gateway imports
`ms-user/pkg/constants` for one limit; see `go.mod`).

```bash
# From backend/api-gateway:
make docker-build
# From the repo root on wistudio (CD does this):
API_GATEWAY_IMAGE=wichat/api-gateway:<sha> docker compose -f deploy/compose/api-gateway.yml up -d --wait
```

Health: `GET /api/v1/healthz` (always 200 while alive) and
`GET /api/v1/readyz` (200 only when ms-user/ms-chat answer; the image
HEALTHCHECK probes healthz via the `cmd/healthcheck` binary — the gateway
is plain HTTP, so ms-user's grpc-health-probe does not apply). Port 3000 is
bound to `127.0.0.1` only; public exposure is via the reverse proxy /
domains (`gateway.wichat.my.id`), never `0.0.0.0`. TLS is not set up yet:
the public URLs are still `http://`.

### Config: Kafka, Elasticsearch, MinIO

- **Kafka** — the realtime fanout consumer now uses SASL from
  `wi-shared/infra/kafka` (`KAFKA_USERNAME`, `KAFKA_PASSWORD`,
  `KAFKA_SASL_MECHANISM`, `KAFKA_TLS_ENABLED`, `KAFKA_TLS_SKIP_VERIFY`).
  Production Kafka is SASL_PLAINTEXT, so TLS stays off and skip-verify is
  rejected outside development. `KAFKA_USERNAME`/`KAFKA_PASSWORD` are
  **required** outside development — the gateway fails `Validate` at
  startup without them.
- **Elasticsearch** — the gateway holds **no ES client**: message/file
  search goes through ms-chat over gRPC, which owns the index. The ES env
  vars (`ELASTICSEARCH_URL`, `ELASTICSEARCH_BACKEND`,
  `ELASTICSEARCH_USERNAME`, `ELASTICSEARCH_PASSWORD`,
  `ELASTICSEARCH_TLS_ENABLED`, `ELASTICSEARCH_TLS_SKIP_VERIFY`,
  `ELASTICSEARCH_CA_CERT_FILE`) are still validated at startup — unpaired
  credentials, an unknown backend, or skip-verify outside development all
  fail closed. `ELASTICSEARCH_BACKEND=opensearch` is rejected: the
  OpenSearch adapter does not exist yet, so the gateway must **not** be
  pointed at Aiven.
- **MinIO proxy** — `GET /files/{bucket}/{key...}` streams objects from
  internal MinIO (`minio:9000`). Only the configured `MINIO_BUCKET`
  (`wichat-public`) is served; other bucket names 404. Public keys — the
  prefixes ms-user/ms-chat publish as public assets (`users/` avatars,
  `groups/` icons/banners, `channels/` attachments) — need no token, and
  their public URL is `MINIO_PUBLIC_BASE_URL` =
  `https://wichat.my.id/files/wichat-public`. Any other key in the bucket
  is private: a `Bearer` token is verified against ms-user (`Auth.Me`)
  before MinIO is read (missing/invalid → 401). MinIO's own port is never
  exposed. With `MINIO_ENDPOINT` empty the proxy answers 503.
  **Not verified end-to-end yet:** no live MinIO proxy test against
  production (no deployed gateway yet); Range requests are not supported
  (the shared MinIO client has no range read).

### Vault keys (wistudio/wichat/wichat-api-gateway)

CD writes the whole `.env` from this path; see `.env.example` for the full
list. Production values that matter most:

| Key | Production value |
|-----|------------------|
| `ENV` | `production` |
| `PORT` | `3000` |
| `MS_USER_HOST` / `MS_CHAT_HOST` / `MS_NOTIFICATION_HOST` | `ms-user:3001` / `ms-chat:3002` / empty (ms-notification not deployed yet — same as ms-user's Vault; no gateway handler calls it, and an empty value keeps it out of `/readyz`. Set `ms-notification:3005` when it deploys) |
| `WEB_ORIGIN` | `https://wichat.my.id` |
| `INTERNAL_GRPC_TOKEN` | **Same value as ms-user's** — never generate a new one for the gateway |
| `KAFKA_BROKERS` | `kafka:9092` |
| `KAFKA_USERNAME` / `KAFKA_PASSWORD` | Kafka SASL credentials from `wistudio/infra/kafka` |
| `KAFKA_SASL_MECHANISM` | `plain` |
| `MINIO_ENDPOINT` / `MINIO_BUCKET` / `MINIO_PUBLIC_BASE_URL` | `minio:9000` / `wichat-public` / `https://wichat.my.id/files/wichat-public` |
| `MINIO_ACCESS_KEY` / `MINIO_SECRET_KEY` | MinIO credentials from `wistudio/infra/minio` |
| `ELASTICSEARCH_URL` | `http://elasticsearch:9200` |
| `TURNSTILE_*` | Cloudflare Turnstile site/secret keys (production keys, never test keys) |
| `TRUSTED_PROXIES` | Must include the public reverse proxy (Docker `172.16.0.0/12` is covered by the default) |

**Status: the Vault path is NOT yet complete for this PR.** It currently
holds the old dev-oriented keys; the new Kafka/ES/MinIO keys above still
have to be written (from the user's local gateway env, with the production
adaptations in this table) before the CD deploy block can succeed — the
gateway will fail startup validation without `KAFKA_USERNAME` /
`KAFKA_PASSWORD`. That write is a separate step, waiting on the local env
values; it is not part of this PR and no secret values are in this repo.

### What is verified vs not

- Verified locally: `go build`, `go vet`, `go test ./...`, scoped coverage
  gate (72.9% vs 47% floor); CI runs lint → test → build → docker build.
- Verified by reading the code (not live): Kafka consumer construction
  with SASL via `wi-shared`, ES/MinIO config validation, files-proxy auth
  classes (unit-tested with fakes).
- **Not verified:** live Kafka SASL consume against production, live ES
  auth (no gateway ES client exists), MinIO proxy end-to-end against
  production MinIO, Vault path contents, actual deploy (CD block runs only
  after merge, and the merge itself is on hold pending confirmation).
