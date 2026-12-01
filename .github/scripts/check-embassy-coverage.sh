#!/usr/bin/env bash
# Coverage floor for the core Embassy packages (F-FND-06, NFR-S4): each one
# must stay at or above FLOOR percent. A package below the floor fails the
# build — raise its tests, do not lower the floor.
set -euo pipefail
FLOOR="${EMBASSY_COVERAGE_FLOOR:-70}"
root="$(git rev-parse --show-toplevel)"

# module directory : package
PACKAGES=(
  "services/shared:./pkg/canon/"
  "services/shared:./pkg/cryptox/"
  "services/shared:./pkg/elog/"
  "services/shared:./pkg/netguard/"
  "services/shared:./pkg/embassydb/"
  "services/shared:./pkg/atomicfs/"
  "services/shared:./pkg/keyring/"
  "services/shared:./pkg/eip712/"
  "services/shared:./pkg/chain/"
  "services/shared:./pkg/chaintq/"
  "services/shared:./pkg/egress/"
  "services/shared:./pkg/embassycrypto/"
  "services/shared:./pkg/embassyfed/"
  "services/shared:./pkg/embassyblob/"
  "services/embassy-service:./embassyjobs/"
  "services/mcpbase-service:./gateway/"
  "services/mcpbase-service:./embassy/"
  "services/mcpbase-service:./toolgate/"
  "dev/embassy/wms-sim:./"
)

fail=0
for entry in "${PACKAGES[@]}"; do
  mod="${entry%%:*}"; pkg="${entry#*:}"
  out="$(cd "$root/$mod" && go test -count=1 -cover "$pkg" 2>&1)" || { echo "$out"; echo "FAIL: tests in $mod $pkg"; fail=1; continue; }
  pct="$(echo "$out" | grep -oE 'coverage: [0-9.]+%' | grep -oE '[0-9.]+' | head -1)"
  if [[ -z "$pct" ]]; then
    echo "FAIL: no coverage figure for $mod $pkg"; fail=1; continue
  fi
  if awk -v p="$pct" -v f="$FLOOR" 'BEGIN { exit !(p + 0 < f + 0) }'; then
    echo "FAIL: $mod $pkg coverage $pct% < $FLOOR%"
    fail=1
  else
    echo "ok   $mod $pkg $pct%"
  fi
done
exit $fail
