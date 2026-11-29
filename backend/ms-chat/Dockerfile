# ms-chat — production image.
# Build context MUST be backend/ (this module + wi-shared via the replace
# directive in go.mod):
#   docker build -f backend/ms-chat/Dockerfile backend/
# or from backend/ms-chat: make docker-build
# Runtime env comes from env_file at deploy time (Vault via CD), never baked
# into the image. The image is production-only: ENV=production and
# GRPC_BIND=0.0.0.0 are set here; local dev uses `make run` / `make dev`.
# Migrations are NOT run by this service: ms-chat's tables live in the
# shared database whose goose migrations are owned by ms-user
# (backend/ms-user/internal/migrations) and already applied by the ms-user
# CD block — do not run goose for ms-chat.

# ---- build ----
FROM golang:1.27-bookworm AS build
WORKDIR /src

# Layer cache: module files first.
COPY ms-chat/go.mod ms-chat/go.sum ./ms-chat/
COPY wi-shared/go.mod wi-shared/go.sum ./wi-shared/
RUN cd ms-chat && go mod download

COPY ms-chat/ ./ms-chat/
COPY wi-shared/ ./wi-shared/

RUN cd ms-chat && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/ms-chat ./cmd

# grpc_health_probe for HEALTHCHECK (standard grpc health service, served
# by the health probe in internal/server/server_grpc.go). Built with
# CGO_ENABLED=0 (the ms-user PR #43 lesson: a dynamically linked probe is
# missing from distroless at runtime).
RUN CGO_ENABLED=0 GOBIN=/out go install github.com/grpc-ecosystem/grpc-health-probe@v0.4.63

# ---- runtime ----
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/ms-chat /bin/ms-chat
COPY --from=build /out/grpc-health-probe /bin/grpc-health-probe

ENV ENV=production
ENV GRPC_BIND=0.0.0.0
ENV PORT=3002

USER nonroot
EXPOSE 3002

HEALTHCHECK --interval=10s --timeout=3s --start-period=30s --retries=3 \
  CMD ["/bin/grpc-health-probe", "-addr=:3002"]

ENTRYPOINT ["/bin/ms-chat"]
