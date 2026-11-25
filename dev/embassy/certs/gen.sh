#!/usr/bin/env bash
# Generate the dev CA and node certificates for the embassy-two-node demo (task demo:up)
# (F-FND-08). Re-running keeps the CA and re-issues the node certificates.
# Development only: the CA key is stored next to the certificates.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
cd "$here/../../../services/mcpbase-service"
go run ./cmd/embassy-devca -out "$here" -nodes "${EMBASSY_DEVCA_NODES:-node-a,node-b}" "$@"
