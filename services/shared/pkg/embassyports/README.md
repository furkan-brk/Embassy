# embassyports — Embassy subsystem contracts (F-FND-02)

23 interfaces named as in the plan's §3 diagram and §3.2 ownership table
(SDD Section 4). Method signatures come from the plan text and the existing
code; **they have not been compared with SDD Section 4**, which is not in the
repository. Close that gap when the SDD is available.

- `ports.go`: interfaces · `types.go`: DTOs and typed errors (standard library only).
- `mocks/`: function-field mocks, generated: `go generate ./pkg/embassyports/`.
  The `internal/genmocks` test fails when the committed mocks are stale.
- Changing a signature: PR + 2 approvals, regenerated mocks in the same PR (plan §9).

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

## Existing code → interface

Existing slices keep their names during the transition; they adopt the
interface as each subsystem is wired.

| Existing code | Interface | Status |
|---|---|---|
| `mcpbase-service/gateway.DashboardRouter` | IDashboardAPI | implemented (adapter: `Handler()`) |
| `mcpbase-service/gateway.SSEEventBroker` | ISSEStream | implemented (`ServeHTTP`) |
| `mcpbase-service/gateway.Ports.{Execution,Approval,Delivery,Audit}` | IRunTrigger, IApprovalQueue, IOutboxService, IAuditLog (dashboard-shaped) | partial: gateway ports return JSON maps for the REST layer; they will wrap these typed interfaces |
| `mcpbase-service/gateway.ChainRoleReader` | IChainRegistry (OwnerOf, IsOfficer) | subset; the full port is `shared/pkg/chain.RegistryPort` |
| `embassy-service/embassyjobs` `ScopeProvider` | IToolScopeVerifier | implemented (adapter: `embassyjobs.ScopeVerifier`, remote jobs) |
| `embassy-service/embassyjobs` `LocalToolRunner` | IMCPToolCaller | to map |
| `embassy-service/embassyjobs` `PeerReader` | IFederation (GetPeer) | subset |
| `shared/pkg/chain.EmbassyNodeReader` | IChainRegistry | implemented (adapter: `chain.RegistryPort`, finalized reads) |
| `shared/pkg/chaintq` `EmbassyJobsWriter`, `LinkWriter` | IChainAnchorService (job/link writes) | to extend with agreements (F-CHN-09) |
| `shared/pkg/chaintq.Listener` checkpoint | IChainCheckpoints, IFinalizedEvents | to map |
| `mcpbase-service/embassy.ReportSubmitter` (deliver.go) | IOutboxService (send side) | implemented (adapter: `embassy.OutboxPort` over the report store) |
| `shared/pkg/atomicfs.Store` | IFileStore | implemented (F-STO-04); `mcpbase-service/embassy.FileStore` and `embassyblob.DirStore` write through `atomicfs.WriteFile` |
| `shared/pkg/embassyblob.Store` | IBlobStore (`Store.Ports()`) | implemented (F-STO-04) |
| `shared/pkg/embassydb.Repository` | IRepository | implemented (F-STO-03): agreements, reports, envelopes, runs, chain tasks, officers |
| `shared/pkg/keyring.Vault` | IKeyringVault | implemented (F-STO-05); the gateway `SetupWizard`, JWT key, upstream credentials and registration signer all run on it |
| `mcpbase-service/embassy.Runner` | IRunTrigger, IRepairPrompt (`ensureSchemaCompliance`) | to map |
| `shared/pkg/llm.ValidateStructuredJSON`, `ValidateCSV` | IDraftValidator | building blocks |
| `shared/pkg/embassyfed.Service` | IPeerAPI, IAgreementState (+ pairing / templates / agreements, F-FED-01..10) | implemented (node: `cmd/mcpbase/node_fed.go`) |

## Typed errors

`ErrNotFound`, `ErrConflict`, `ErrPassphraseIncorrect`, `ErrVaultLocked`,
`ErrKeyNotFound`, `ErrTermsMismatch`, `ErrNotOfficer`, `ErrAgreementNotActive`,
`ErrRunLimitReached`, `ErrToolOutOfScope`, `ErrSchemaTooNew`,
`ErrNotImplemented` (mocks). The gateway maps them to error catalogue codes;
they never reach a client as free text.
