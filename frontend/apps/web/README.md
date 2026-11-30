# WiChat web client (Next.js)

From **`frontend/`** (pnpm workspace + Husky at repo root):

```bash
cd frontend
pnpm install
cp apps/web/.env.example apps/web/.env.local
pnpm --filter web-client dev
```

Or from this directory: `pnpm dev` (after `pnpm install` in `frontend/`).

Dev server: **http://localhost:8080**. **api-gateway** **:3000** (`NEXT_PUBLIC_API_URL`); **ms-user** **:3001** (gRPC, not for browser).

**Quality gate before PR:**

```bash
cd frontend && pnpm --filter web-client check
# or from this folder: make check
```

Pre-commit runs lint-staged from `frontend/` (ESLint + Prettier on staged app/package files).

Conventions: [frontend/README.md](../../README.md), `.cursor/rules/wichat-web-*.mdc`.

## Production

Image: `wichat/frontend:<sha>` (multi-stage Node 20, `output: "standalone"`,
nonroot). Build context is `frontend/` (pnpm workspace root). From the repo
root on wistudio (CD does this):

```bash
# From frontend/apps/web:
make docker-build
# From the repo root on wistudio (CD does this, with Vault NEXT_PUBLIC_*):
FRONTEND_IMAGE=wichat/frontend:<sha> docker compose -f deploy/compose/frontend.yml up -d --wait
```

Health: the Docker `HEALTHCHECK` (`GET /favicon.ico` on `:8080`). Port 8080
is bound to `127.0.0.1` only — the UI is reached publicly via
`http://wichat.my.id/` (reverse proxy), never directly.

### Config: NEXT_PUBLIC_* (baked at build time)

`NEXT_PUBLIC_API_URL`, `NEXT_PUBLIC_REALTIME_WS_URL`, and
`NEXT_PUBLIC_OBJECT_PUBLIC_BASE_URL` are inlined into client bundles by
`next build`, so CD rebuilds the image from the Vault `.env.local` on every
deploy — never reuse a stale image after a value change. Server-only keys
(`KLIPY_APP_KEY`, `GIPHY_API_KEY`, `API_GATEWAY_PROXY_TARGET`) are
runtime-only and come from the compose `env_file`, never as build args.

### Vault keys (wistudio/wichat/wichat-frontend-web)

CD writes the whole `.env.local` from this path; see `.env.example` for the
full list. Production values that matter most:

| Key                                  | Production value                             |
| ------------------------------------ | -------------------------------------------- |
| `NEXT_PUBLIC_API_URL`                | `https://wichat.my.id`                       |
| `NEXT_PUBLIC_REALTIME_WS_URL`        | `wss://gateway.wichat.my.id/api/v1/realtime` |
| `NEXT_PUBLIC_OBJECT_PUBLIC_BASE_URL` | `https://wichat.my.id/files/wichat-public`   |
| `KLIPY_APP_KEY`                      | server-only, from Vault                      |
| `API_GATEWAY_PROXY_TARGET`           | `http://127.0.0.1:3000` (dev rewrites only)  |
| `GIPHY_API_KEY`                      | server-only, from Vault                      |

**Status: the Vault path is already complete (v2, 6 keys)** — no Vault change
is needed for this PR unless a key proves missing at deploy time.

### What is verified vs not

- Verified by CI: ESLint + Prettier, `tsc --noEmit`, `next build`,
  docker build.
- Verified by reading the code (not live): `output: "standalone"` layout,
  healthcheck, compose wiring, CD block.
- **Not verified:** live deploy (CD block runs only after merge), baked
  `NEXT_PUBLIC_*` values in the production image (verified post-deploy by
  grepping the built chunks for `https://wichat.my.id`).
- Turnstile was removed from the frontend in this PR (widget, hooks, e2e,
  `turnstile_token` contracts, CSP `challenges.cloudflare.com` entries) —
  the gateway already ignores `turnstile_token`, so nothing breaks.
