# ms-user — production image.
# Build context MUST be backend/ (this module + wi-shared via the replace
# directive in go.mod):
#   docker build -f backend/ms-user/Dockerfile backend/
# or from backend/ms-user: make docker-build
# Runtime env comes from env_file at deploy time (Vault via CD), never baked
# into the image. The image is production-only: ENV=production and
# GRPC_BIND=0.0.0.0 are set here; local dev uses `make run` / `make dev`.
# Migrations are NOT run on startup; run the goose binary in a one-off
# container before starting the service (see deploy/scripts/cd-production.sh).

# ---- build ----
FROM golang:1.27-bookworm AS build
WORKDIR /src

# Layer cache: module files first.
COPY ms-user/go.mod ms-user/go.sum ./ms-user/
COPY wi-shared/go.mod wi-shared/go.sum ./wi-shared/
RUN cd ms-user && go mod download

COPY ms-user/ ./ms-user/
COPY wi-shared/ ./wi-shared/

RUN cd ms-user && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/ms-user ./cmd

# goose for the manual migration job (one-off container, not on startup).
RUN cd ms-user && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/goose github.com/pressly/goose/v3/cmd/goose

# grpc_health_probe for HEALTHCHECK (standard grpc health service).
RUN CGO_ENABLED=0 GOBIN=/out go install github.com/grpc-ecosystem/grpc-health-probe@v0.4.63

# ---- runtime ----
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/ms-user /bin/ms-user
COPY --from=build /out/goose /usr/local/bin/goose
COPY --from=build /out/grpc-health-probe /bin/grpc-health-probe
COPY ms-user/internal/migrations /migrations

ENV ENV=production
ENV GRPC_BIND=0.0.0.0
ENV PORT=3001

USER nonroot
EXPOSE 3001

HEALTHCHECK --interval=10s --timeout=3s --start-period=30s --retries=3 \
  CMD ["/bin/grpc-health-probe", "-addr=:3001"]

ENTRYPOINT ["/bin/ms-user"]
