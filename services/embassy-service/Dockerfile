# Build context: services/ — Go bağımlılıkları agenttale/go-builder base
# imajında pişmiş durumda (services/builders/go-builder.Dockerfile).
# go.mod/go.sum değişince önce base'i yeniden build et (dev/build.sh yapar).
ARG GO_BUILDER=agenttale/go-builder:latest
FROM ${GO_BUILDER} AS builder
WORKDIR /src

# Source — cmd/embassysvc imports aipipeline-service (AI client) and
# mcpbase-service (introspection), so their sources must be present for the
# replace directives to resolve.
COPY shared/ shared/
COPY aipipeline-service/ aipipeline-service/
COPY mcpbase-service/ mcpbase-service/
COPY embassy-service/ embassy-service/

RUN --mount=type=cache,target=/root/.cache/go-build \
    cd embassy-service && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/service ./cmd/embassysvc

FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata && \
    addgroup -S appgroup && adduser -S appuser -G appgroup
WORKDIR /app
COPY --from=builder /out/service .
# ADR-K03 L3/L4: third-party notices, LGPL/GPL texts and the exact source.
ARG SOURCE_COMMIT=unknown
COPY licenses/ /licenses/
RUN printf 'Agent Tale source: https://github.com/furkan-brk/Agent-Tale/tree/%s\n' "$SOURCE_COMMIT" > /licenses/SOURCE
RUN chown appuser:appgroup ./service
USER appuser
EXPOSE 8086
ENV GOMEMLIMIT=204MiB GOGC=50
CMD ["./service"]
