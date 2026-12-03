#!/usr/bin/env bash
# rolling_swap — zero-downtime swap for internal-only gRPC services.
#
# Sourced inside the CD remote block (from the repo root on wistudio):
#   source deploy/scripts/rolling-swap.sh
#   rolling_swap <compose-file> <service> <VAR=image> <probe-addr>
#
# Example:
#   rolling_swap deploy/compose/ms-user.yml ms-user "MS_USER_IMAGE=wichat/ms-user:abc1234" :3001
#
# The compose file MUST NOT publish a host port for the service: the new
# container runs alongside the old one, so both would need the same host
# port. Internal-only services (ms-user, ms-chat, ms-notification) are
# reached over the Docker network by service name, so no host port is
# needed; health is checked with `docker exec` + grpc-health-probe.
# The api-gateway (:3000) and frontend (:8080) keep their host ports and
# the old stop-then-start deploy — they are the reverse-proxy entry
# points and cannot be swapped this way. Their deploy gap is covered by
# the gateway retry backoff (wi-shared) and the frontend transient-error
# handling instead.
#
# Flow (fail-safe: anything failing before the old container is stopped
# aborts the deploy with the old container still serving):
#   1. Count running containers for the service. Exactly one is the "old"
#      one. Zero means a first deploy: plain `up` + probe. More than one
#      is an unexpected state: abort without touching anything.
#   2. Scale to 2 with --no-recreate: the old container is left alone and
#      exactly one new container is created from the new image. Both
#      containers share the service's network alias, so callers keep
#      working throughout.
#   3. Verify the new container runs the new image, then wait for
#      grpc-health-probe SERVING inside it.
#   4. Stop + remove the old container, scale back to 1 (reconcile no-op).
#
# Runs under `set -euo pipefail` in the CD remote block: a failure before
# step 4 aborts the whole deploy with the old container still serving.
# On a step-3 failure the bad new container is removed again, so the next
# deploy starts from a clean single-container state and can retry; only
# the old (serving) container is ever preserved.
rolling_swap() {
	local compose_file="$1" service="$2" image_var="$3" probe_addr="$4"
	local target_image="${image_var#*=}"
	if [ -z "$target_image" ]; then
		echo "rolling_swap: empty image in '$image_var'" >&2
		return 1
	fi

	# 1. Current containers for the service.
	local old_ids old_count
	old_ids=$(docker compose -f "$compose_file" ps -q "$service")
	if [ -z "$old_ids" ]; then
		old_count=0
	else
		old_count=$(printf '%s\n' "$old_ids" | wc -l)
	fi

	if [ "$old_count" -gt 1 ]; then
		echo "rolling_swap: expected exactly 1 running $service container, found $old_count — aborting" >&2
		return 1
	fi

	if [ "$old_count" -eq 0 ]; then
		# First deploy: nothing to swap, plain up + probe.
		echo "==> rolling_swap: no running $service container (first deploy), plain up"
		env "$image_var" docker compose -f "$compose_file" up -d --wait
		if [ "$probe_addr" = "http" ]; then
			docker compose -f "$compose_file" exec -T "$service" /bin/healthcheck </dev/null
		else
			docker compose -f "$compose_file" exec -T "$service" /bin/grpc-health-probe -addr="$probe_addr" </dev/null
		fi
		return 0
	fi

	local old_id
	old_id=$(printf '%s\n' "$old_ids" | head -n 1)

	# 2. Scale up: --no-recreate leaves the old container alone; exactly
	# one new container is created from the new image.
	echo "==> rolling_swap: starting new $service container ($target_image)"
	env "$image_var" docker compose -f "$compose_file" up -d --scale "$service=2" --no-recreate

	# 3. Identify the new container, verify its image, wait for SERVING.
	local new_id
	new_id=$(docker compose -f "$compose_file" ps -q "$service" | grep -v "^${old_id}$" | head -n 1)
	if [ -z "$new_id" ]; then
		echo "rolling_swap: new $service container did not appear — aborting, old container still serving" >&2
		return 1
	fi
	local new_image
	new_image=$(docker inspect --format '{{.Config.Image}}' "$new_id")
	if [ "$new_image" != "$target_image" ]; then
		echo "rolling_swap: new container runs '$new_image', expected '$target_image' — aborting, old container still serving" >&2
		docker rm -f "$new_id" >/dev/null 2>&1 || true
		return 1
	fi
	echo "==> rolling_swap: waiting for new $service container ($new_id) to serve"
	local i probe_ok=0
	for i in $(seq 1 60); do
		if [ "$probe_addr" = "http" ]; then
			if docker exec "$new_id" /bin/healthcheck </dev/null >/dev/null 2>&1; then
				probe_ok=1
				break
			fi
		else
			if docker exec "$new_id" /bin/grpc-health-probe -addr="$probe_addr" </dev/null >/dev/null 2>&1; then
				probe_ok=1
				break
			fi
		fi
		sleep 2
	done
	if [ "$probe_ok" -ne 1 ]; then
		echo "rolling_swap: new $service container never became SERVING — aborting, old container still serving" >&2
		docker rm -f "$new_id" >/dev/null 2>&1 || true
		return 1
	fi

	# 4. Swap: stop + remove the old container, reconcile scale to 1.
	echo "==> rolling_swap: new container SERVING, stopping old $service container ($old_id)"
	docker stop "$old_id" >/dev/null
	docker rm "$old_id" >/dev/null
	env "$image_var" docker compose -f "$compose_file" up -d --scale "$service=1"
	echo "==> rolling_swap: $service swapped to $target_image"
}
