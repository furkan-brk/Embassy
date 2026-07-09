# Build context: services/ (tüm agenttale modülleri + shared gerekli)
FROM golang:1.25-alpine AS builder
ENV GOWORK=off
WORKDIR /src

# 1. Dependency manifests first (cached layer)
COPY shared/go.mod shared/go.sum shared/
COPY agent-service/go.mod agent-service/go.sum agent-service/
COPY aipipeline-service/go.mod aipipeline-service/go.sum aipipeline-service/
COPY auth-service/go.mod auth-service/go.sum auth-service/
COPY gateway-service/go.mod gateway-service/go.sum gateway-service/
COPY guild-service/go.mod guild-service/go.sum guild-service/
COPY mcpbase-service/go.mod mcpbase-service/go.sum mcpbase-service/
COPY mcpbridge-service/go.mod mcpbridge-service/go.sum mcpbridge-service/
COPY workspace-service/go.mod workspace-service/go.sum workspace-service/
COPY monolith-service/go.mod monolith-service/go.sum monolith-service/
RUN --mount=type=cache,target=/go/pkg/mod \
    cd mcpbridge-service && \
    for attempt in 1 2 3; do \
      if GODEBUG=http2client=0 go mod download; then break; fi; \
      sleep 2; \
    done

# 2. Source — cmd/mcpbridgesvc imports aipipeline-service (AI client) and
# mcpbase-service (introspection), so their sources must be present for the
# replace directives to resolve.
COPY shared/ shared/
COPY aipipeline-service/ aipipeline-service/
COPY mcpbase-service/ mcpbase-service/
COPY mcpbridge-service/ mcpbridge-service/

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd mcpbridge-service && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/service ./cmd/mcpbridgesvc

FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata && \
    addgroup -S appgroup && adduser -S appuser -G appgroup
WORKDIR /app
COPY --from=builder /out/service .
RUN chown appuser:appgroup ./service
USER appuser
EXPOSE 8086
ENV GOMEMLIMIT=204MiB GOGC=50
CMD ["./service"]
