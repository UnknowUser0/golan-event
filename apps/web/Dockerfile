# Build from the repo root (npm workspaces need packages/ui):
#   docker build -f apps/web/Dockerfile -t golan/web:dev .
FROM node:22.23.5-alpine AS build
WORKDIR /src
COPY package.json package-lock.json ./
COPY apps/web/package.json apps/web/
COPY packages/ui/package.json packages/ui/
RUN --mount=type=cache,target=/root/.npm npm ci --workspace apps/web --include-workspace-root
COPY packages/ui packages/ui
COPY apps/web apps/web
# Env is read and validated again when the server starts ($app/env/private,
# static: false), so nothing is baked in. SvelteKit also runs the validators
# while analysing routes at build time; these throwaway values exist only for
# that step and never reach the runtime image.
RUN WEB_ORIGIN=build API_URL=build LOGTO_ENDPOINT=build LOGTO_APP_ID=build \
    LOGTO_APP_SECRET=build LOGTO_API_RESOURCE=build LOGTO_COOKIE_ENCRYPTION_KEY=build-time-placeholder-not-used-at-runtime \
    TURNSTILE_SITE_KEY=build CENTRIFUGO_PUBLIC_URL=build \
    npm run build --workspace apps/web && npm prune --omit=dev --workspace apps/web

FROM node:22.23.5-alpine
WORKDIR /app
ENV NODE_ENV=production PORT=3000
COPY --from=build /src/node_modules node_modules
COPY --from=build /src/apps/web/build build
COPY --from=build /src/apps/web/package.json .
USER node
EXPOSE 3000
HEALTHCHECK --interval=10s --timeout=3s CMD wget -qO- http://127.0.0.1:3000/healthz >/dev/null || exit 1
CMD ["node", "build"]
