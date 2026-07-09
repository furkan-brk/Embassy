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
RUN cd mcpbridge-service && \
    for attempt in 1 2 3 4 5; do \
    if go mod download; then \
    break; \
    fi; \
    if [ "$attempt" -eq 5 ]; then \
    exit 1; \
    fi; \
    echo "go mod download failed, retrying ($attempt/5)..."; \
    sleep $((attempt * 5)); \
    done

# 2. Source
COPY shared/ shared/
COPY agent-service/ agent-service/
COPY aipipeline-service/ aipipeline-service/
COPY auth-service/ auth-service/
COPY gateway-service/ gateway-service/
COPY guild-service/ guild-service/
COPY mcpbase-service/ mcpbase-service/
COPY mcpbridge-service/ mcpbridge-service/
COPY workspace-service/ workspace-service/
COPY monolith-service/ monolith-service/

RUN cd mcpbridge-service && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/service ./cmd/mcpbridgesvc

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
