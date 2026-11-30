# frontend (Next.js web client) — production image.
# Build context is frontend/ (pnpm workspace root) so workspace packages
# (@wichat/contracts, @wichat/api-client, @wichat/i18n) resolve.
# Run from the repo root on wistudio (CD does this):
#   docker build -f frontend/apps/web/Dockerfile -t wichat/frontend:<sha> \
#     --build-arg NEXT_PUBLIC_API_URL=https://wichat.my.id \
#     --build-arg NEXT_PUBLIC_REALTIME_WS_URL=wss://gateway.wichat.my.id/api/v1/realtime \
#     --build-arg NEXT_PUBLIC_OBJECT_PUBLIC_BASE_URL=https://wichat.my.id/files/wichat-public \
#     frontend/
# NEXT_PUBLIC_* are baked at build time — they MUST come from the Vault
# .env.local (see deploy/scripts/cd-production.sh), never from a stale image.
# Server-only keys (KLIPY_APP_KEY, GIPHY_API_KEY, API_GATEWAY_PROXY_TARGET)
# are runtime-only: they come from the compose env_file, never as build args.

# syntax=docker/dockerfile:1
FROM node:26-alpine AS deps
WORKDIR /app
# Node 26 ships without corepack — install pnpm directly instead.
RUN npm install -g pnpm@10.12.2
COPY pnpm-workspace.yaml package.json pnpm-lock.yaml ./
COPY apps/web/package.json apps/web/package.json
COPY packages/api-client/package.json packages/api-client/package.json
COPY packages/contracts/package.json packages/contracts/package.json
COPY packages/i18n/package.json packages/i18n/package.json
# --ignore-scripts: the root `prepare` runs husky (needs .git, absent here);
# Playwright browsers are not needed for the build.
RUN pnpm install --frozen-lockfile --ignore-scripts

FROM node:26-alpine AS builder
WORKDIR /app
# Node 26 ships without corepack — install pnpm directly instead.
RUN npm install -g pnpm@10.12.2
COPY --from=deps /app/node_modules ./node_modules
COPY --from=deps /app/apps/web/node_modules ./apps/web/node_modules
COPY --from=deps /app/packages ./packages
COPY pnpm-workspace.yaml package.json pnpm-lock.yaml ./
COPY apps/web ./apps/web
COPY packages ./packages
# Build-time public env (inlined into client bundles by Next.js).
ARG NEXT_PUBLIC_API_URL=http://127.0.0.1:3000
ARG NEXT_PUBLIC_REALTIME_WS_URL=
ARG NEXT_PUBLIC_OBJECT_PUBLIC_BASE_URL=
ENV NEXT_PUBLIC_API_URL=${NEXT_PUBLIC_API_URL}
ENV NEXT_PUBLIC_REALTIME_WS_URL=${NEXT_PUBLIC_REALTIME_WS_URL}
ENV NEXT_PUBLIC_OBJECT_PUBLIC_BASE_URL=${NEXT_PUBLIC_OBJECT_PUBLIC_BASE_URL}
ENV NODE_ENV=production
RUN pnpm --filter web-client build

FROM node:26-alpine AS runner
WORKDIR /app
ENV NODE_ENV=production
ENV PORT=8080
ENV HOSTNAME=0.0.0.0
RUN addgroup --system --gid 1001 nodejs && adduser --system --uid 1001 nextjs
# --chown: the standalone output must belong to the runtime user.
# Without it the .next directory is root-owned and the nonroot server
# cannot create .next/cache for next/image optimization, failing with
# EACCES on mkdir (plus an unhandledRejection from the image optimizer).
COPY --from=builder --chown=nextjs:nodejs /app/apps/web/.next/standalone ./
COPY --from=builder --chown=nextjs:nodejs /app/apps/web/.next/static ./apps/web/.next/static
COPY --from=builder --chown=nextjs:nodejs /app/apps/web/public ./apps/web/public
USER nextjs
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=5s --start-period=30s --retries=5 \
  CMD wget -q -O /dev/null http://127.0.0.1:8080/favicon.ico || exit 1
CMD ["node", "apps/web/server.js"]
