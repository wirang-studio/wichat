# ms-notification

Outbound email notifications for WiChat (password reset, email code,
group invite), delivered over SMTP.

## Domains

| Domain | Path | Delivery |
|--------|------|----------|
| `notify` | `internal/notify/` | gRPC (`NotifyService`) |
| `general` | `internal/general/` | gRPC health only |
| `templates` | `internal/templates/` | HTML email templates (`en`, `id`) |
| `mail` | `pkg/mail/` | SMTP sender (or log sender in dev) |

## Local checks

```bash
cd backend/ms-notification && make check
```

In development, an empty `SMTP_USER` selects the log sender: email is
logged, not sent. Set real SMTP credentials in `.env` to test delivery.

## Production

Image: `wichat/ms-notification:<sha>` (multi-stage Go 1.27, distroless
nonroot). Build context is `backend/` (ms-notification + wi-shared via the
`replace` directive in `go.mod`).

```bash
# From backend/ms-notification:
make docker-build
# From the repo root on wistudio (CD does this):
MS_NOTIFICATION_IMAGE=wichat/ms-notification:<sha> docker compose -f deploy/compose/ms-notification.yml up -d --wait
```

Health: the standard gRPC health service (`grpc-health-probe
-addr=:3005`, also the image HEALTHCHECK). The probe reports SERVING
once the process is up; `General.Health` reports the same state. Port
3005 is bound to `127.0.0.1` only — ms-notification is internal-only,
reached by the api-gateway and ms-user over the Docker network, never
exposed publicly.

**No database, no migrations.** ms-notification is stateless (SMTP
only); nothing runs at deploy time besides the container itself.

### Config: SMTP

- **SMTP** — the only external dependency, via `pkg/mail` (`SMTP_HOST`,
  `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD`, `SMTP_FROM`,
  `SMTP_SECURE`). Production uses the Brevo relay: port 587 with
  STARTTLS (`SMTP_SECURE=false`, TLS mandatory). `SMTP_HOST`,
  `SMTP_USER`, `SMTP_PASSWORD`, and `SMTP_FROM` are **required**
  outside development — ms-notification fails `Validate` at startup
  without them, because a missing credential would otherwise only
  surface as a failed send at runtime.
- **SMTP is only dialled per send.** The health probe therefore has no
  SMTP check: it reports SERVING once the process is listening. A bad
  relay password is not caught at startup — the first real send logs
  `smtp send failed` and the RPC returns Unavailable. The send path is
  proven live only by an actual notification (password reset, email
  code, or group invite), not by the deploy smoke test.

### Vault keys (wistudio/wichat/wichat-ms-notification)

CD writes the whole `.env` from this path; see `.env.example` for the
full list. Production values that matter most:

| Key | Production value |
|-----|------------------|
| `ENV` | `production` |
| `PORT` | `3005` |
| `GRPC_BIND` | `0.0.0.0` |
| `INTERNAL_GRPC_TOKEN` | **Same value as ms-user's** — never generate a new one for ms-notification |
| `SMTP_HOST` / `SMTP_PORT` / `SMTP_SECURE` | SMTP relay host, port, TLS mode (from the user's local env) |
| `SMTP_USER` / `SMTP_PASSWORD` | SMTP relay credentials (from the user's local env) |
| `SMTP_FROM` | Sender address (from the user's local env) |

**Status: the Vault path is already complete (v2, 11 keys)** — SMTP
values were written from the user's local env before this PR. No Vault
change is needed for this PR unless a key proves missing at deploy time.

### What is verified vs not

- Verified locally: `go build`, `go vet`, `go test ./...`, scoped coverage
  gate (floor 43% in `.coverage-min`); CI runs lint → test → build →
  docker build.
- Verified by reading the code (not live): SMTP config validation,
  health-probe wiring, CD block.
- **Not verified:** a live SMTP send against the production relay
  (needs a real notification trigger), actual deploy (CD block runs
  only after merge).
