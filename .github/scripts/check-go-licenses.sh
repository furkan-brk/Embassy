#!/usr/bin/env bash
# Fails when a Go dependency carries a licence outside the permissive allow-list.
# Policy + how to add an exception: docs/mimari/genel/SECURITY.md
# ("Bağımlılık lisans politikası"). Needs go-licenses v1.6.0 on PATH or in GOPATH/bin:
#   go install github.com/google/go-licenses@v1.6.0
set -euo pipefail

ALLOWED="MIT,BSD-2-Clause,BSD-3-Clause,Apache-2.0,ISC"

# Every entry is a package-path prefix that go-licenses skips. Adding one is a
# policy change: write the reason next to it and open a ClickUp task.
IGNORE=(
  # Our own modules (repo root is Apache-2.0).
  github.com/agenttale
  # LICENSE text is BSD-3-Clause but go-licenses cannot classify it ("Unknown").
  modernc.org/mathutil
  # KNOWN EXCEPTION — LGPL-3.0 (COPYING.LESSER; go-licenses reports the cmd/
  # GPL-3.0 file). Kept on purpose: docs/mimari/embassy/adr/ADR-K03 option B. It is
  # allowed only under the ADR-K03 §4.2 rules checked below (unmodified, no
  # go-ethereum cmd/ code linked, notices shipped, licences in every image).
  github.com/ethereum/go-ethereum
)

MODULES=(
  shared agent-service aipipeline-service assistant-service auth-service
  core-service organization-service guild-service lore-service mcpbase-service embassy-service
  workspace-service ops-tools finter-service
)

# LICENSE_GATE_ROOT lets .github/scripts/test-license-gate.sh point the ADR-K03
# rules at a fixture tree; ADR_K03_ONLY=1 skips the go-licenses part.
root="${LICENSE_GATE_ROOT:-$(git rev-parse --show-toplevel)}"
fail=0

# ADR-K03 §4.2 — go-ethereum is a named LGPL-3.0 exception under four rules.
echo "== ADR-K03 go-ethereum rules"
# L1: go-ethereum is used unmodified — no replace directive in any go.mod / go.work.
if grep -rnE '^\s*(replace\s+)?github\.com/ethereum/go-ethereum\b.*=>' \
     --include=go.mod --include=go.work "$root/services" "$root/tools" "$root/dev" "$root/go.work" 2>/dev/null; then
  echo "FAIL (ADR-K03 L1): go-ethereum must not be replaced (fork / local patch)"
  fail=1
fi
# L2: no package under go-ethereum/cmd (GPL-3.0) is imported.
if grep -rn --include='*.go' '"github.com/ethereum/go-ethereum/cmd/' "$root/services" "$root/tools" "$root/dev" 2>/dev/null; then
  echo "FAIL (ADR-K03 L2): github.com/ethereum/go-ethereum/cmd/... is GPL-3.0 and must not be imported"
  fail=1
fi
# L3: notices and licence texts at the repo root, and the copy the images ship
# (services/licenses/, inside the Docker build context) must not drift.
for f in THIRD_PARTY_NOTICES.md LICENSES/LGPL-3.0.txt LICENSES/GPL-3.0.txt; do
  if [[ ! -f "$root/$f" ]]; then
    echo "FAIL (ADR-K03 L3): $f is missing"
    fail=1
  elif ! cmp -s "$root/$f" "$root/services/licenses/$(basename "$f")"; then
    echo "FAIL (ADR-K03 L4): services/licenses/$(basename "$f") differs from $f — copy it again"
    fail=1
  fi
done

# L4: every Go service image ships the licences (ADR-K03 §4.2): a Dockerfile
# under services/ that builds Go must copy licenses/ to /licenses/. The
# shared builder base (services/builders/) is never shipped.
while IFS= read -r df; do
  case "$df" in */builders/*) continue ;; esac
  if grep -qE 'go build|go-builder|GO_BUILDER' "$df" && ! grep -q 'COPY licenses/ /licenses/' "$df"; then
    echo "FAIL (ADR-K03 L4): ${df#"$root"/} builds a Go binary but does not copy licenses/ to /licenses/"
    fail=1
  fi
done < <(find "$root/services" -name '*Dockerfile*' -not -path '*/node_modules/*' 2>/dev/null)

if [[ "${ADR_K03_ONLY:-}" == "1" ]]; then
  [[ $fail -eq 0 ]] && echo "ADR-K03 rules passed."
  exit $fail
fi

# Transitive L2 check: catches a cmd/ package pulled in through a dependency.
for m in "${MODULES[@]}"; do
  if (cd "$root/services/$m" && go list -deps ./... 2>/dev/null | grep -q '^github.com/ethereum/go-ethereum/cmd/'); then
    echo "FAIL (ADR-K03 L2): $m depends on a go-ethereum cmd/ package"
    fail=1
  fi
done

GL="$(command -v go-licenses || true)"
if [[ -z "$GL" ]]; then
  GL="$(go env GOPATH)/bin/go-licenses"
  [[ -x "$GL" || -x "$GL.exe" ]] || { echo "go-licenses not found; see header for install"; exit 2; }
fi

ignore_args=()
for i in "${IGNORE[@]}"; do ignore_args+=(--ignore "$i"); done

for m in "${MODULES[@]}"; do
  echo "== licenses $m"
  if ! out="$(cd "$root/services/$m" && "$GL" check ./... --allowed_licenses="$ALLOWED" "${ignore_args[@]}" 2>&1)"; then
    echo "$out" | grep -Ev "contains non-Go code|\.s$" || true
    echo "FAIL: $m has a dependency outside the allow-list"
    fail=1
  fi
done

if [[ $fail -ne 0 ]]; then
  exit 1
fi
echo "Go licence check passed."
