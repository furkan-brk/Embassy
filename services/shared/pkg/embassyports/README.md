# embassyports — Embassy subsystem contracts (F-FND-02)

The 22 interfaces of **SDD Section 4** (`docs/mimari/embassy/kaynak/SDD_Embassy_v3.pdf`,
Table 13) with the SDD's interface names, method names and parameters
(Tables 14–35), plus three subsystem-internal interfaces (`IRepairPrompt`,
`IFileStore`, `IBlobStore`), which the SDD mentions but does not repeat in
Section 4. That makes 25 Go interfaces: 22 from the SDD and 3 internal.

- `ports.go`: interfaces. `types.go`: DTOs, typed errors and the HTTP endpoint
  tables (standard library only).
- `sdd_test.go` locks every interface's method set to the SDD. A change there
  is a change to the SDD and needs this file updated in the same PR.
- `mocks/`: function-field mocks, generated with `go generate ./pkg/embassyports/`.
  The `internal/genmocks` test fails when the committed mocks are stale.
- To change a signature, open a PR with 2 approvals (`.github/CODEOWNERS`) and
  regenerate the mocks in the same PR (plan §9).
- DTO names drop the SDD's `DTO` suffix, so `AgreementSummaryDTO` becomes
  `AgreementSummary`. Where the plan's table row already carries the same
  fields, the SDD name is a type alias: `AgreementRecord` and
  `AgreementState` are `Agreement`, and `EnvelopeStatus` is `Envelope`.

## Ownership (plan §3.2)

| Interface | Subsystem | Consumers | Owner |
|---|---|---|---|
| IDashboardAPI, ISSEStream | gateway | presentation | Arda |
| IMCPAdminService, IMCPToolCaller | mcptool | gateway; execution, MCP clients | Furkan |
| IAgreement, IFederation, IAgreementState, IToolScopeVerifier, IPeerAPI | federation | gateway; execution, delivery; mcptool; remote nodes | Furkan |
| IRunTrigger, IDraftValidator, IRepairPrompt, ILoreIngestion | execution | gateway; delivery | Yiğit |
| IApprovalQueue, IOutboxService, IInboundEnvelope | delivery | execution, gateway; federation | Yiğit |
| IChainRegistry, IChainAnchorService, IChainCheckpoints, IFinalizedEvents | chain | federation, delivery, storage | Furkan |
| IAuditLog, IRepository, IKeyringVault | storage | everyone | Yiğit / Furkan |
| IFileStore, IBlobStore (F-STO-04) | storage | delivery, federation | Furkan |

## Implementations

"Implemented" means there is a compile-time `var _ embassyports.IX = …`
assertion in the named file. "Mock only" means only `mocks/` implements it
today; the existing code in the last column is what the owner wires next.

| Interface | Implementation | SDD methods not wired yet | Existing code to wire |
|---|---|---|---|
| IDashboardAPI | mock only | — | `mcpbase-service/gateway.DashboardRouter` (routes: `DefaultRouteMatrix`; `gateway/sdd_endpoints_test.go` checks Table 14) |
| ISSEStream | mock only | StreamEvents | `gateway.SSEEventBroker` serves HTTP SSE; a `StreamEvents` adapter over `AuditPort.Subscribe` is F-GW-05 |
| IMCPAdminService | `toolgate.AdminPort` (`mcpbase-service/toolgate/admin_port.go`) | — | the dashboard keeps its map-shaped `gateway.MCPAdminPort` over the same `toolgate.Gate` |
| IMCPToolCaller | `toolgate.Caller` (`mcpbase-service/toolgate/caller.go`) | — | wired into `embassy.Runner.ToolCaller` by `cmd/mcpbase` (`wireToolCaller`) |
| IAgreement | `embassyfed.AgreementPort` (`embassyfed/agreement_port.go`) | — | officer signatures are passed as `PackOfficerAuth(sig, deadline)` (73 bytes): the EIP-712 signature needs its deadline (ADR-K02, ADR-K19) |
| IFederation | node: `federationPort` (`mcpbase-service/cmd/mcpbase/node_federation_port.go`) | — | pairing + directory from `embassyfed`, links + jobs from `embassyjobs` (`LinksService`, `JobsService`, `NodeEngine`) without Temporal; link id is `out:<wallet>` / `in:<wallet>` |
| IAgreementState | `embassyfed.StatePort` (`embassyfed/state.go`) | — | — |
| IToolScopeVerifier | local runs: `embassy.ScopeVerifier` (`mcpbase-service/embassy/scope.go`); remote jobs: `embassyjobs.ScopeVerifier` (`embassyjobs/ports.go`) | — | the node's verifier answers `JobID` through its `Jobs` field (nil on a node that runs no remote jobs: refused) |
| IPeerAPI | `embassyfed.Service` (`embassyfed/service.go`) | — | — |
| IRunTrigger | mock only | all | `mcpbase-service/embassy.Runner` |
| IDraftValidator | mock only | all | `shared/pkg/llm.ValidateReportJSON/CSV`, `canon.ReportContentHash` |
| ILoreIngestion | `embassyfed.Service` (`embassyfed/local_lore.go`) | — | the index is local to the requester node; it does not need `lore-service` |
| IApprovalQueue | mock only | all | `mcpbase-service/embassy` approval (`approval.go`) |
| IOutboxService | `embassy.OutboxPort` (`mcpbase-service/embassy/outbox_port.go`) | — | — |
| IInboundEnvelope | mock only | HandleInboundEnvelope | `embassyfed` `report.deliver` handler (`reports.go`) |
| IChainRegistry | reads: `chain.RegistryPort`; node: `chaintq.ChainRegistryPort` (`chaintq/jobs_port.go`, `SubmitLinkOrJob` queued on the single signer) | RegisterNode, UpdateNode, SubmitProposal, SubmitDecision, SubmitCancellation → `ErrNotImplemented` on purpose | the SDD DTOs have no field for the EIP-712 deadline / owner signature the contracts require: agreement writes go through `IChainAnchorService.SubmitAgreement`, registry writes through the setup wizard (ADR-K19) |
| IChainAnchorService | `chaintq.AnchorPort` (`chaintq/anchor_port.go`) | — | one FIFO single-signer queue (`embassy_chain_tasks`) for agreement, anchor, receipt, dispute and — on the node — link and job writes |
| IChainCheckpoints | `embassydb.ChainCheckpoints` (`LastFinalized`/`Advance`; develop form — SDD `AnchorAuditHead`/`ListOnChainEvents` not on this port, audit anchoring is `embassydb.AuditAnchorer`) | `chaintq.Listener` | — |
| IFinalizedEvents | `chaintq.EventBus` (`shared/pkg/chaintq/eventbus.go`) | — | `GetCheckpoint` reads `Listener.LastProcessed` when `EventBus.Checkpoint` is set |
| IAuditLog | `embassydb.AuditPort` (`shared/pkg/embassydb/audit_port.go`) | — | — |
| IRepository | `embassydb.Repository` (`shared/pkg/embassydb/repo.go`) | — | — |
| IKeyringVault | `keyring.Vault` (`shared/pkg/keyring/keyring.go`) | — (`RotateKeys` in `keyring/rotation.go`) | — |
| IFileStore | `atomicfs.Store` | — | — |
| IBlobStore | `embassyblob.Store.Ports()` | — | — |

The concrete types keep their own wider API (`AuditLog.Append/Query/Verify`,
`Vault.MAC/PublicKey/Lock`, `RegistryPort.OwnerOf/IsOfficer`, `Service.CheckRunAllowed`
with typed errors). The node code uses that API directly; the ports are the
cross-subsystem contract.

## SDD'den sapmalar

Every place the code knowingly differs from SDD Section 4:

| SDD | Code | Why |
|---|---|---|
| Methods take no context | Every method that can block takes `ctx context.Context` first | Go convention: cancellation and deadlines |
| Methods report errors only through `Err...` | Methods return `(result, error)`. Refusals that the SDD gives as `Decision{allowed, reason}` / `ScopeDecisionDTO` are values, not errors | The SDD's "—" error column is kept: a refusal is not an error |
| `IDashboardAPI`, `IPeerAPI` are endpoint tables | Go interface with one method (`Handler`, `HandlePeerMessage`), plus `DashboardEndpoints` / `PeerEndpoints` | They are HTTP APIs (SDD §4 intro) |
| `POST /api/v1/admin/mcp` (Table 14) | Mounted at `POST /admin/mcp` (`cmd/mcpbase/main.go`) | It is the terminal client's local surface with its own token, outside the session-token dashboard |
| `/peer/v1/pairing/request`, `/pairing/accept`, `/agreements`, `/agreements/{id}/status`, `/reports` (Table 22) | One `POST /peer/v1/messages`, multiplexed by `kind`: `pair.request`, `pair.accept`, `pair.reject`, `pair.revoke`, `agreement.terms`, `agreement.change_request`, `report.deliver` (`embassyfed/server.go`) | One signed envelope verifier for every message. Agreement status changes come from finalized chain events (K-10) instead of a status message |
| `SharedSecret(ephemeralPublicKey)` | Same, always with the envelope key | — |
| `Sign(purpose, digest)` purposes PeerRequest, Envelope, Export, Session | `PurposePeerSigning` covers peer requests and exports; `PurposeSession` is HMAC; Envelope is X25519 (agreement, not signing) | ADR-K01: one key per purpose; the export is signed with the node's peer key so a peer can check it |
| `UnsealNodeKey` returns a `KeyringHandle` | The vault itself is the handle; the method returns only `error` | No second object to leak |
| `IFinalizedEvents.Subscribe` returns a `channel` | Also returns a cancel func | So a subscriber can stop |
| `CallerContext{runId \| jobId}` | Also `AgreementID`, `PeerWallet` (optional) | Narrows the check when the caller knows them |
| Typed errors | Extra: `ErrKeyNotFound`, `ErrNotOfficer`, `ErrRunLimitReached`, `ErrSchemaTooNew`, `ErrNotImplemented` | Used by the vault, officer checks, the run limit, migrations and mocks |
| `ClassifyTool(…, agentAllowed)` lets an Administrator explicitly allow a Confidential tool for agents | `toolgate.AdminPort.ClassifyTool` refuses Confidential + agentAllowed (`ErrToolNotAllowed`); the class must be lowered first (audited `TOOL_CLASSIFIED`) | Stricter default-deny (FR-M4, NFR-X5): an operator cannot open personal-data tools to agents without re-classifying them |
| `TestTool(toolId, sampleArgs)` | The port cannot test a Confidential tool; the dashboard's `confirm_confidential` flow can. Arguments that break the input schema are an `*toolgate.ArgsError` (paths + kinds) and nothing is sent (UC-04 4.0.E1) | The SDD method has no confirmation parameter |
| `ImportOpenAPISpec` imports the selected operations | The port imports every operation of a NEW service with its suggested class; for an existing service it records a pending resync diff and returns it unapplied. The dashboard previews first and lets the operator pick operations and classes (UC-03 steps 4–7) | The port has no selection parameter; nothing is applied silently on an existing service |
| `ToolExecutionResultDTO.content` | `Content` is the tool's text as a JSON string (`toolgate.ContentText` decodes it) | Tool results are text (MCP `TextContent`); the node does not re-parse upstream JSON |

## Typed errors

`types.go` lists the SDD errors in table order (`ErrUnauthorized` …
`ErrSealed`), then the extras. The gateway maps them to error catalogue
codes, so they never reach a client as free text.
