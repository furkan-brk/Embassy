#!/usr/bin/env bash
# Smoke-test the two-node Embassy demo (F-FND-08). Assumes
#   docker compose -f dev/deployment/out-embassy/compose.generated.yaml up -d --wait
# already succeeded. Checks node A and node B /health over TLS (dev CA,
# dev/embassy/certs) on their published ports, the WMS sim /health inside its
# network, and that node B imported tools from the WMS spec.
#
# Usage: dev/deployment/verify/embassy_smoke.sh [COMPOSE_FILE]
set -euo pipefail

COMPOSE="${1:-dev/deployment/out-embassy/compose.generated.yaml}"
CA="${EMBASSY_CA:-dev/embassy/certs/ca.pem}"
A_PORT="${EMBASSY_A_PORT:-8091}"
B_PORT="${EMBASSY_B_PORT:-8090}"
fail=0

# health NODE PORT — sets BODY; verifies the server certificate against the
# dev CA under the node's own name (--ssl-no-revoke: Windows schannel
# cannot check a dev CA's revocation; other curl builds ignore it).
health() {
	if BODY="$(curl -fsS --max-time 10 --ssl-no-revoke --cacert "$CA" --resolve "embassy-$1:$2:127.0.0.1" "https://embassy-$1:$2/health" 2>&1)"; then
		echo "  ok   $1 /health $BODY"
	else
		echo "  FAIL $1 /health: $BODY"
		fail=1
	fi
}

echo "== embassy two-node smoke"
BODY=""
health node-a "$A_PORT"
health node-b "$B_PORT"
if [[ "${EMBASSY_AGREEMENT_RUNNER:-true}" == true ]] && ! grep -q '"runner":{' <<<"$BODY"; then
	echo "  FAIL node-b report runner is missing from /health"
	fail=1
fi
if ! printf '%s' "$BODY" | grep -qE '"tools":[1-9]'; then
	echo "  FAIL node-b imported no tools from the WMS spec"
	fail=1
fi
if docker compose -f "$COMPOSE" exec -T wms-sim wget -q -O - http://127.0.0.1:8080/health >/dev/null; then
	echo "  ok   wms-sim /health"
else
	echo "  FAIL wms-sim /health"
	fail=1
fi
exit $fail
