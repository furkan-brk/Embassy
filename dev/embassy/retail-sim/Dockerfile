# Synthetic store data for Embassy node A — Go standard library only.
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY *.go openapi.json ./
RUN CGO_ENABLED=0 GOWORK=off go build -ldflags="-s -w" -o /out/retail-sim .

FROM alpine:3.19
RUN mkdir -p /data && adduser -S -D retail && chown retail /data
COPY --from=build /out/retail-sim /usr/local/bin/retail-sim
USER retail
EXPOSE 8080
HEALTHCHECK --interval=5s --timeout=3s --retries=5 \
  CMD wget -q -O /dev/null http://127.0.0.1:8080/health || exit 1
ENTRYPOINT ["/usr/local/bin/retail-sim"]
