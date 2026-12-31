# Synthetic WMS (F-FND-07) — reads its Postgres as a SELECT-only user.
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN GOWORK=off go mod download
COPY *.go openapi.json ./
RUN CGO_ENABLED=0 GOWORK=off go build -ldflags="-s -w" -o /out/wms-sim .

FROM alpine:3.19
RUN mkdir -p /data && adduser -S -D wms && chown wms /data
COPY --from=build /out/wms-sim /usr/local/bin/wms-sim
USER wms
EXPOSE 8080
HEALTHCHECK --interval=5s --timeout=3s --retries=5 \
  CMD wget -q -O /dev/null http://127.0.0.1:8080/health || exit 1
ENTRYPOINT ["/usr/local/bin/wms-sim"]
