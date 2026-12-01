#!/usr/bin/env bash
# F-MCP-06 acceptance (NFR-I4 / NFR-E1): the reference MCP client — the
# official MCP Inspector, CLI mode — connects to the node's /mcp, lists the
# tools and calls one. Also checks: protocol revision 2025-06-18 is
# negotiated, ping answers, and a request without the bearer token is 401.
#
# Self-contained: builds the WMS simulator and the node binary into a temp
# directory, starts both on loopback ports, runs the checks, stops them.
#
#   dev/embassy/verify/mcp_inspector.sh            # from the repo root
#   INSPECTOR_VERSION=2.17.0 KEEP_LOGS=1 dev/embassy/verify/mcp_inspector.sh
#
# Needs: go, node/npx (the Inspector is fetched with npx), curl.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd)"
INSPECTOR_VERSION="${INSPECTOR_VERSION:-2.17.0}"
WMS_PORT="${WMS_PORT:-18080}"
NODE_PORT="${NODE_PORT:-18090}"
TOKEN="inspector-$RANDOM-$RANDOM"
WORK="$(mktemp -d)"
EXE=""
case "$(uname -s)" in MINGW*|MSYS*|CYGWIN*) EXE=".exe" ;; esac

pids=()
cleanup() {
  for p in "${pids[@]:-}"; do [ -n "$p" ] && kill "$p" 2>/dev/null || true; done
  if [ -z "${KEEP_LOGS:-}" ]; then rm -rf "$WORK"; else echo "logs kept in $WORK"; fi
}
trap cleanup EXIT

fail() { echo "FAIL: $*" >&2; [ -f "$WORK/node.log" ] && tail -n 30 "$WORK/node.log" >&2; exit 1; }
pass() { echo "PASS: $*"; }

echo "== build"
(cd "$ROOT/dev/embassy/wms-sim" && go build -o "$WORK/wms-sim$EXE" .)
(cd "$ROOT/services/mcpbase-service" && go build -o "$WORK/mcpbase$EXE" ./cmd/mcpbase)

echo "== start wms-sim :$WMS_PORT and node :$NODE_PORT"
"$WORK/wms-sim$EXE" -addr "127.0.0.1:$WMS_PORT" >"$WORK/wms.log" 2>&1 &
pids+=($!)
STATE_DIR="$WORK/state" UPSTREAM_BASE_URL="http://127.0.0.1:$WMS_PORT" PORT="$NODE_PORT" \
  EMBASSY_LISTEN_MCP="127.0.0.1:$NODE_PORT" MCP_TOKEN="$TOKEN" PROJECT_NAME="inspector-check" \
  "$WORK/mcpbase$EXE" >"$WORK/node.log" 2>&1 &
pids+=($!)

URL="http://127.0.0.1:$NODE_PORT/mcp"
for _ in $(seq 1 60); do
  curl -fs "http://127.0.0.1:$NODE_PORT/health" >/dev/null 2>&1 && break
  sleep 0.5
done
curl -fs "http://127.0.0.1:$NODE_PORT/health" >/dev/null || fail "node did not become healthy"

echo "== bearer token is required"
code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$URL" -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","id":1,"method":"ping"}')
[ "$code" = "401" ] || fail "request without token answered $code, want 401"
pass "no token -> 401"

echo "== initialize negotiates 2025-06-18"
init=$(curl -s -X POST "$URL" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' -H 'MCP-Protocol-Version: 2025-06-18' \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"curl","version":"1"}}}')
echo "$init" | grep -q '"protocolVersion":"2025-06-18"' || fail "initialize: $init"
pass "initialize -> protocolVersion 2025-06-18"

inspect() {
  npx -y "@modelcontextprotocol/inspector@$INSPECTOR_VERSION" --cli "$URL" --transport http \
    --header "Authorization: Bearer $TOKEN" "$@"
}

echo "== MCP Inspector $INSPECTOR_VERSION: tools/list"
list=$(inspect --method tools/list) || fail "inspector tools/list: $list"
echo "$list" | grep -q '"get_stock"' || fail "tools/list has no get_stock: $list"
echo "$list" | grep -q '"list_consignees"' && fail "Confidential tool list_consignees is listed"
pass "tools/list (get_stock listed, Confidential tool hidden)"

echo "== MCP Inspector: tools/call get_stock"
call=$(inspect --method tools/call --tool-name get_stock --tool-arg sku=SKU-101) || fail "inspector tools/call: $call"
echo "$call" | grep -q 'SKU-101' || fail "tools/call result: $call"
echo "$call" | grep -q '"isError": *true' && fail "tools/call returned an error: $call"
pass "tools/call get_stock"

echo "== ping"
ping=$(curl -s -X POST "$URL" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -H 'Accept: application/json, text/event-stream' -H 'MCP-Protocol-Version: 2025-06-18' \
  -d '{"jsonrpc":"2.0","id":2,"method":"ping"}')
echo "$ping" | grep -q '"result"' || fail "ping: $ping"
pass "ping"

echo "ALL PASS — MCP Inspector $INSPECTOR_VERSION against the Embassy node /mcp"
