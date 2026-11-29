# api-gateway — production image.
# Build context MUST be backend/ (this module + wi-shared via the replace
# directive in go.mod, plus ms-user/pkg/constants imported by one handler):
#   docker build -f backend/api-gateway/Dockerfile backend/
# or from backend/api-gateway: make docker-build
# Runtime env comes from env_file at deploy time (Vault via CD), never baked
# into the image. The image is production-only: ENV=production is set here;
# local dev uses `make run` / `make dev`.
#
# Health: the gateway is plain HTTP (no gRPC server), so the probe is the
# tiny cmd/healthcheck binary (GET /api/v1/healthz) instead of
# grpc-health-probe, which ms-user uses. Built with CGO_ENABLED=0 (the
# ms-user PR #43 lesson: a dynamically linked probe is missing from
# distroless at runtime).

# ---- build ----
FROM golang:1.26-bookworm AS build
WORKDIR /src

# Layer cache: module files first.
COPY api-gateway/go.mod api-gateway/go.sum ./api-gateway/
COPY wi-shared/go.mod wi-shared/go.sum ./wi-shared/
COPY ms-user/go.mod ms-user/go.sum ./ms-user/
RUN cd api-gateway && go mod download

COPY api-gateway/ ./api-gateway/
COPY wi-shared/ ./wi-shared/
COPY ms-user/ ./ms-user/

RUN cd api-gateway && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api-gateway ./cmd

# healthcheck probe for HEALTHCHECK (GET /api/v1/healthz).
RUN cd api-gateway && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/healthcheck ./cmd/healthcheck

# ---- runtime ----
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/api-gateway /bin/api-gateway
COPY --from=build /out/healthcheck /bin/healthcheck

ENV ENV=production
ENV PORT=3000

USER nonroot
EXPOSE 3000

HEALTHCHECK --interval=10s --timeout=3s --start-period=30s --retries=3 \
  CMD ["/bin/healthcheck"]

ENTRYPOINT ["/bin/api-gateway"]
