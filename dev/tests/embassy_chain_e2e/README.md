# Embassy chain E2E (live Hardhat node)

End-to-end tests of the Embassy chain layer — EmbassyRegistry v2, EmbassyJobs,
EmbassyAgreements, the Go clients, signer, finalized listener and ports, and
EIP-712 parity across Solidity, Go and Dart — against a separate live Hardhat
node. Implementation files are not modified by the run.

## Prerequisites
- **Node.js** (`node >= 20`, tested on `v25.4.0`) + `contracts/node_modules/` (`npm ci` in `contracts/`) + compiled artifacts (`npx hardhat compile` in `contracts/`).
- **Docker** with `golang:1.25` image and `agenttale_gomod` module cache volume (`go test -race` runs inside Linux Docker so CGO race detection works reliably on Windows).
- **Flutter / Dart** (`C:\flutter\bin\flutter.bat` / `C:\flutter\bin\dart.bat` or on `PATH`).
- **Go** on host (used by `tools/render` compose validation in `compose_two_node_profile.test.js`).

## Canonical Commands

### Full Suite (All 3 Execution Channels + Isolated Hardhat RPC on port `18545`)
- **Windows (PowerShell):**
  ```powershell
  powershell -NoProfile -ExecutionPolicy Bypass -File dev/tests/embassy_chain_e2e/run_e2e.ps1
  ```
- **Bash / Linux / Git Bash:**
  ```bash
  bash dev/tests/embassy_chain_e2e/run_e2e.sh
  ```

### Partial / Channel Overrides (`run_e2e.ps1`)
- `-Port 18545` (default `18545`, auto-advances if busy; refuses `8545` and `8547` so it never collides with developer local nodes)
- `-SkipNode`, `-SkipGo`, `-SkipDart`

### Dart Channel Standalone
```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File dev/tests/embassy_chain_e2e/dart/run_dart_e2e.ps1
```

## What each file covers

Several suites repeat module tests on a live node on purpose; the right column
names the module test that already covers the same behaviour in CI.

| File | Verifies | Also covered in |
|---|---|---|
| `node/contracts_lifecycle.e2e.test.js` | Registry, Jobs and Agreements happy paths | `contracts/test/EmbassyRegistry.v2.test.js`, `EmbassyJobs.*.test.js`, `EmbassyAgreements.test.js` |
| `node/contracts_reverts.e2e.test.js` | contract reverts and boundaries | same contract tests |
| `node/deploy_and_smoke_scripts.e2e.test.js` | deploy/smoke scripts, rules across contracts | — |
| `node/eip712_live_chain.e2e.test.js` | EIP-712 digests on the live chain, audit-head bounds | `contracts/test/EIP712Vectors.test.js` |
| `node/compose_two_node_profile.test.js` | rendered `embassy-two-node` compose profile | `tools/render` tests |
| `go/signer_worker_test.go` (`TestHardhat_Signer_*`) | nonces, gas margin, retries, RPC failover, 100 tx p95 | `shared/pkg/chain/signer_test.go`, `hardening_test.go`, `chaintq` `TestHardhat_100Tx_P95Under30s` |
| `go/clients_test.go` (`TestHardhat_Clients_*`) | Registry/Agreements/Jobs clients, revert decoding | `shared/pkg/chain/embassy_hardhat_test.go`, `embassy_vectors_test.go` |
| `go/listener_projection_test.go` (`TestHardhat_Listener_*`) | finalized listener, projection, checkpoints, dedup | `shared/pkg/chaintq/listener_test.go`, `projection_test.go`, `hardhat_projection_test.go` |
| `go/ports_test.go` (`TestHardhat_Ports_*`) | IChain* ports against a live chain | `chaintq/anchor_ports_test.go`, `eventbus_ports_test.go`, `embassydb/checkpoints_ports_test.go` |
| `go/eip712_federation_test.go` (`TestHardhat_EIP712_*`) | Go EIP-712 vectors, officer pre-verification, deploy env wiring | `shared/pkg/eip712/vectors_test.go`, `embassyfed/fed_test.go` |
| `go/keyring_prod_mode_test.go` | sealed keyring refuses chain signing in prod mode | — |
| `go/scenarios_test.go` (`TestScenario_*`) | two-node scenarios: happy path, tamper dispute, expiry, key compromise, failover, Dart/Go/Solidity parity | `mcpbase-service/cmd/mcpbase` `TestHardhat_FederationAgreementLifecycle` (happy path only) |
| `dart/cross_check.dart` | Dart EIP-712 digests, handed to the Go scenarios | `apps/packages/agent_tale_core/test/embassy_eip712_test.dart` |

Only here: the live Dart → Go digest handoff, the fault proxy and the multi-node scenarios.

## Environment Variables (Set Automatically by `run_e2e.ps1` / `run_e2e.sh`)
- `E2E_RPC_URL` / `EMBASSY_HARDHAT_RPC` (`http://127.0.0.1:$Port` on host; `http://host.docker.internal:$Port` inside Docker)
- `EMBASSY_REGISTRY_ADDRESS`, `EMBASSY_JOBS_ADDRESS`, `EMBASSY_AGREEMENTS_ADDRESS`
- `E2E_CHAIN_ID=31337`
- `E2E_DART_DIGESTS_JSON` (live Dart EIP-712 digest JSON passed to `TestHardhat_EIP712_CrossLanguageLiveDigestDartGoSolidity` and `TestScenario_CrossLanguageDartGoSolidityAndRejectRerun`)

## ADR-K03 License Compliance
`dev/tests/embassy_chain_e2e/go/go.mod` and `go.work` contain zero `replace` directives on `github.com/ethereum/go-ethereum` and zero imports of `github.com/ethereum/go-ethereum/cmd/...`.
