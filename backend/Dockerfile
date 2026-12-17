# syntax=docker/dockerfile:1

# Keep in step with .tool-versions (`make lint-docker` checks it).
ARG GO_VERSION=1.27.5

# Build on the host's platform and cross-compile, so an amd64 image builds
# natively on an arm64 machine (and the other way round) without emulation.
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=local

# Dependencies first: this layer is reused until go.mod or go.sum change.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
ARG TARGETOS TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# Runtime: a static binary on distroless (no shell, no package manager),
# running as the image's unprivileged "nonroot" user.
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/api /api
USER nonroot:nonroot
EXPOSE 8080
# No shell or curl here, so the binary probes itself (see cmd/api).
HEALTHCHECK --interval=5s --timeout=3s --start-period=5s --start-interval=1s \
    CMD ["/api", "healthcheck"]
ENTRYPOINT ["/api"]
