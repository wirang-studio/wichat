#!/usr/bin/env bash
# Prune old WiChat app images on the production host.
#
# Keeps, per service: the image the running container uses + the one previous
# deploy (rollback). Everything older is removed. Dangling images are pruned
# too. Builder cache is only pruned with --prune-builder, aged >7 days —
# that runs in the weekly/manual docker-cleanup.yml workflow, never in CD
# (pruning it every deploy would slow the next build down).
#
# Runs ON wistudio (docker commands directly). Invoked from the runner via:
#   ssh wistudio "bash -s" [--report] [--prune-builder] < deploy/scripts/cleanup-images.sh
# The script itself is fed via stdin, so NO command in here may consume
# stdin (no `read`, no bare `docker compose exec`, no xargs). All input
# comes from explicit pipes / command substitution.
set -euo pipefail

PRUNE_BUILDER=0
REPORT=0
for arg in "$@"; do
  case "$arg" in
    --prune-builder) PRUNE_BUILDER=1 ;;
    --report) REPORT=1 ;;
    *) echo "unknown arg: $arg" >&2; exit 1 ;;
  esac
done

SERVICES="ms-user api-gateway ms-chat ms-notification frontend"

# Image IDs referenced by ANY container (running or stopped) — never delete.
all_containers="$(docker ps -aq || true)"
if [ -n "$all_containers" ]; then
  # shellcheck disable=SC2086
  in_use="$(docker inspect --format '{{.Image}}' $all_containers 2>/dev/null | sort -u)"
else
  in_use=""
fi

is_in_use() { # $1 = image id (sha256:...)
  [ -n "$in_use" ] && printf '%s\n' "$in_use" | grep -qx "$1"
}

before_images="$(docker images -q | sort -u | wc -l)"
before_avail="$(df --output=avail -B1 / | tail -n 1)"
if [ "$REPORT" = 1 ]; then
  echo "==> Images before:"
  docker images
  echo "==> Disk before:"
  df -h /
  docker system df
fi

removed=0
for svc in $SERVICES; do
  repo="wichat/${svc}"
  # Unique image IDs, newest first (CreatedAt sorts lexicographically).
  mapfile -t ids < <(docker images --format '{{.CreatedAt}} {{.ID}}' "$repo" 2>/dev/null | sort -r | awk '{print $NF}' | awk '!seen[$0]++')
  [ "${#ids[@]}" -eq 0 ] && continue

  # Keep: the newest image a container references (the running one); if no
  # container references this repo, keep the newest image instead.
  keep=""
  for id in "${ids[@]}"; do
    if is_in_use "$id"; then keep="$id"; break; fi
  done
  [ -z "$keep" ] && keep="${ids[0]}"

  # Keep one more: the newest image after the kept one (previous deploy).
  keep_prev=""
  after_keep=0
  for id in "${ids[@]}"; do
    if [ "$after_keep" = 1 ]; then keep_prev="$id"; break; fi
    [ "$id" = "$keep" ] && after_keep=1
  done

  for id in "${ids[@]}"; do
    [ "$id" = "$keep" ] && continue
    [ -n "$keep_prev" ] && [ "$id" = "$keep_prev" ] && continue
    if is_in_use "$id"; then
      echo "  ${repo}: keep ${id:0:19} (referenced by a container)"
      continue
    fi
    echo "  ${repo}: remove ${id:0:19}"
    if docker rmi "$id" >/dev/null 2>&1; then
      removed=$((removed + 1))
    else
      echo "  ${repo}: could not remove ${id:0:19} (skipped)"
    fi
  done
  if [ -n "$keep_prev" ]; then
    echo "  ${repo}: kept ${keep:0:19} (running) + ${keep_prev:0:19} (previous)"
  else
    echo "  ${repo}: kept ${keep:0:19} (running, only image)"
  fi
done

echo "==> Prune dangling images"
docker image prune -f

if [ "$PRUNE_BUILDER" = 1 ]; then
  echo "==> Prune builder cache older than 7 days"
  docker builder prune -f --filter until=168h
fi

after_images="$(docker images -q | sort -u | wc -l)"
after_avail="$(df --output=avail -B1 / | tail -n 1)"
if [ "$REPORT" = 1 ]; then
  echo "==> Images after:"
  docker images
  echo "==> Disk after:"
  df -h /
  docker system df
fi
echo "==> Cleanup done: removed ${removed} old image(s); images ${before_images} -> ${after_images}; disk free +$(( (after_avail - before_avail) / 1024 / 1024 )) MiB"
echo "==> Kept per service: running image + 1 previous deploy (rollback)"
