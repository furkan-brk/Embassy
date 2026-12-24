# ADR-K19: Peer API v1 as built; tool links and remote jobs on the node, without Temporal

```
Status   : ACCEPTED — 24 December 2026, by the S0 default rule (F-FND-09 §6):
           proposed on 2 December 2026 (EPIC 5 closeout) and no objection is
           recorded in the repository. If the team objects, the ADR is
           updated and the decision reopened.
Recorder : Furkan Berk
Related  : plan §6.4, §6.5, §8 EPIC 5; ADR-K02, ADR-K06, ADR-K10,
           ADR-K13, ADR-K16, ADR-K18; SDD §3.2.3, §4.3 Tables 18–22, 29
Affects  : shared/pkg/{embassyfed,chaintq,embassycrypto,embassyports},
           embassy-service/embassyjobs, mcpbase-service cmd/mcpbase
```

## 1. Context

When EPIC 5 was closed out:

- On the node (mcpbase), the agreement layer (F-FED-01..10) was already working.
- Tool links, remote jobs and the blob endpoint (F-FED-12..16) ran only in the platform's `embassyjobs`, on Temporal.
- On the node, the `/api/v1/links`, `/jobs` and `/directory` routes returned mock data.
- Several details of plan §6.4/§6.5 (headers, time format, routes, blob signature type) did not match the code, and the plan had not been updated.

## 2. Decision

### 2.1 Peer API v1: the form as built

| Topic | Plan | Code (binding) |
|---|---|---|
| Request identity | Ed25519 | Node wallet, secp256k1, `\x19Embassy Peer Request v1` prefix (ADR-K16 §2.1) |
| Headers | `X-Embassy-*`, seconds, KeyVersion | `X-Peer-Node`, `X-Peer-Ts` (unix **ms**), `X-Peer-Nonce`, `X-Peer-Sig`. The key version comes from the Registry, so no header carries it |
| Routes | `/pairing/*`, `/agreements`, `/agreements/{id}/status`, `/reports`, `/messages`, `/health` | **One** `POST /peer/v1/messages`, multiplexed by `kind` (`pair.*`, `agreement.terms`, `agreement.change_request`, `agreement.terms_mismatch`, `report.deliver`). Plus `GET /peer/v1/health` (**unsigned**: `{nodeId, apiVersion}`, rate limited) and `GET /peer/v1/links/{from}/{to}/scope?hash=` (signed, parties only, uniform 404) |
| Agreement status message | `/agreements/{id}/status` | None. Status comes from finalized chain events (ADR-K10) |
| Version error | 400 `UNSUPPORTED_VERSION` | **Implemented**: `/peer/vN` with N≠1 → 400; a non-peer path → 404 |
| Body / nonce | 2 MB, 10 min | **Implemented**: 2 MiB, nonce kept for 10 min (the window is still ±2 min) |
| TERMS_MISMATCH | 409 to the requester | **Implemented**. If the proposal is already finalized, the reply to the message is 409 + ACK `code: TERMS_MISMATCH`. If it is finalized later, the provider sends an `agreement.terms_mismatch` message. On the requester side it lands in `terms_mismatch` and is audited (`AGREEMENT_TERMS_MISMATCH`) |
| Peer refusals | — | The outbox ACK callback (`Service.OnAck`) writes every `accepted=false` to the audit log as `PEER_MESSAGE_REFUSED` |

The scope query (`?hash=`) is not covered by the signature: the signature covers method, path, ts, nonce and the body hash. The query is a lookup key, and the caller checks that the returned list hashes to that value.

### 2.2 Pairing

Pairing relies on the transport signature (the wallet recovered from the request = an active Registry node). No separately signed node record is required (UC-05 / SDD).

The Registry keeps only the blob endpoint, not the peer endpoint. So `PairPeer(endpoint)` learns the wallet from `GET /peer/v1/health` and checks it against the Registry.

An outbound request with no answer becomes `rejected` after 24 h (the 0001 CHECK has no `expired` value), and `PEER_PAIR_EXPIRED` is written (UC-05 E2).

### 2.3 Blob signature (§6.5)

The code's EIP-712 type stays:

- domain `AgentTaleEmbassy`
- `BlobFetch(jobId, blobId, kind, ts)`
- query `?job=` and headers `X-Embassy-Ts` / `X-Embassy-Sig`
- ±300 s window and a single-use signature

The plan's `BlobRequest(jobId, blobId, expiresAt)` is not used. The platform and the node use the same type.

### 2.4 Links and jobs on the node: same rules, no Temporal

This updates ADR-K16 §2.3 ("chain-tq stays on the platform side") for the node:

- **Writes:** `chaintq.AnchorPort.SubmitLinkOrJob` puts link/job writes on the same FIFO single-signer queue as agreement writes (`embassy_chain_tasks`, kind `jobs:<op>`, vault-signed `EmbassyJobsClient`). A failed task's error text starts with its typed outcome (`EmbassyStaleKeyVersion: …`).
- **Events:** the node's second listener (`embassy-node-jobs`) records job events and the link mirror with `chaintq.Dispatcher` without Temporal (`RecordJobEvents`, `RecordLinkEvents`).
- **Flow:**
  - `embassyjobs.NodeEngine` runs the same `Activities` in the same order as the platform workflows (cheap checks → signed fetch → hash → decrypt → scope/policy → optional Officer approval → accept → **finalized** accept → run → complete).
  - The state lives only in the job row, and the task being waited on is written to the row (`workflow_id = node-task:<op>:<attempt>:<task>`).
  - Every step is idempotent.
  - A row found in `running` with no `completeJob` task becomes `failed(interrupted)`, and the tool is not run again (the F-EXE-11 rule).
- **Package split (2 Dec 2026, CI follow-up):** the platform's Temporal workflows and their registration (`OutboundJobWorkflow`, `OutboundWatchWorkflow`, `InboundJobWorkflow`, `Register`, `WorkerOptions`, `SubmitHandler`, `RegisterNodeWorkflows`) moved to `embassyjobs/jobwf`, with the workflow simulation and replay tests. `embassyjobs` keeps the rules both sides run. The F-FND-01 import ban now bans `embassyjobs/jobwf` and `go.temporal.io/sdk/worker` instead of all of `embassyjobs`: the node binary may use the federation rules, never the platform's workflows or a Temporal worker. The node still links the platform's toolset mirror and HTTP handler code in the same package (accepted; a full split was not chosen). `embassyjobs` coverage is measured from both test packages.
- **Links:** `embassyjobs.LinksService` (prechecks, scope lists, audit) is shared unchanged; on the node its `LinkChain` is `NodeLinkChain` (the queue plus a wait).
- **Keys:** under ADR-K18 the node's X25519 key never leaves the vault.
  - `embassycrypto.OpenECDH` opens the same v1 envelope with `vault.SharedSecret`.
  - `Activities.Keys` (`JobKeys`) on the node is backed by the vault; on the platform it stays the keyring.
- **Content at rest:** the call/result content in job rows is sealed with `EMBASSY_KEY_ENCRYPTION_KEY`, as on the platform. Moving it into the vault is **an open item**.
- **Tables:** the node uses the platform tables (`embassy_jobs`, `embassy_links`, `embassy_link_scopes`, `embassy_scope_lists`, `embassy_blobs`; 0003 baseline). The `embassy_tool_links` and `embassy_remote_jobs` tables in 0001 are **unused**; migrations are forward-only, so they are not dropped.

### 2.5 SDD port DTOs

The SDD's byte-typed `officerSig` parameter cannot carry the deadline of the EIP-712 signature (ADR-K02). `IAgreement` therefore receives it as `PackOfficerAuth(sig, deadline)`: 65 bytes of signature followed by 8 bytes big-endian deadline.

`IChainRegistry`:

- `SubmitLinkOrJob` is queued.
- `RegisterNode`, `UpdateNode`, `SubmitProposal`, `SubmitDecision` and `SubmitCancellation` deliberately return `ErrNotImplemented`. Their DTOs lack the owner signature and deadline, so these writes go through `IChainAnchorService.SubmitAgreement` and the setup wizard.

`TemplateInput` gained `template_id`, `example` and `max_bytes`, because FR-A1/UC-06 require an example record.

### 2.6 Other

- **CSV templates:** a CSV template gets a derived JSON Schema 2020-12 for one row, from its column spec (`rowSchema`, ADR-K06). It is not hashed; the hash covers the spec, so the hash of existing templates does not change.
- **Expiry:** judged on the time of the last finalized block (`embassy_chain_checkpoint.finalized_block_time`). The run/delivery check is the stricter of node time and block time.
- **Directory:** built from the finalized projection of Registry events (`embassy_chain_nodes`). If the listener is more than 5 min behind, it is marked `stale` and new remote jobs are refused (UC-18 E1).

## 3. Consequences

- The node runs F-FED-11..17 without the platform. The platform's behavior and tests are unchanged.
- Plan §6.4/§6.5 and the F-FED-05/08 wording are updated to match this ADR (ADR-K16 §4 is closed).
- Open items:
  - vault-based key for row content
  - a separate Officer role for inbound job approval (today the `RoleOfficer` route)
  - an end-to-end run of links and jobs on Monad testnet
- Closed since: the jobs and links screens in the dashboard, and the run on two Hardhat nodes (v3.264).
