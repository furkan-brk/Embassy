# Build context: services/ — Go bağımlılıkları agenttale/go-builder base
# imajında pişmiş durumda (services/builders/go-builder.Dockerfile).
# go.mod/go.sum değişince önce base'i yeniden build et (dev/build.sh yapar).
ARG GO_BUILDER=agenttale/go-builder:latest
FROM ${GO_BUILDER} AS builder
ENV GOWORK=off
WORKDIR /src

# Source — mcpbase imports embassy-service (MCP client/introspect), which
# in turn imports aipipeline-service; sibling go.mod files must also be
# present when building directly from golang:1.25-alpine without go-builder.
COPY agent-service/go.mod agent-service/go.sum agent-service/
COPY assistant-service/go.mod assistant-service/go.sum assistant-service/
COPY auth-service/go.mod auth-service/go.sum auth-service/
COPY core-service/go.mod core-service/go.sum core-service/
COPY guild-service/go.mod guild-service/go.sum guild-service/
COPY lore-service/go.mod lore-service/go.sum lore-service/
COPY workspace-service/go.mod workspace-service/go.sum workspace-service/
COPY shared/ shared/
COPY aipipeline-service/ aipipeline-service/
COPY embassy-service/ embassy-service/
COPY mcpbase-service/ mcpbase-service/

RUN --mount=type=cache,target=/root/.cache/go-build \
    cd mcpbase-service && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/service ./cmd/mcpbase

FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata curl && \
    addgroup -S appgroup && adduser -S appuser -G appgroup
WORKDIR /app
COPY --from=builder /out/service .
# ADR-K03 L3/L4: third-party notices, LGPL/GPL texts and the exact source.
ARG SOURCE_COMMIT=unknown
COPY licenses/ /licenses/
RUN printf 'Agent Tale source: https://github.com/furkan-brk/Agent-Tale/tree/%s\n' "$SOURCE_COMMIT" > /licenses/SOURCE
# The node opens its keyring under STATE_DIR at start (F-STO-05): both the
# default (./mcpbase-state under /app) and the compose volume (/data) must be
# writable by appuser. A fresh named volume copies /data's ownership.
RUN mkdir -p /app/mcpbase-state /data && chown -R appuser:appgroup /app /data
# Note: To embed the compiled Embassy Flutter Web UI directly into the image
# (/app/web, served at "/" on :8443 with strict CSP — F-UI-19), build from the
# repository root with dev/embassy/Dockerfile.node, or mount a pre-built bundle
# at /app/web (or EMBASSY_WEB_DIR).
USER appuser
EXPOSE 8090 8443 9443 8098
ENV GOMEMLIMIT=64MiB GOGC=50
CMD ["./service"]
