# Build context: services/ — Go bağımlılıkları agenttale/go-builder base
# imajında pişmiş durumda (services/builders/go-builder.Dockerfile).
# go.mod/go.sum değişince önce base'i yeniden build et (dev/build.sh yapar).
ARG GO_BUILDER=agenttale/go-builder:latest
FROM ${GO_BUILDER} AS builder
ENV GOWORK=off
WORKDIR /src

# Source — mcpbase imports embassy-service (MCP client/introspect), which
# in turn imports aipipeline-service; both sources must be present for the
# replace directives to resolve.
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
RUN chown appuser:appgroup ./service
USER appuser
EXPOSE 8090
ENV GOMEMLIMIT=64MiB GOGC=50
CMD ["./service"]
