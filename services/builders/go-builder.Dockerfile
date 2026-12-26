# Go builder base image (modular): golang SDK + ALL module dependencies
# baked into the image so service builds never re-download Go packages.
#
# Build context: services/
#   docker build -t agenttale/go-builder:latest -f builders/go-builder.Dockerfile .
# (Servis imajlarından önce derlenir: task images:base.)
#
# The module cache is baked into IMAGE LAYERS (not a cache mount) — the image
# only rebuilds when a go.mod/go.sum below changes. Service Dockerfiles must NOT
# mount a cache over /go/pkg/mod or the baked modules get shadowed.
FROM golang:1.25-alpine
ENV GOWORK=off
RUN apk --no-cache add git ca-certificates
WORKDIR /src

# Dependency manifests of every module (same list as the service Dockerfiles)
COPY shared/go.mod shared/go.sum shared/
COPY mcpbase-service/go.mod mcpbase-service/go.sum mcpbase-service/
COPY embassy-service/go.mod embassy-service/go.sum embassy-service/

# Download the dependency graph of every build-root module (each service image
# builds from its own module; later passes mostly hit the shared GOMODCACHE).
RUN set -e; \
    for m in shared mcpbase-service embassy-service; do \
      cd /src/$m; \
      for attempt in 1 2 3; do \
        if GODEBUG=http2client=0 go mod download; then break; fi; \
        sleep 2; \
      done; \
    done
