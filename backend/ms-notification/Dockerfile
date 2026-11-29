# ms-notification — production image.
# Build context MUST be backend/ (this module + wi-shared via the replace
# directive in go.mod):
#   docker build -f backend/ms-notification/Dockerfile backend/
# or from backend/ms-notification: make docker-build
# Runtime env comes from env_file at deploy time (Vault via CD), never baked
# into the image. The image is production-only: ENV=production and
# GRPC_BIND=0.0.0.0 are set here; local dev uses `make run` / `make dev`.
# ms-notification is stateless (SMTP only): it has no database and no
# migrations — nothing to migrate at deploy time.

# ---- build ----
FROM golang:1.27-bookworm AS build
WORKDIR /src

# Layer cache: module files first.
COPY ms-notification/go.mod ms-notification/go.sum ./ms-notification/
COPY wi-shared/go.mod wi-shared/go.sum ./wi-shared/
RUN cd ms-notification && go mod download

COPY ms-notification/ ./ms-notification/
COPY wi-shared/ ./wi-shared/

RUN cd ms-notification && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/ms-notification ./cmd

# grpc_health_probe for HEALTHCHECK (standard grpc health service, served
# by the health probe in internal/server/server_grpc.go). Built with
# CGO_ENABLED=0 (the ms-user PR #43 lesson: a dynamically linked probe is
# missing from distroless at runtime).
RUN CGO_ENABLED=0 GOBIN=/out go install github.com/grpc-ecosystem/grpc-health-probe@v0.4.63

# ---- runtime ----
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/ms-notification /bin/ms-notification
COPY --from=build /out/grpc-health-probe /bin/grpc-health-probe

ENV ENV=production
ENV GRPC_BIND=0.0.0.0
ENV PORT=3005

USER nonroot
EXPOSE 3005

HEALTHCHECK --interval=10s --timeout=3s --start-period=30s --retries=3 \
  CMD ["/bin/grpc-health-probe", "-addr=:3005"]

ENTRYPOINT ["/bin/ms-notification"]
