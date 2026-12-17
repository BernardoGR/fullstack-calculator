# syntax=docker/dockerfile:1

# Keep in step with .tool-versions (`make lint-docker` checks it).
ARG NODE_VERSION=24.24.0

# The bundle is static files, so build on the host's platform (no emulation
# when targeting another architecture).
FROM --platform=$BUILDPLATFORM node:${NODE_VERSION}-alpine AS build
WORKDIR /app
ENV NPM_CONFIG_UPDATE_NOTIFIER=false

# Dependencies first: this layer is reused until the manifests change.
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund

COPY . .
# Type-checks (tsc -b), then bundles into dist/.
RUN npm run build

# Runtime: official NGINX image that runs as an unprivileged user on 8080.
FROM nginxinc/nginx-unprivileged:1.30-alpine-slim
COPY nginx/default.conf /etc/nginx/conf.d/default.conf
COPY nginx/security-headers.conf /etc/nginx/snippets/security-headers.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 8080
HEALTHCHECK --interval=5s --timeout=3s --start-period=5s --start-interval=1s \
    CMD wget -q --spider http://127.0.0.1:8080/ || exit 1
