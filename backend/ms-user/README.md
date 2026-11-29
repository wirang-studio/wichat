# ms-user

Identity and platform (gRPC): **auth** (login, sessions, OAuth, guest) and **user/workspace** (profiles, membership, RBAC, channel metadata).

```bash
cp .env.example .env   # DATABASE_URL, AUTH_JWT_SECRET, …
make migrate-up        # goose — apply internal/migrations (before first run)
make dev    # Air live reload
make run    # single run
make check  # fmt, lint, test (repository integration tests need Docker)
```

## Layout

| Path | Role |
|------|------|
| `internal/models/` | Service-wide types: `<domain>_model.go` + `<domain>_repository_model.go` (Bun rows) |
| `internal/migrations/` | Goose SQL (not run on startup) |
| `internal/auth/` | Auth use cases + gRPC; `repository/` = sessions/refresh + Redis challenges |
| `internal/user/` | User/workspace repo + [`service/service.go`](internal/user/service/service.go) (setup, guest) |
| `internal/group/` | Group membership [`service/service.go`](internal/group/service/service.go) |
| `internal/channel/` | Channel metadata (list, default seed) — [`internal/channel/README.md`](internal/channel/README.md) |
| `internal/general/` | Operational gRPC only (e.g. health liveness) — see [`internal/general/README.md`](internal/general/README.md) |
| `pkg/` | Grouped by role (`auth/`, `validator/`, `converter/`, `utils/`, …) — see [`pkg/README.md`](pkg/README.md) |
| `internal/server/` | gRPC listen, DB (`bun` + pgx), wiring |

Postgres: **Bun** for simple CRUD, raw SQL in each domain’s `repository/sql_queries.go`. Wire **two** repos from one DB in `server_run.go`: `user/repository.NewPgRepository(db)` + `auth/repository.NewPgRepository(db)`. See [`internal/auth/README.md`](internal/auth/README.md), [`internal/user/README.md`](internal/user/README.md), [`pkg/README.md`](pkg/README.md).

**Testing:** `repository/mock/pg_repository_mock.go` for fast service tests (no Postgres). Redis OTP stores — **miniredis** + `NewRedisEmailAuthStore` / `NewRedisPasswordResetStore`, not `repository/mock`.

Schema files: `internal/migrations/*.sql`. Goose tracks versions in `goose_db_version`.

Default listen: **`PORT=3001`** (gRPC).

From `backend/`: `make dev-ms-user`.

## Production

Image: `backend/ms-user/Dockerfile` (multi-stage Go 1.26, distroless,
non-root). Build context is `backend/` (ms-user + wi-shared via the replace
directive):

```bash
make docker-build   # from backend/ms-user
```

Compose: `deploy/compose/ms-user.yml` (project `wichat`, joins the infra
network; env from `backend/ms-user/.env`, written by CD from Vault
`wistudio/wichat/wichat-ms-user`).

Required keys in that Vault path (hosts must be the compose service names,
not localhost):

- `ENV=production`, `PORT=3001`, `GRPC_BIND=0.0.0.0`
- `DATABASE_URL=postgres://wichat:<password>@postgres:5432/wichat?sslmode=disable`
- `AUTH_JWT_SECRET` (32+ chars), `INTERNAL_GRPC_TOKEN` (generated; the dev
  default is rejected when `ENV` is not `development`)
- `REDIS_URL=redis://wichat:<password>@redis:6379/0` (default user disabled)
- `MINIO_ENDPOINT=minio:9000` + `MINIO_ACCESS_KEY` / `MINIO_SECRET_KEY` /
  `MINIO_BUCKET` / `MINIO_PUBLIC_BASE_URL`
- `WEB_ORIGIN=https://…`, `MFA_ENCRYPTION_KEY` (32+ chars, distinct from the
  JWT secret), `WEBAUTHN_RP_ID` / `WEBAUTHN_RP_ORIGINS`
- `MS_NOTIFICATION_HOST` — leave empty until ms-notification is deployed;
  email-code flows return `UNAVAILABLE` while it is unset.

Migrations are NOT run on startup. CD runs goose from the image before
starting the service:

```bash
docker run --rm --network wichat_default <image> \
  /usr/local/bin/goose -dir /migrations postgres "$DATABASE_URL" up
```

Health: the standard gRPC health service (`grpc.health.v1.Health/Check`,
probed by the image `HEALTHCHECK`) and the custom `General.Health` RPC both
reflect live Postgres + Redis reachability, re-probed every 10s. The
standard health endpoint is exempt from the internal-token interceptor.
