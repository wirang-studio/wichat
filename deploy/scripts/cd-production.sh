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

echo "==> Skip infra compose (managed on host: /home/docker-dir/wichat-infra)"
echo "==> CD production done"
