#!/usr/bin/env bash
# Negative tests for the ADR-K03 part of check-go-licenses.sh (F-FND-06): a
# clean fixture passes, and each rule violation on its own turns the gate red.
set -euo pipefail
here="$(cd "$(dirname "$0")" && pwd)"
gate="$here/check-go-licenses.sh"

make_fixture() {
  local r="$1"
  mkdir -p "$r/services/x/licenses" "$r/services/licenses" "$r/LICENSES" "$r/tools" "$r/dev"
  printf 'module example.com/x\n\ngo 1.25\n\nrequire github.com/ethereum/go-ethereum v1.13.14\n' > "$r/services/x/go.mod"
  printf 'package x\n\nimport _ "github.com/ethereum/go-ethereum/crypto"\n' > "$r/services/x/x.go"
  echo project > "$r/LICENSE"
  echo notice > "$r/NOTICE.md"
  echo notices > "$r/THIRD_PARTY_NOTICES.md"
  echo lgpl > "$r/LICENSES/LGPL-3.0.txt"
  echo gpl > "$r/LICENSES/GPL-3.0.txt"
  cp "$r/LICENSE" "$r/NOTICE.md" "$r/THIRD_PARTY_NOTICES.md" "$r/LICENSES/LGPL-3.0.txt" "$r/LICENSES/GPL-3.0.txt" "$r/services/licenses/"
  printf 'go 1.25\n\nuse ./services/x\n' > "$r/go.work"
  printf 'FROM golang:1.25-alpine AS builder\nRUN go build -o /out/x .\nFROM alpine:3.19\nCOPY --from=builder /out/x .\nCOPY licenses/ /licenses/\n' > "$r/services/x/Dockerfile"
}

run_gate() { LICENSE_GATE_ROOT="$1" ADR_K03_ONLY=1 bash "$gate" >/dev/null 2>&1; }

failures=0
expect() { # name want(pass|fail) fixture
  if run_gate "$3"; then got=pass; else got=fail; fi
  if [[ "$got" == "$2" ]]; then echo "ok   $1"; else echo "FAIL $1: gate said $got, want $2"; failures=$((failures+1)); fi
}

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

make_fixture "$tmp/clean";   expect "clean tree passes" pass "$tmp/clean"

make_fixture "$tmp/replace"
printf '\nreplace github.com/ethereum/go-ethereum => ../geth-fork\n' >> "$tmp/replace/services/x/go.mod"
expect "L1 replace directive fails" fail "$tmp/replace"

make_fixture "$tmp/replaceblock"
printf '\nreplace (\n\tgithub.com/ethereum/go-ethereum v1.13.14 => github.com/someone/geth v0.0.1\n)\n' >> "$tmp/replaceblock/go.work"
expect "L1 replace block in go.work fails" fail "$tmp/replaceblock"

make_fixture "$tmp/cmd"
printf 'package x\n\nimport _ "github.com/ethereum/go-ethereum/cmd/utils"\n' > "$tmp/cmd/services/x/y.go"
expect "L2 cmd/ import fails" fail "$tmp/cmd"

make_fixture "$tmp/nonotice";  rm "$tmp/nonotice/THIRD_PARTY_NOTICES.md"
expect "L3 missing THIRD_PARTY_NOTICES.md fails" fail "$tmp/nonotice"

make_fixture "$tmp/noexception"; rm "$tmp/noexception/NOTICE.md"
expect "L3 missing NOTICE.md (relinking permission) fails" fail "$tmp/noexception"

make_fixture "$tmp/nolgpl";    rm "$tmp/nolgpl/LICENSES/LGPL-3.0.txt"
expect "L3 missing LGPL text fails" fail "$tmp/nolgpl"

make_fixture "$tmp/drift";     echo changed >> "$tmp/drift/THIRD_PARTY_NOTICES.md"
expect "L4 image copy drifting from the root fails" fail "$tmp/drift"

make_fixture "$tmp/nolicimg"; sed -i '/COPY licenses/d' "$tmp/nolicimg/services/x/Dockerfile"
expect "L4 Go image without /licenses/ fails" fail "$tmp/nolicimg"

if [[ $failures -ne 0 ]]; then
  echo "$failures licence-gate test(s) failed"
  exit 1
fi
echo "Licence gate tests passed."
