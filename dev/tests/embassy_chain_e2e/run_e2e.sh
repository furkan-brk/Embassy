#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
CONTRACTS_DIR="$REPO_ROOT/contracts"
HARDHAT_CLI="$CONTRACTS_DIR/node_modules/hardhat/internal/cli/cli.js"
PORT="${E2E_PORT:-18545}"

if [[ "$PORT" == "8545" || "$PORT" == "8547" ]]; then
  echo "Refusing forbidden port $PORT" >&2
  exit 1
fi

command -v node >/dev/null 2>&1 || { echo "node not found" >&2; exit 1; }
command -v docker >/dev/null 2>&1 || { echo "docker not found" >&2; exit 1; }
[[ -f "$HARDHAT_CLI" ]] || { echo "Missing $HARDHAT_CLI" >&2; exit 1; }
[[ -f "$CONTRACTS_DIR/artifacts/contracts/EmbassyAgreements.sol/EmbassyAgreements.json" ]] || {
  echo "Missing compiled artifacts in contracts/artifacts/" >&2; exit 1;
}

TMP_DIR="$(mktemp -d)"
HH_PID=""
cleanup() {
  if [[ -n "$HH_PID" ]] && kill -0 "$HH_PID" 2>/dev/null; then
    kill -TERM "$HH_PID" 2>/dev/null || true
    wait "$HH_PID" 2>/dev/null || true
  fi
  rm -rf "$TMP_DIR"
}
trap cleanup EXIT

echo "=== Starting isolated Hardhat node on 0.0.0.0:$PORT ==="
(cd "$CONTRACTS_DIR" && node "$HARDHAT_CLI" node --hostname 0.0.0.0 --port "$PORT" >"$TMP_DIR/hardhat.stdout.log" 2>"$TMP_DIR/hardhat.stderr.log") &
HH_PID=$!

RPC_HOST="http://127.0.0.1:$PORT"
RPC_DOCKER="http://host.docker.internal:$PORT"

ready=0
for _ in $(seq 1 60); do
  if ! kill -0 "$HH_PID" 2>/dev/null; then
    cat "$TMP_DIR/hardhat.stderr.log" >&2 || true
    exit 1
  fi
  if node -e "fetch('$RPC_HOST',{method:'POST',headers:{'content-type':'application/json'},body:JSON.stringify({jsonrpc:'2.0',id:1,method:'eth_chainId',params:[]})}).then(r=>r.json()).then(d=>{if(d.result!=='0x7a69')process.exit(1)}).catch(()=>process.exit(1))" 2>/dev/null; then
    ready=1
    break
  fi
  sleep 0.5
done
[[ "$ready" -eq 1 ]] || { echo "Timed out waiting for Hardhat RPC at $RPC_HOST" >&2; exit 1; }

cat > "$TMP_DIR/deploy.js" <<'EOF'
const fs = require("fs");
const path = require("path");
const contractsDir = process.argv[2];
const rpcUrl = process.argv[3];
const ethers = require(path.join(contractsDir, "node_modules/ethers"));
const provider = new ethers.JsonRpcProvider(rpcUrl, undefined, { cacheTimeout: -1, batchMaxCount: 1 });
const mnemonic = "test test test test test test test test test test test junk";
const hd = ethers.HDNodeWallet.fromMnemonic(ethers.Mnemonic.fromPhrase(mnemonic), "m/44'/60'/0'/0/0").connect(provider);
function art(name) {
  return JSON.parse(fs.readFileSync(path.join(contractsDir, "artifacts/contracts", name + ".sol", name + ".json"), "utf8"));
}
(async () => {
  let nonce = await provider.getTransactionCount(hd.address, "pending");
  const regArt = art("EmbassyRegistry");
  const reg = await (new ethers.ContractFactory(regArt.abi, regArt.bytecode, hd)).deploy(hd.address, { nonce: nonce++ });
  await reg.waitForDeployment();
  const regAddr = await reg.getAddress();
  const jobsArt = art("EmbassyJobs");
  const jobs = await (new ethers.ContractFactory(jobsArt.abi, jobsArt.bytecode, hd)).deploy(regAddr, hd.address, { nonce: nonce++ });
  await jobs.waitForDeployment();
  const jobsAddr = await jobs.getAddress();
  const agrArt = art("EmbassyAgreements");
  const agr = await (new ethers.ContractFactory(agrArt.abi, agrArt.bytecode, hd)).deploy(regAddr, hd.address, { nonce: nonce++ });
  await agr.waitForDeployment();
  const agrAddr = await agr.getAddress();
  console.log(JSON.stringify({ registry: regAddr, jobs: jobsAddr, agreements: agrAddr }));
})();
EOF
DEPLOY_JSON=$(node "$TMP_DIR/deploy.js" "$CONTRACTS_DIR" "$RPC_HOST")

REG_ADDR=$(node -e "console.log(JSON.parse(process.argv[1]).registry)" "$DEPLOY_JSON")
JOBS_ADDR=$(node -e "console.log(JSON.parse(process.argv[1]).jobs)" "$DEPLOY_JSON")
AGR_ADDR=$(node -e "console.log(JSON.parse(process.argv[1]).agreements)" "$DEPLOY_JSON")

export E2E_RPC_URL="$RPC_HOST"
export EMBASSY_HARDHAT_RPC="$RPC_HOST"
export EMBASSY_REGISTRY_ADDRESS="$REG_ADDR"
export EMBASSY_JOBS_ADDRESS="$JOBS_ADDR"
export EMBASSY_AGREEMENTS_ADDRESS="$AGR_ADDR"
export E2E_CHAIN_ID=31337

overall=0

echo "=== [Channel 1/3] Dart EIP-712 Suite ==="
if bash "$SCRIPT_DIR/dart/run_dart_e2e.sh"; then
  DART_BIN="${DART_BIN:-$(command -v dart || echo /c/flutter/bin/dart.bat)}"
  E2E_DART_DIGESTS_JSON="$(cd "$REPO_ROOT" && "$DART_BIN" run --packages="$REPO_ROOT/apps/packages/agent_tale_core/.dart_tool/package_config.json" "$SCRIPT_DIR/dart/cross_check.dart" --json | tr -d '\r\n')"
  export E2E_DART_DIGESTS_JSON
  DART_RES="PASS"
else
  DART_RES="FAIL"
  overall=1
fi

echo "=== [Channel 2/3] Node/Hardhat & Compose E2E Suite ==="
if (cd "$SCRIPT_DIR/node" && node --test --test-concurrency=1 ./contracts_lifecycle.e2e.test.js ./contracts_reverts.e2e.test.js ./deploy_and_smoke_scripts.e2e.test.js ./eip712_live_chain.e2e.test.js ./compose_two_node_profile.test.js); then
  NODE_RES="PASS"
else
  NODE_RES="FAIL"
  overall=1
fi

echo "=== [Channel 3/3] Go -race E2E Suite (Docker golang:1.25) ==="
# MSYS_NO_PATHCONV: Git Bash on Windows rewrites /repo/... into C:/Program Files/Git/repo/...
if MSYS_NO_PATHCONV=1 docker run --rm \
  -v "$REPO_ROOT:/repo" \
  -v "agenttale_gomod:/go/pkg/mod" \
  --add-host=host.docker.internal:host-gateway \
  -w /repo/dev/tests/embassy_chain_e2e/go \
  -e "E2E_RPC_URL=$RPC_DOCKER" \
  -e "EMBASSY_HARDHAT_RPC=$RPC_DOCKER" \
  -e "EMBASSY_REGISTRY_ADDRESS=$REG_ADDR" \
  -e "EMBASSY_JOBS_ADDRESS=$JOBS_ADDR" \
  -e "EMBASSY_AGREEMENTS_ADDRESS=$AGR_ADDR" \
  -e "E2E_CHAIN_ID=31337" \
  -e "E2E_DART_DIGESTS_JSON=${E2E_DART_DIGESTS_JSON:-}" \
  golang:1.25 \
  go test -race -count=1 -v ./...; then
  GO_RES="PASS"
else
  GO_RES="FAIL"
  overall=1
fi

echo "================ Embassy chain E2E summary ================"
echo "Dart EIP-712                 : $DART_RES"
echo "Node/Hardhat & Compose       : $NODE_RES"
echo "Go -race                     : $GO_RES"
echo "===================================================="
exit "$overall"
