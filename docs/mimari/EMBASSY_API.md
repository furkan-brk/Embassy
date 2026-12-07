# Embassy federation API (embassyjobs, `:8097` behind core-service)

Internal jobs API of the opt-in `embassyjobs` component (`federation` profile).
Reached only through core-service (`/api/v1/embassy/{jobs,links,policies,audit,node}`
→ `EMBASSY_JOBS_SERVICE_URL`), which validates the JWT and injects
`X-Wallet-Address`. **Microservice mode only** — the monolith does not mount it.
Operator = wallet in `ADMIN_WALLETS`. Sections are appended per task.

## Node (#20)

Errors: `{"error": "<text>", "code": "<code>", "txHash"?: "0x…"}`. Write success:
`200` (`status: ok|converged`) or `202` (`status: pending` — receipt not seen /
ambiguous send; re-run the same call later, it converges by reading the chain).

| Method | Path | Who | Body |
| --- | --- | --- | --- |
| GET | `/api/v1/embassy/node` | any signed-in wallet | — |
| GET | `/api/v1/embassy/node/register-typed-data` | operator | `?owner=0x…` → Registry v2 EIP-712 `RegisterNode` |
| POST | `/api/v1/embassy/node/register` | operator | `{displayName, blobEndpoint, owner, ownerDeadline, ownerSig}` |
| PUT | `/api/v1/embassy/node` | operator | `{displayName?, blobEndpoint?}` (unchanged values are skipped) |
| POST | `/api/v1/embassy/node/rotate-key` | operator | `{compromised: bool}` (body optional = normal) |
| DELETE | `/api/v1/embassy/node` | operator | `{confirm: "<this node's address>"}` |

**GET response (`NodeView`)**

```json
{
  "address": "0x…", "registered": true,
  "displayName": "Acme", "blobEndpoint": "https://node.example.org",
  "keyVersion": 2, "chainKeyVersion": 2,
  "keyMismatch": false, "keyMismatchReason": "rotation_incomplete|key_mismatch",
  "compromised": false, "chainReadable": true, "chainError": "…",
  "keyCheckedAt": "2026-10-20T…Z",
  "gas": {"balanceWei": "…", "gasPriceWei": "…", "level": "ok|low|critical|unknown",
          "minRecommendedWei": "…", "criticalWei": "…", "estimatedActions": 1234, "message": "…"},
  "lastOp": {"op": "register", "status": "ok|pending|converged|failed", "tx_hash": "0x…", "error_type": "…", "key_version": 2},
  "warnings": ["…"],
  "privacyNotice": "displayName and blobEndpoint are … public and can never be deleted …"
}
```

**Write response (`WriteResult`)**: `{op, status, txHash?, txCount, note?, node: NodeView}`.

**Gas** — thresholds `EMBASSY_GAS_CRITICAL_WEI` / `EMBASSY_GAS_LOW_WEI`; when empty:
`critical = gasPrice × 517 497` (register gas limit), `low = gasPrice × (517 497 + 50 × 166 209)`
(createJob limit). `estimatedActions = balance / (gasPrice × 166 209)`. Monad charges the
gas LIMIT. Every write is refused **before** a key is installed or a tx sent when
`balance < gasPrice × opGasLimit` → `409 insufficient_gas`; an RPC "insufficient funds"
rejection at send time maps to the same code.

**Codes**: `invalid_body`, `invalid_display_name` (1..64 bytes, no control bytes),
`invalid_blob_endpoint` (https only, bare origin `https://host[:port]`, no
credentials/query/fragment, ≤256 bytes, must resolve to a public address unless
allow-listed in `ALLOWED_TOOL_CIDRS`), `nothing_to_update`, `confirmation_required`,
`forbidden` (403), `not_registered`, `already_registered`, `key_mismatch` /
`rotation_incomplete` (register on an active record with a foreign key),
`key_ahead_of_chain`, `insufficient_gas`, `signer_mismatch` (chain worker key ≠
`EMBASSY_NODE_ADDRESS`), `registry_paused`, `chain_not_configured`,
`chain_writes_unavailable` / `chain_reads_unavailable` (503), `chain_read_failed`,
`chain_timeout` (504 — may still land; GET then retry), `chain_write_failed` (502),
`keyring_error` (500).

**Public blob route (APISIX, not this API)**: `GET /v1/blobs/{blobId}?job={jobId}` →
`embassyjobs:8098`, EIP-712 signed (`X-Embassy-Ts`, `X-Embassy-Sig`), same 404 for every
failure, no CORS, no JWT, per-IP `limit-req` + node-wide `limit-count`.

## Jobs (#17, approval fields #18)

Errors: `{"error": "<text>"}` with `400` invalid input, `401` no wallet, `403`
`operator only`, `404` not found **or not yours** (no existence leak), `409` state
does not allow it, `503` job engine unavailable.

| Method | Path | Who | Body / query |
| --- | --- | --- | --- |
| POST | `/api/v1/embassy/jobs` | any wallet | `{peer, tool: "<toolset>/<tool>", args?: {}, wait_seconds?: 0..120}` |
| GET | `/api/v1/embassy/me` | any wallet | → `{"operator": bool}` (whether the signed-in wallet is a node operator; use instead of probing an operator-only endpoint for a 403) |
| GET | `/api/v1/embassy/jobs` | any wallet | `?direction=out\|in&state=<state>&limit=1..200&before=<id>` (default 50, newest first) |
| GET | `/api/v1/embassy/jobs/:id` | owner (out) / operator or Officer (in) | — |
| POST | `/api/v1/embassy/jobs/:id/cancel` | owner of an outbound job | — (only `submitted\|creating\|open`) |
| POST | `/api/v1/embassy/jobs/:id/approve` | recipient Officer | `{note?, deadline?, signature?}` |
| POST | `/api/v1/embassy/jobs/:id/reject` | operator | `{reason_code?: 0..8 (0/absent → 5), note?}` |

- POST without `wait_seconds` → `202` + the job row; with it → `200` + `JobView` once
  terminal or when the wait ends (poll `GET /:id` afterwards).
- Paging: the list is cursor-paged by job id. A full page that has older rows carries
  `next_before`; pass it as `?before=` for the next page. `next_before` absent = last page.
- `POST …/cancel` → `202 {"id", "status": "cancel requested"}`; the cancel travels as a
  Temporal signal, so watch the row (`state` → `cancelled`). `409` once the job is past
  `open` (accepted/running/terminal); `404` for a job that is not yours.
- A wallet sees its own outbound jobs. Node operators and finalized Registry Officers can read inbound jobs.
- An unsigned approve/reject returns `200` with `digest`, `deadline`, and `typed_data` for the recipient Officer. Submit the same verdict, reason and note with the returned deadline and signature. The JWT wallet and signer must match.
- A signed decision returns `202 {"id", "status": "decision sent"}` after the Temporal workflow accepts it. The workflow accepts one decision while the job is in `waiting_approval`. The REST endpoint returns `409` outside that state. The optional note (up to 500 bytes) goes to the local audit trail.

**`JobView`** (list returns `{"jobs": [JobView]}`):

```json
{
  "id": 12, "direction": "in", "job_id": "4711…", "peer": "0x…",
  "state": "submitted|creating|open|received|waiting_approval|accepted|running|completed|rejected|cancelled|expired|failed",
  "chain_state": "open|accepted|rejected|cancelled|completed", "tool": "crm/lookup",
  "link_version": 1, "to_key_version": 2, "reason_code": 0,
  "payload_blob_id": "…", "payload_hash": "…", "payload_size": 4096,
  "result_blob_id": "…", "result_hash": "…", "result_size": 512, "result_ok": true,
  "workflow_id": "embassy-job-in-4711…", "create_tx_hash": "0x…", "requester_wallet": "0x…",
  "error": "content-free note", "decided_by": "0xoperator", "admitted_at": "…",
  "content_expires_at": "…", "shredded_at": null, "terminal_at": "…", "created_at": "…", "updated_at": "…",
  "result": {"v": 1, "ok": true, "output": {}, "error": ""},
  "call": {"tool": "crm/lookup", "args": {"q": "…"}}
}
```

- `result`: only for the requester of a completed outbound job whose content is not shredded.
- `call`: only for an **operator**, only on **inbound `waiting_approval`** rows, decrypted per
  request from the sealed row (never cached, never logged). Absent after the TTL shred.

**Reason codes** (`reason_code`, ADR §3.3): 0 unspecified · 1 policy/scope · 2 rate/quota ·
3 size · 4 link · 5 operator · 6 key revoked · 7 blob fetch/hash · 8 duplicate blob.

## Links (#18)

A link is one direction `from → to` (ADR §3.2). `direction` is from this node's view:
`out` = self → peer (we call the peer's tools), `in` = peer → self (the peer calls ours).
State is the node's **mirror of finalized chain events**: a write shows up there a few
blocks after it returns.

| Method | Path | Who | Body | Chain call |
| --- | --- | --- | --- | --- |
| GET | `/api/v1/embassy/links` | any wallet | — | — (each link carries `peer_name`: the peer's registry `displayName`, omitted when unregistered or the registry could not be read in time) |
| GET | `/api/v1/embassy/peers/:address` | operator | — | `eth_call` registry read, cached 2 min (failures 30 s) → `200 {address, display_name, blob_endpoint, key_version, active, key_compromised}` · `404 peer_not_registered` · `400 bad_request` · `503 registry_unavailable`. A **lookup**, not a listing: the registry cannot be enumerated and indexing every node is separate work. Job rows carry the same best-effort `peer_name`. |
| POST | `/api/v1/embassy/links` | operator | `{to, tools: [..]}` | `proposeLink(to, H(tools))` (self → to) |
| POST | `/api/v1/embassy/links/:peer/accept` | operator | `{tools}` | `acceptLink(peer, H(tools))` (peer → self) |
| POST | `/api/v1/embassy/links/:peer/counter` | operator | `{tools}` | `counterLink(peer, H(tools))` |
| POST | `/api/v1/embassy/links/:peer/accept-counter` | operator | `{tools}` | `acceptCounter(peer, H(tools))` (self → peer) |
| POST | `/api/v1/embassy/links/:peer/grant` | operator | `{tools}` (`[]` = clear) | `setGrant(peer, H(tools) or 0x0)` |
| POST | `/api/v1/embassy/links/:peer/reject` | operator | `{direction?: in\|out}` | `rejectLink(from, to)` (pending offer) |
| POST | `/api/v1/embassy/links/:peer/revoke` | operator | `{direction?: in\|out}` | `revokeLink(from, to)` |
| POST | `/api/v1/embassy/links/:peer/scope` | operator | `{direction?: in\|out (default in), kind: pending\|agreed\|grant, tools}` | none (local) |

- `tools`: `"<toolset>/<tool>"`, 1..500 (deduped, sorted); `H` = ADR §4 hash
  (`keccak256(JCS({"v":1,"tools":[…]}))`).
- **Scope lists are not on-chain.** A list this node offers is stored under its hash
  before sending. A list the **peer** offers reaches the operator out of band; `accept` /
  `accept-counter` must carry exactly that list: if its hash ≠ the mirror's
  `pending_scope_hash` → `409 scope_mismatch` and nothing is sent (the contract enforces
  the same through `expectedScopeHash`).
- `/scope` attaches a list to a hash the mirror already shows (a grant the peer set on our
  outbound link, or recovery after a lost dictionary row). It must hash to it
  (`409 scope_mismatch`); for `agreed`/`grant` on an Active link it becomes the scope of the
  **current** version. Returns the updated `LinkView`.
- `reject` / `revoke` without `direction`: the only direction that qualifies is used;
  both qualify → `400 direction_required`.
- Write success: `200 LinkOpResult`, or `202` with `pending: true` (sent, outcome not seen in
  time — watch `GET /links`).

```json
// GET /links
{"self": "0x…", "links": [{
  "id": 3, "from": "0xA…", "to": "0xB…", "direction": "in", "peer": "0xA…",
  "state": "none|active|revoked", "pending": "none|proposed|countered", "offered_by": "0xA…",
  "version": 2, "revoked_at_version": 0,
  "pending_scope_hash": "…", "agreed_scope_hash": "…", "grant_scope_hash": "…",
  "pending_tools": ["crm/get"], "agreed_tools": ["crm/get"], "grant_tools": null,
  "effective_tools": ["crm/get"],
  "last_block": 123, "last_tx": "0x…", "created_at": "…", "updated_at": "…"}]}
// LinkOpResult
{"op": "accept", "peer": "0x…", "scope_hash": "…", "tx_hash": "0x…", "pending": false}
// error
{"error": "…", "code": "scope_mismatch", "tx_hash": "0x… (optional)"}
```

`*_tools` is `null` when this node does not know the list behind that hash.
`effective_tools` = agreed ∪ grant at `version`: what an inbound job of that version may call.

**Codes**: `bad_request` (400), `bad_scope` (400), `direction_required` (400),
`forbidden` (403), `not_authorized` (403, not a party), `not_found` (404),
`scope_mismatch` / `link_state` / `link_not_active` / `node_inactive` (409),
`chain_failed` (502), `paused` / `unavailable` (503).

## Inbound tool policy (#18)

| Method | Path | Who | Body / response |
| --- | --- | --- | --- |
| GET | `/api/v1/embassy/policies` | operator | → `{"policies": [Policy]}` |
| POST | `/api/v1/embassy/policies` | operator | `{peer: "0x…" or "*", tool: "<toolset>/<tool>" or "*", mode: "auto"\|"approve"\|"deny"}` → `200 Policy` (create or replace for `(peer, tool)`) |
| DELETE | `/api/v1/embassy/policies/:id` | operator | → `204` / `404` |

`Policy = {id, peer, tool, mode, updated_by, created_at, updated_at}`; invalid input → `400 {"error"}`.

Evaluation (after the link's effective scope admitted the tool — out of scope is always
`reject(1)`): any matching `deny` → `reject(1)`; otherwise the most specific rule wins
(peer+tool > peer+`*` > `*`+tool > `*`+`*`): `auto` runs with no operator, `approve`
parks the job in `waiting_approval`; no rule → `approve`. An unanswered approval is
rejected with 5 after `EMBASSY_APPROVAL_TIMEOUT`.

## Audit (#18)

`GET /api/v1/embassy/audit?before=<id>&limit=1..200&action=<action>&peer=0x…` (operator) →

```json
{"entries": [{"id": 9, "at": "…", "actor": "0xop|policy|system", "action": "job.reject",
  "job_row": 12, "job_id": "4711…", "peer": "0x…", "result": "sent reject(1)",
  "detail": "tool=crm/get note=…"}], "next_before": 8}
```

Append-only, newest first; `next_before` absent = last page. Actions: `job.approve`,
`job.reject`, `job.policy` (`auto|needs_approval|out_of_scope|deny reject(n)`),
`job.reject_early` (`reject(2|3|4|6|8)` before any fetch), `policy.set`,
`policy.delete`, `link.<op>` (`sent|pending|refused:<code>|error`, detail
`scope=… tx=…`), `link.scope_attach`. Never contains call arguments or results.

## Inbound limits (#19) — behaviour, no endpoint

Checked before any blob fetch, in order: link Active on chain **and** in the node's mirror
(else 4) → `payload_size ≤ EMBASSY_MAX_BLOB_BYTES` (3) → `EMBASSY_LINK_RPM` JobCreated per
peer per sliding minute (30), `EMBASSY_MAX_OPEN_PER_PEER` (8), `EMBASSY_MAX_OPEN_INBOUND` (64),
`EMBASSY_PEER_BYTES_PER_HOUR` (256 MiB) (2) → duplicate blob (8) → key (6). Open caps and the
byte budget count only **admitted** jobs (`admitted_at`), so a flood rejected early cannot fill
another peer's room. embassy-jobs-tq concurrency: `EMBASSY_JOBS_MAX_ACTIVITIES` /
`EMBASSY_JOBS_MAX_WORKFLOW_TASKS` (16/16). Blob endpoint guards:
`EMBASSY_BLOB_GUARD=memory|db|redis` (replay guard fails closed, rate limit falls back to
in-process), `EMBASSY_BLOB_RPM` (120 per wallet per minute).
