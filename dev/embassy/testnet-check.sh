#!/usr/bin/env bash
# Live-chain check of the Embassy chain layer (EPIC 2, F-CHN-06 / F-CHN-09):
# deploy → throwaway wallets → smoke → two vault-wallet nodes end to end →
# 100-tx p95. Run it yourself; it reads the deployer key from the environment
# or from <repo>/.env / contracts/.env and never prints it.
#
#   bash dev/embassy/testnet-check.sh                 # Monad testnet: print the cost estimate only
#   bash dev/embassy/testnet-check.sh --yes           # Monad testnet: run everything (spends MON)
#   bash dev/embassy/testnet-check.sh --local http://127.0.0.1:8545 --yes
#                                                     # same steps on a local Hardhat node (no MON)
#
# Env: DEPLOYER_PRIVATE_KEY (funded) — or ENV_FILE=<dotenv> to read it from
# another file and KEY_VAR=<name> if the variable has another name —,
# MONAD_TESTNET_RPC (default
# https://testnet-rpc.monad.xyz), FORCE_DEPLOY=1 to redeploy, GAS_MARGIN.
# Summary (no keys): dev/embassy/testnet-check.last.txt
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
CONTRACTS="$ROOT/contracts"
SUMMARY="$ROOT/dev/embassy/testnet-check.last.txt"
export MSYS_NO_PATHCONV=1
# node.exe needs Windows paths under Git Bash.
npath() { if command -v cygpath >/dev/null 2>&1; then cygpath -m "$1"; else printf '%s' "$1"; fi; }

YES=0
LOCAL_RPC=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --yes) YES=1 ;;
    --local) LOCAL_RPC="${2:?--local needs an RPC URL}"; shift ;;
    *) echo "unknown argument $1" >&2; exit 2 ;;
  esac
  shift
done

# Read one KEY from a dotenv file without sourcing it (other lines may not be shell).
dotenv_get() {
  local file="$1" key="$2" line val
  [[ -f "$file" ]] || return 1
  line="$(grep -E "^[[:space:]]*(export[[:space:]]+)?${key}=" "$file" | tail -1)" || return 1
  val="${line#*=}"
  val="${val%$'\r'}"
  val="${val%\"}"; val="${val#\"}"; val="${val%\'}"; val="${val#\'}"
  [[ -n "$val" ]] && printf '%s' "$val"
}

if [[ -n "$LOCAL_RPC" ]]; then
  NET=localhost
  RPC="$LOCAL_RPC"
  CHAIN_ID=31337
  # Hardhat public account #0 — never funded on a real network.
  DEPLOYER_PRIVATE_KEY="0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"
  export HARDHAT_RPC_URL="$RPC"
  TIMEOUT_SCALE=1
  FORCE_DEPLOY=1 # a local node is a fresh chain
else
  NET=monad_testnet
  RPC="${MONAD_TESTNET_RPC:-https://testnet-rpc.monad.xyz}"
  CHAIN_ID=10143
  KEY_VAR="${KEY_VAR:-DEPLOYER_PRIVATE_KEY}"
  if [[ -z "${DEPLOYER_PRIVATE_KEY:-}" ]]; then
    for f in "${ENV_FILE:-}" "$CONTRACTS/.env" "$ROOT/.env"; do
      DEPLOYER_PRIVATE_KEY="$(dotenv_get "$f" "$KEY_VAR" || true)"
      [[ -n "$DEPLOYER_PRIVATE_KEY" ]] && break
    done
  fi
  if [[ -z "${DEPLOYER_PRIVATE_KEY:-}" ]]; then
    echo "$KEY_VAR not found (environment, ENV_FILE, contracts/.env or .env) — add the funded deployer key and run again." >&2
    exit 1
  fi
  [[ "$DEPLOYER_PRIVATE_KEY" == 0x* ]] || DEPLOYER_PRIVATE_KEY="0x$DEPLOYER_PRIVATE_KEY"
  if [[ ! "$DEPLOYER_PRIVATE_KEY" =~ ^0x[0-9a-fA-F]{64}$ ]]; then
    echo "$KEY_VAR must be a funded 32-byte hex private key." >&2
    exit 1
  fi
  export MONAD_RPC_URL="$RPC"
  TIMEOUT_SCALE=6
fi
export DEPLOYER_PRIVATE_KEY

: > "$SUMMARY"
say() { echo "$*"; echo "$*" >> "$SUMMARY"; }
step_ok=()
step_fail=()
result() { if [[ "$2" -eq 0 ]]; then step_ok+=("$1"); say "PASS  $1"; else step_fail+=("$1"); say "FAIL  $1"; fi; }

say "=== Embassy live-chain check — $NET ($RPC, chain $CHAIN_ID) — $(date -u +%Y-%m-%dT%H:%M:%SZ)"

WALLET_GAS="smoke:2500000,benchReq:20000000,benchProv:1000000"
cd "$CONTRACTS" || exit 1
WALLET_GAS="$WALLET_GAS" NODE_COUNT=4 ESTIMATE=1 npx hardhat run scripts/testnet-wallets.js --network "$NET" 2>&1 | tee -a "$SUMMARY"
[[ ${PIPESTATUS[0]} -eq 0 ]] || { say "cost estimate failed"; exit 1; }
if [[ "$YES" -ne 1 ]]; then
  say "Estimate only. Run again with --yes to deploy and spend."
  exit 0
fi

# 1. Deploy (once per network; FORCE_DEPLOY=1 redeploys and archives the old addresses).
DEPLOY_FILE="$CONTRACTS/deployments/$NET.json"
if [[ ! -f "$DEPLOY_FILE" || "${FORCE_DEPLOY:-0}" == "1" ]]; then
  npx hardhat run scripts/deploy-embassy.js --network "$NET" 2>&1 | tee -a "$SUMMARY"
  result "deploy EmbassyRegistry v2 + EmbassyJobs + EmbassyAgreements" "${PIPESTATUS[0]}"
else
  say "deploy: $DEPLOY_FILE exists, reusing it (FORCE_DEPLOY=1 to redeploy)"
fi
[[ -f "$DEPLOY_FILE" ]] || { say "no deployment file — stopping"; exit 1; }
read_addr() { node -e "const d=require(process.argv[1]);const c=d.contracts[process.argv[2]];process.stdout.write(c.address||'')" "$(npath "$DEPLOY_FILE")" "$1"; }
REG="$(read_addr EmbassyRegistry)"; JOBS="$(read_addr EmbassyJobs)"; AGR="$(read_addr EmbassyAgreements)"
START="$(node -e "const d=require(process.argv[1]);process.stdout.write(String(Math.min(...Object.values(d.contracts).map(c=>c.block))))" "$(npath "$DEPLOY_FILE")")"
say "addresses: registry $REG  jobs $JOBS  agreements $AGR  (start block $START)"
[[ -n "$REG" && -n "$AGR" && -n "$JOBS" ]] || { say "could not read the addresses from $DEPLOY_FILE — stopping"; exit 1; }
export EMBASSY_REGISTRY_ADDRESS="$REG" EMBASSY_JOBS_ADDRESS="$JOBS" EMBASSY_AGREEMENTS_ADDRESS="$AGR" EMBASSY_LISTENER_START_BLOCK="$START"

# 2. Throwaway wallets (keys only in a temp file, deleted on exit).
WALLET_TEMP="$(mktemp)" || exit 1
trap 'rm -f "$WALLET_TEMP"' EXIT
WALLETS="$(npath "$WALLET_TEMP")"
WALLET_GAS="$WALLET_GAS" NODE_COUNT=4 WALLETS_OUT="$WALLETS" npx hardhat run scripts/testnet-wallets.js --network "$NET" 2>&1 | tee -a "$SUMMARY"
fund_rc="${PIPESTATUS[0]}"
result "fund throwaway wallets" "$fund_rc"
[[ "$fund_rc" -eq 0 ]] || exit 1
wkey() {
  node -e 'const w=JSON.parse(require("node:fs").readFileSync(process.argv[1],"utf8"));process.stdout.write(w.wallets[process.argv[2]].privateKey)' "$WALLETS" "$1"
}
NODE_FUND_WEI="$(node -e 'const w=JSON.parse(require("node:fs").readFileSync(process.argv[1],"utf8"));process.stdout.write(w.nodeFundWei)' "$WALLETS")" || exit 1
SMOKE_KEY="$(wkey smoke)" || exit 1
BENCH_REQUESTER_KEY="$(wkey benchReq)" || exit 1
BENCH_PROVIDER_KEY="$(wkey benchProv)" || exit 1

# 3. Smoke: register ×2, re-register, link + job, officers, agreement round trip, finalized logs.
SMOKE_SECOND_PRIVATE_KEY="$SMOKE_KEY" npx hardhat run scripts/smoke-embassy.js --network "$NET" 2>&1 | tee -a "$SUMMARY"
result "smoke-embassy.js" "${PIPESTATUS[0]}"

# 4. Two vault-wallet nodes end to end through the single-signer queue.
cd "$ROOT/services/mcpbase-service" || exit 1
EMBASSY_HARDHAT_RPC="$RPC" MONAD_RPC_URL="$RPC" EMBASSY_TEST_CHAIN_ID="$CHAIN_ID" \
  EMBASSY_TEST_FUNDER_KEY="$DEPLOYER_PRIVATE_KEY" EMBASSY_TEST_FUND_WEI="$NODE_FUND_WEI" \
  EMBASSY_TEST_TIMEOUT_SCALE="$TIMEOUT_SCALE" \
  go test -count=1 -timeout 40m -v -run 'TestHardhat_(SetupWizardRegistersWithVaultWallet|AuditHeadAnchoredAndCrossChecked|FederationAgreementLifecycle)$' ./cmd/mcpbase/ 2>&1 \
  | grep -E '^(=== RUN|--- |ok|FAIL|PASS)|_test.go:[0-9]+:' | tee "$ROOT/dev/embassy/.go-step.log" | tee -a "$SUMMARY"
rc=${PIPESTATUS[0]}; grep -q -- '--- SKIP' "$ROOT/dev/embassy/.go-step.log" && rc=1 # a skipped test proves nothing
result "two nodes: setup, audit head, agreement → report → receipt" "$rc"

# 5. 100 transactions through the chain client, p95 < 30 s (NFR-P3).
cd "$ROOT/services/shared" || exit 1
EMBASSY_HARDHAT_RPC="$RPC" EMBASSY_BENCH_CHAIN_ID="$CHAIN_ID" EMBASSY_BENCH_KEYS="$BENCH_REQUESTER_KEY,$BENCH_PROVIDER_KEY" \
  go test -count=1 -timeout 60m -v -run 'TestHardhat_100Tx_P95Under30s$' ./pkg/chaintq/ 2>&1 \
  | grep -E '^(=== RUN|--- |ok|FAIL)|p95|_test.go:[0-9]+:' | tee "$ROOT/dev/embassy/.go-step.log" | tee -a "$SUMMARY"
rc=${PIPESTATUS[0]}; grep -q -- '--- SKIP' "$ROOT/dev/embassy/.go-step.log" && rc=1
result "100 tx p95 < 30 s" "$rc"
rm -f "$ROOT/dev/embassy/.go-step.log"

say "=== passed ${#step_ok[@]}, failed ${#step_fail[@]}"
for s in "${step_fail[@]}"; do say "  failed: $s"; done
[[ ${#step_fail[@]} -eq 0 ]]
