# Build context: services/ — the embassy-jobs-tq worker (E9 #17): job
# workflows, outbox relay, internal jobs API (:8097) and the public signed blob
# endpoint (:8098). Holds the X25519 keyring (EMBASSY_KEY_ENCRYPTION_KEY), NOT
# the wallet key — that stays in chainworker. Same base/layout as Dockerfile;
# the sibling modules are copied only so embassy-service's replace directives resolve.
ARG GO_BUILDER=agenttale/go-builder:latest
FROM ${GO_BUILDER} AS builder
WORKDIR /src

COPY shared/ shared/
COPY aipipeline-service/ aipipeline-service/
COPY mcpbase-service/ mcpbase-service/
COPY embassy-service/ embassy-service/

RUN --mount=type=cache,target=/root/.cache/go-build \
    cd embassy-service && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/service ./cmd/embassyjobs

FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata && \
    addgroup -S appgroup && adduser -S appuser -G appgroup && \
    mkdir -p /data/embassy-blobs && chown appuser:appgroup /data/embassy-blobs
WORKDIR /app
COPY --from=builder /out/service .
# ADR-K03 L3/L4: third-party notices, LGPL/GPL texts and the exact source.
ARG SOURCE_COMMIT=unknown
COPY licenses/ /licenses/
RUN printf 'Agent Tale source: https://github.com/furkan-brk/Agent-Tale/tree/%s\n' "$SOURCE_COMMIT" > /licenses/SOURCE
RUN chown appuser:appgroup ./service
USER appuser
EXPOSE 8097 8098
ENV GOMEMLIMIT=128MiB GOGC=50
CMD ["./service"]
