#!/usr/bin/env bash
# CD production: sync app repo on wistudio + materialize Vault secrets into .env.
# Infra (Postgres/Redis/Kafka/ES/MinIO) is host-managed under /home/docker-dir/wichat-infra
# and is intentionally NOT started/updated by this workflow.
set -euo pipefail

DEPLOY_HOST="${DEPLOY_HOST:-wistudio}"
DEPLOY_PATH="${DEPLOY_PATH:-/home/docker-dir/wichat}"
VAULT_MOUNT="${VAULT_MOUNT:-wistudio}"
BRANCH="${BRANCH:-main}"

if [[ -z "${VAULT_ADDR:-}" || -z "${VAULT_TOKEN:-}" ]]; then
  echo "VAULT_ADDR and VAULT_TOKEN are required" >&2
  exit 1
fi

ssh_deploy() {
  ssh -o BatchMode=yes -o IdentitiesOnly=yes "$DEPLOY_HOST" "$@"
}

echo "==> Sync ${BRANCH} on ${DEPLOY_HOST}:${DEPLOY_PATH}"
ssh_deploy "bash -s" << EOF
set -euo pipefail
cd "${DEPLOY_PATH}"
git remote set-url origin https://github.com/wirang-studio/wichat.git
git fetch origin "${BRANCH}"
git checkout "${BRANCH}"
git reset --hard "origin/${BRANCH}"
EOF

write_env_from_vault() {
  local secret_path="$1"
  local remote_file="$2"
  local tmp
  tmp="$(mktemp)"
  chmod 600 "$tmp"

  vault kv get -mount="${VAULT_MOUNT}" -format=json "${secret_path}" \
    | jq -r '.data.data | to_entries[] | "\(.key)=\(.value)"' >"$tmp"

  if [[ ! -s "$tmp" ]]; then
    echo "empty secret: ${VAULT_MOUNT}/${secret_path}" >&2
    rm -f "$tmp"
    exit 1
  fi

  echo "==> Write ${remote_file} from ${VAULT_MOUNT}/${secret_path}"
  ssh_deploy "mkdir -p \"\$(dirname '${remote_file}')\""
  scp -o BatchMode=yes -o IdentitiesOnly=yes "$tmp" "${DEPLOY_HOST}:${remote_file}"
  ssh_deploy "chmod 600 '${remote_file}'"
  rm -f "$tmp"
}

write_env_from_vault "wichat/wichat-api-gateway" "${DEPLOY_PATH}/backend/api-gateway/.env"
write_env_from_vault "wichat/wichat-ms-user" "${DEPLOY_PATH}/backend/ms-user/.env"
write_env_from_vault "wichat/wichat-ms-chat" "${DEPLOY_PATH}/backend/ms-chat/.env"
write_env_from_vault "wichat/wichat-ms-notification" "${DEPLOY_PATH}/backend/ms-notification/.env"
write_env_from_vault "wichat/wichat-frontend-web" "${DEPLOY_PATH}/frontend/apps/web/.env.local"

# ms-user deploy (build image + goose migrate + compose up).
# Infra stays host-managed; only the ms-user app service is started here.
# The .env for ms-user was written above from Vault
# (wistudio/wichat/wichat-ms-user); DATABASE_URL/REDIS_URL/MINIO_ENDPOINT in
# that Vault entry must use the compose service names (postgres/redis/minio),
# not localhost, or both the migration and the service will fail to connect.
echo "==> Deploy ms-user (build + migrate + up)"
ssh_deploy "bash -s" << EOF
set -euo pipefail
cd "${DEPLOY_PATH}"
SHA=\$(git rev-parse --short HEAD)
IMAGE="wichat/ms-user:\${SHA}"

echo "==> Build \${IMAGE}"
docker build -f backend/ms-user/Dockerfile -t "\${IMAGE}" -t wichat/ms-user:latest backend/

echo "==> Wait for infra (postgres, redis, minio) healthy"
for svc in postgres redis minio; do
  for i in \$(seq 1 60); do
    st=\$(docker inspect --format '{{.State.Health.Status}}' "wichat-\${svc}-1" 2>/dev/null || echo missing)
    [ "\$st" = "healthy" ] && break
    sleep 2
  done
  st=\$(docker inspect --format '{{.State.Health.Status}}' "wichat-\${svc}-1" 2>/dev/null || echo missing)
  [ "\$st" = "healthy" ] || { echo "infra \$svc not healthy: \$st" >&2; exit 1; }
done

echo "==> Migrate ms-user (goose up, manual job — never on startup)"
DATABASE_URL=\$(grep '^DATABASE_URL=' backend/ms-user/.env | cut -d= -f2-)
[ -n "\$DATABASE_URL" ] || { echo "DATABASE_URL missing in backend/ms-user/.env" >&2; exit 1; }
docker run --rm --network wichat_default --entrypoint /usr/local/bin/goose -e "DATABASE_URL=\$DATABASE_URL" "\$IMAGE" -dir /migrations postgres "\$DATABASE_URL" up

echo "==> Start ms-user (rolling swap: new container first, swap after SERVING)"
source deploy/scripts/rolling-swap.sh
rolling_swap deploy/compose/ms-user.yml ms-user "MS_USER_IMAGE=\$IMAGE" :3001
echo "==> ms-user healthy on :3001"
EOF

# api-gateway deploy (build image + compose up).
# The .env for api-gateway was written above from Vault
# (wistudio/wichat/wichat-api-gateway). It must already contain the
# production Kafka SASL credentials (KAFKA_USERNAME/KAFKA_PASSWORD from
# wistudio/infra/kafka) and INTERNAL_GRPC_TOKEN identical to ms-user's —
# Validate fails the container at startup without them. Hosts in that Vault
# entry must use the compose service names (ms-user:3001, ms-chat:3002,
# kafka:9092, minio:9000), not localhost.
# ms-user must be healthy first: the gateway's /api/v1/readyz is degraded
# until ms-user answers, and the /files/* proxy verifies tokens via ms-user.
echo "==> Deploy api-gateway (build + up)"
ssh_deploy "bash -s" << EOF
set -euo pipefail
cd "${DEPLOY_PATH}"
SHA=\$(git rev-parse --short HEAD)
IMAGE="wichat/api-gateway:\${SHA}"

echo "==> Build \${IMAGE}"
docker build -f backend/api-gateway/Dockerfile -t "\${IMAGE}" -t wichat/api-gateway:latest backend/

echo "==> Wait for kafka healthy"
for i in \$(seq 1 60); do
  st=\$(docker inspect --format '{{.State.Health.Status}}' "wichat-kafka-1" 2>/dev/null || echo missing)
  [ "\$st" = "healthy" ] && break
  sleep 2
done
st=\$(docker inspect --format '{{.State.Health.Status}}' "wichat-kafka-1" 2>/dev/null || echo missing)
[ "\$st" = "healthy" ] || { echo "infra kafka not healthy: \$st" >&2; exit 1; }

echo "==> Wait for ms-user healthy"
for i in \$(seq 1 60); do
  if docker compose -f deploy/compose/ms-user.yml exec -T ms-user /bin/grpc-health-probe -addr=:3001 >/dev/null 2>&1 </dev/null; then
    break
  fi
  sleep 2
done
docker compose -f deploy/compose/ms-user.yml exec -T ms-user /bin/grpc-health-probe -addr=:3001 </dev/null

echo "==> Start api-gateway"
API_GATEWAY_IMAGE="\$IMAGE" docker compose -f deploy/compose/api-gateway.yml up -d --wait
curl -fsS http://127.0.0.1:3000/api/v1/healthz
# readyz is best-effort for now: it stays degraded (503) until
# ms-notification is deployed (ms-chat is already up). Make this a hard
# check (curl -fsS) once ms-notification is up — see the ms-notification
# block below.
if ! curl -fsS http://127.0.0.1:3000/api/v1/readyz; then
  echo "==> WARNING: api-gateway readyz degraded (expected until ms-notification deploys)" >&2
fi
echo "==> api-gateway healthy on :3000"
EOF

# ms-chat deploy (build image + compose up).
# The .env for ms-chat was written above from Vault
# (wistudio/wichat/wichat-ms-chat). It must already contain the production
# Kafka SASL credentials (KAFKA_USERNAME/KAFKA_PASSWORD from
# wistudio/infra/kafka) and the Elasticsearch xpack credentials
# (ELASTICSEARCH_USERNAME/ELASTICSEARCH_PASSWORD from
# wistudio/infra/elasticsearch) plus INTERNAL_GRPC_TOKEN identical to
# ms-user's — Validate fails the container at startup without them. Hosts
# in that Vault entry must use the compose service names (postgres,
# kafka:9092, elasticsearch:9200, ms-user:3001, minio:9000), not localhost.
# NO goose migration runs here: ms-chat's tables live in the shared
# database whose migrations are owned by ms-user and already applied (v58)
# by the ms-user block above — running goose again would be a duplicate.
# ms-user must be healthy first: ms-chat dials it at startup and its
# health probe requires it.
echo "==> Deploy ms-chat (build + up)"
ssh_deploy "bash -s" << EOF
set -euo pipefail
cd "${DEPLOY_PATH}"
SHA=\$(git rev-parse --short HEAD)
IMAGE="wichat/ms-chat:\${SHA}"

echo "==> Build \${IMAGE}"
docker build -f backend/ms-chat/Dockerfile -t "\${IMAGE}" -t wichat/ms-chat:latest backend/

echo "==> Wait for infra (kafka, elasticsearch) healthy"
for svc in kafka elasticsearch; do
  for i in \$(seq 1 60); do
    st=\$(docker inspect --format '{{.State.Health.Status}}' "wichat-\${svc}-1" 2>/dev/null || echo missing)
    [ "\$st" = "healthy" ] && break
    sleep 2
  done
  st=\$(docker inspect --format '{{.State.Health.Status}}' "wichat-\${svc}-1" 2>/dev/null || echo missing)
  [ "\$st" = "healthy" ] || { echo "infra \$svc not healthy: \$st" >&2; exit 1; }
done

echo "==> Wait for ms-user healthy"
for i in \$(seq 1 60); do
  if docker compose -f deploy/compose/ms-user.yml exec -T ms-user /bin/grpc-health-probe -addr=:3001 >/dev/null 2>&1 </dev/null; then
    break
  fi
  sleep 2
done
docker compose -f deploy/compose/ms-user.yml exec -T ms-user /bin/grpc-health-probe -addr=:3001 </dev/null

echo "==> Start ms-chat (rolling swap: new container first, swap after SERVING)"
source deploy/scripts/rolling-swap.sh
rolling_swap deploy/compose/ms-chat.yml ms-chat "MS_CHAT_IMAGE=\$IMAGE" :3002
echo "==> ms-chat healthy on :3002"

# Gateway readyz should improve now that ms-chat answers: it still stays
# degraded (503) until ms-notification deploys, so this stays a warning.
if ! curl -fsS http://127.0.0.1:3000/api/v1/readyz; then
  echo "==> WARNING: api-gateway readyz still degraded (expected until ms-notification deploys)" >&2
fi
EOF

# ms-notification deploy (build image + compose up).
# The .env for ms-notification was written above from Vault
# (wistudio/wichat/wichat-ms-notification). It must already contain the
# production SMTP credentials (SMTP_HOST/SMTP_USER/SMTP_PASSWORD/SMTP_FROM
# from the user's local env) plus INTERNAL_GRPC_TOKEN identical to
# ms-user's — Validate fails the container at startup without them.
# ms-notification is stateless (SMTP only): no database, no migrations,
# and no upstream service it dials at startup, so the only gate is
# ms-user healthy (the gateway readyz check at the end needs all three
# backends up). This is the LAST backend service: once it is up, the
# gateway readyz below is a HARD check — a 503 here fails CD.
echo "==> Deploy ms-notification (build + up)"
ssh_deploy "bash -s" << EOF
set -euo pipefail
cd "${DEPLOY_PATH}"
SHA=\$(git rev-parse --short HEAD)
IMAGE="wichat/ms-notification:\${SHA}"

echo "==> Build \${IMAGE}"
docker build -f backend/ms-notification/Dockerfile -t "\${IMAGE}" -t wichat/ms-notification:latest backend/

echo "==> Wait for ms-user healthy"
for i in \$(seq 1 60); do
  if docker compose -f deploy/compose/ms-user.yml exec -T ms-user /bin/grpc-health-probe -addr=:3001 >/dev/null 2>&1 </dev/null; then
    break
  fi
  sleep 2
done
docker compose -f deploy/compose/ms-user.yml exec -T ms-user /bin/grpc-health-probe -addr=:3001 </dev/null

echo "==> Start ms-notification (rolling swap: new container first, swap after SERVING)"
source deploy/scripts/rolling-swap.sh
rolling_swap deploy/compose/ms-notification.yml ms-notification "MS_NOTIFICATION_IMAGE=\$IMAGE" :3005
echo "==> ms-notification healthy on :3005"

# Gateway readyz must be fully ok now: ms-user, ms-chat, and
# ms-notification all answer. A 503 here fails the deploy (set -e).
# readyz can transiently 503 right after a rolling swap: the gateway
# needs a moment to reconnect to the swapped container (CD #32 and #34
# both failed on a single-shot curl 9ms after the ms-notification
# swap, while readyz was fully ok minutes later). Retry instead of
# failing on the first 503; fail only if it is still 503 after
# 10 attempts (~50s).
for i in \$(seq 1 10); do
  if curl -fsS http://127.0.0.1:3000/api/v1/readyz; then
    echo "==> api-gateway readyz fully ok"
    break
  fi
  if [ "\$i" = "10" ]; then
    echo "api-gateway readyz still not fully ok after 10 attempts" >&2
    exit 1
  fi
  echo "==> readyz not ok yet (attempt \$i/10), retrying in 5s..." >&2
  sleep 5
done
EOF
# frontend deploy (build image with Vault NEXT_PUBLIC_* baked in + compose up).
# The .env.local for frontend was written above from Vault
# (wistudio/wichat/wichat-frontend-web). NEXT_PUBLIC_* are baked at build
# time, so the image MUST be rebuilt from that .env.local on every deploy —
# never reuse a stale image after a value change. Server-only keys
# (KLIPY_APP_KEY, GIPHY_API_KEY, API_GATEWAY_PROXY_TARGET) are runtime-only
# and come from the compose env_file, never as build args.
# api-gateway must be healthy first: the UI calls it, and readyz must stay
# fully ok after the frontend is up.
echo "==> Deploy frontend (build + up)"
ssh_deploy "bash -s" << EOF
set -euo pipefail
cd "${DEPLOY_PATH}"
SHA=\$(git rev-parse --short HEAD)
IMAGE="wichat/frontend:\${SHA}"

echo "==> Build \${IMAGE} (NEXT_PUBLIC_* from Vault .env.local)"
ENV_FILE="frontend/apps/web/.env.local"
env_val() { grep "^\$1=" "\$ENV_FILE" | tail -n 1 | cut -d= -f2-; }
[ -n "\$(env_val NEXT_PUBLIC_API_URL)" ] || { echo "NEXT_PUBLIC_API_URL missing in \$ENV_FILE" >&2; exit 1; }
docker build -f frontend/apps/web/Dockerfile -t "\${IMAGE}" -t wichat/frontend:latest \
  --build-arg "NEXT_PUBLIC_API_URL=\$(env_val NEXT_PUBLIC_API_URL)" \
  --build-arg "NEXT_PUBLIC_REALTIME_WS_URL=\$(env_val NEXT_PUBLIC_REALTIME_WS_URL)" \
  --build-arg "NEXT_PUBLIC_OBJECT_PUBLIC_BASE_URL=\$(env_val NEXT_PUBLIC_OBJECT_PUBLIC_BASE_URL)" \
  frontend/

echo "==> Wait for api-gateway healthy"
for i in \$(seq 1 60); do
  if curl -fsS http://127.0.0.1:3000/api/v1/healthz >/dev/null 2>&1; then
    break
  fi
  sleep 2
done
curl -fsS http://127.0.0.1:3000/api/v1/healthz >/dev/null

echo "==> Start frontend"
FRONTEND_IMAGE="\$IMAGE" docker compose -f deploy/compose/frontend.yml up -d --wait
curl -fsSL http://127.0.0.1:8080/ >/dev/null
echo "==> frontend healthy on :8080"

# Gateway readyz must stay fully ok: the frontend deploy must not break it.
# Same transient-503 race as the check above (gateway reconnecting after
# a swap): retry instead of failing on the first 503.
for i in \$(seq 1 10); do
  if curl -fsS http://127.0.0.1:3000/api/v1/readyz; then
    echo "==> api-gateway readyz still fully ok"
    break
  fi
  if [ "\$i" = "10" ]; then
    echo "api-gateway readyz still not fully ok after 10 attempts" >&2
    exit 1
  fi
  echo "==> readyz not ok yet (attempt \$i/10), retrying in 5s..." >&2
  sleep 5
done
EOF

# Post-deploy image cleanup: remove old app images, keeping the running
# image + one previous deploy per service (rollback). Runs only after the
# whole deploy succeeded — set -e aborts before this on any failure, so a
# failed deploy keeps its old images for rollback. Builder cache is NOT
# pruned here (that would slow the next build); it runs in the weekly /
# manual docker-cleanup.yml workflow instead.
echo "==> Prune old app images (keep running + 1 previous per service)"
ssh_deploy "bash -s" < deploy/scripts/cleanup-images.sh

echo "==> Skip infra compose (managed on host: /home/docker-dir/wichat-infra)"
echo "==> CD production done"

