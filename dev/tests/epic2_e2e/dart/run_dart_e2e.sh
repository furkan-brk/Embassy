#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../../../.." && pwd)"

FLUTTER_BIN="${FLUTTER_BIN:-$(command -v flutter || true)}"
if [[ -z "$FLUTTER_BIN" && -x "/c/flutter/bin/flutter.bat" ]]; then
  FLUTTER_BIN="/c/flutter/bin/flutter.bat"
fi
DART_BIN="${DART_BIN:-$(command -v dart || true)}"
if [[ -z "$DART_BIN" && -x "/c/flutter/bin/dart.bat" ]]; then
  DART_BIN="/c/flutter/bin/dart.bat"
fi

[[ -n "$FLUTTER_BIN" ]] || { echo "flutter not found" >&2; exit 1; }
[[ -n "$DART_BIN" ]] || { echo "dart not found" >&2; exit 1; }

PKG_DIR="$REPO_ROOT/apps/packages/agent_tale_core"
echo "=== [Dart] Running flutter test test/embassy_eip712_test.dart ==="
(cd "$PKG_DIR" && "$FLUTTER_BIN" test test/embassy_eip712_test.dart)

echo "=== [Dart] Running cross_check.dart (13 vectors + tamper + live-chain digests) ==="
(cd "$REPO_ROOT" && "$DART_BIN" run --packages="$PKG_DIR/.dart_tool/package_config.json" "$SCRIPT_DIR/cross_check.dart")
