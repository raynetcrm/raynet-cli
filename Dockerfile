# Copyright 2026-present RAYNET s.r.o.
# SPDX-License-Identifier: MIT

# Cross-compiles natively via buildx's TARGETOS/TARGETARCH build args, so a
# single `docker buildx build --platform linux/amd64,linux/arm64` produces
# both architectures without needing pre-built binaries as input.
# Go itself is installed by mise from .mise.toml, the same pin local dev and
# CI use, so there's no separate golang base-image version to keep in sync.
FROM debian:13-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0 AS builder
COPY --from=ghcr.io/jdx/mise:2026.10.18@sha256:fc31de7b93d195613deb600d42c65a164b0205716ade38132aadeabac3838248 /usr/local/bin/mise /usr/local/bin/mise
RUN set -eux; \
    apt-get update; \
    apt-get -y --no-install-recommends install ca-certificates git; \
    rm -rf /var/lib/apt/lists/*
ENV MISE_DATA_DIR="/mise"
ENV MISE_CACHE_DIR="/mise/cache"
ENV PATH="/mise/shims:$PATH"
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
WORKDIR /src
COPY .mise.toml ./
RUN set -eux; mise trust; mise install go
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -ldflags "-X github.com/raynetcrm/raynet-cli/internal/version.Version=$VERSION" \
    -o /out/raynet ./cmd/raynet

FROM alpine:3.24@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf
# ca-certificates for HTTPS to the RAYNET CRM API; jq so --jq/the default
# terminal syntax-highlighting path works out of the box in the container too.
RUN apk add --no-cache ca-certificates jq
COPY --from=builder /out/raynet /usr/local/bin/raynet
ENTRYPOINT ["/usr/local/bin/raynet"]
