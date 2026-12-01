// Package embassyports holds the Embassy subsystem contracts (F-FND-02, plan
// §3 and §9): one Go interface per SDD Section 4 interface (Table 13), with
// the same interface name, the same method names and the parameters of SDD
// Tables 14–35, plus the DTOs and typed errors they exchange.
//
// Source: docs/embassy/kaynak/SDD_Embassy_v3.pdf, Section 4. The DTO names
// drop the SDD's "DTO" suffix (AgreementSummaryDTO → AgreementSummary).
// Every deviation from the SDD is listed in README.md under "SDD'den
// sapmalar"; there must be none that is not listed there.
//
// Contract-first (plan §9): the owner of a subsystem implements the
// interface; everyone else codes against it and the generated mock
// (package embassyports/mocks) until the real implementation lands, then
// wiring is a one-line change. Changing a signature needs a PR with two
// approvals (CODEOWNERS) and the regenerated mocks in the same PR
// (go generate).
//
// IRepairPrompt, IFileStore and IBlobStore are subsystem-internal interfaces
// (the SDD names them in Figures 5–10 and Table 34 but does not repeat them
// in Section 4); they live here so two subsystems can share them.
//
// The package depends only on the standard library so any service can import
// it without pulling another subsystem.
package embassyports

//go:generate go run ./internal/genmocks -in ports.go -out mocks/mocks.go

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// ─────────────────────────────────────────────── 4.1 EmbassyAPIGateway

// IDashboardAPI is the node's HTTPS REST API under /api/v1 (SDD Table 14).
// It is an HTTP API: failures are HTTP status codes, not typed errors. The
// endpoints are listed in DashboardEndpoints; routes not listed there are
// thin facades over IAgreement, IFederation, IMCPAdminService, IRunTrigger,
// IApprovalQueue and IOutboxService. Implemented by
// mcpbase-service/gateway.DashboardRouter.
type IDashboardAPI interface {
	Handler() http.Handler
}

// ISSEStream is the server-sent event stream (SDD Table 15). Events come
// from IAuditLog.Subscribe so no subsystem depends on the gateway.
type ISSEStream interface {
	// StreamEvents streams run progress, approval requests and delivery
	// status, resuming after lastEventID after a reconnect (FR-W4). The
	// returned func stops the stream. Errors: ErrUnauthorized.
	StreamEvents(ctx context.Context, lastEventID string) (<-chan NodeEvent, func(), error)
}

// ─────────────────────────────────────────────── 4.2 MCPToolSubsystem

// IMCPAdminService is the administrator's tool catalogue (SDD Table 16).
type IMCPAdminService interface {
	// ImportOpenAPISpec turns each selected OpenAPI 3.x / Swagger 2.0
	// operation into a tool; baseURI passes the SSRF guard (FR-M1, NFR-E5).
	// Errors: ErrSpecParse, ErrSSRFBlocked.
	ImportOpenAPISpec(ctx context.Context, source SpecSource, baseURI string, auth ServiceAuth) (ImportResult, error)
	// DiscoverServices proposes import candidates inside ALLOWED_TOOL_CIDRS;
	// it never imports (FR-M2, NFR-X7). Errors: ErrRangeNotAllowed.
	DiscoverServices(ctx context.Context, cidrs []string, useDocker bool) ([]CandidateSpec, error)
	// ListTools lists tools with their data class and agent flag.
	ListTools(ctx context.Context, filter ToolFilter) ([]ToolDefinition, error)
	// ClassifyTool sets the data class; confidential tools stay blocked for
	// agents unless agentAllowed (FR-M4). Errors: ErrToolNotFound.
	ClassifyTool(ctx context.Context, toolID string, dataClass DataClass, agentAllowed bool) (ToolDefinition, error)
	// TestTool returns status, latency and a ≤ 2 KB preview that is never
	// stored (FR-M5). Errors: ErrToolNotFound, ErrUpstream.
	TestTool(ctx context.Context, toolID string, sampleArgs json.RawMessage) (ToolTestResult, error)
}

// IMCPToolCaller lists and calls allow-listed tools (SDD Table 17); generic
// MCP clients reach it through JSON-RPC 2.0 at /mcp.
type IMCPToolCaller interface {
	// ListAllowedTools returns only the assignment's allow-list (NFR-X5).
	// Errors: ErrAssignmentNotFound.
	ListAllowedTools(ctx context.Context, assignmentID string) ([]ToolDefinition, error)
	// CallTool checks scope through IToolScopeVerifier, passes the SSRF guard
	// and records only the result digest (FR-M6, FR-M7, FR-E4).
	// Errors: ErrToolDenied, ErrSSRFBlocked, ErrUpstreamTimeout.
	CallTool(ctx context.Context, runID, toolID string, args json.RawMessage) (ToolExecutionResult, error)
}

// ─────────────────────────────────────────────── 4.3 ContractAndFederation

// IAgreement is templates and the agreement life cycle (SDD Table 18).
type IAgreement interface {
	// CreateTemplate validates the JSON Schema (Draft 2020-12) or CSV column
	// spec and computes templateHash with JCS (FR-A1). Errors:
	// ErrInvalidSchema.
	CreateTemplate(ctx context.Context, in TemplateInput) (TemplateRecord, error)
	// ProposeAgreement computes termsHash, queues proposeAgreement through
	// IChainRegistry and sends the full terms to the peer (FR-A2–A4).
	// Errors: ErrPeerUntrusted, ErrTermsInvalid.
	ProposeAgreement(ctx context.Context, in ProposeAgreement) (AgreementRecord, error)
	// DecideAgreement checks the received terms against the on-chain
	// termsHash and queues accept or reject (FR-A5). Errors:
	// ErrTermsMismatch, ErrExpired.
	DecideAgreement(ctx context.Context, agreementID string, decision DecisionKind, officerSig []byte) (TxTicket, error)
	// WithdrawOrCancel withdraws a Proposed agreement (requester) or requests
	// cancellation of an Active one (either party) (FR-A6). Errors:
	// ErrInvalidState.
	WithdrawOrCancel(ctx context.Context, agreementID string, officerSig []byte) (TxTicket, error)
	// ListAgreements: status, counterparty, validity, runs used and
	// transaction hashes (FR-A8).
	ListAgreements(ctx context.Context, filter AgreementFilter) (Page[AgreementSummary], error)
}

// IFederation is pairing, the node directory, tool links and remote jobs
// (SDD Table 19).
type IFederation interface {
	// PairPeer starts pairing with the node at endpoint (FR-N5). Errors:
	// ErrPeerUnreachable, ErrSignatureInvalid.
	PairPeer(ctx context.Context, endpoint string) (PeerLink, error)
	// ConfirmPairing confirms a pending pairing after verifying the wallet
	// signature over the node public key (FR-N5). Errors:
	// ErrPeerUnreachable, ErrSignatureInvalid.
	ConfirmPairing(ctx context.Context, peerWallet string) (PeerLink, error)
	// RevokePeer makes the peer untrusted at once. Errors: ErrPeerNotFound.
	RevokePeer(ctx context.Context, peerWallet string) error
	// ListDirectory returns active nodes of the on-chain directory, marking
	// those with an active link (FR-F1). Errors: ErrRPCUnavailable.
	ListDirectory(ctx context.Context) ([]NodeDirectoryEntry, error)
	// ProposeToolLink registers only the scope hash on-chain (FR-F2).
	ProposeToolLink(ctx context.Context, peerWallet string, toolIDs []string) (LinkRecord, error)
	// DecideToolLink names the expected scope hash on acceptance (FR-F2).
	// Errors: ErrScopeMismatch.
	DecideToolLink(ctx context.Context, linkID string, decision DecisionKind, expectedScopeHash string) (LinkRecord, error)
	// GrantTools lets the provider grant or withdraw tools unilaterally
	// (FR-F3). Errors: ErrInvalidState.
	GrantTools(ctx context.Context, linkID string, toolIDs []string) (LinkRecord, error)
	// RevokeLink: either party may revoke (FR-F3). Errors: ErrInvalidState.
	RevokeLink(ctx context.Context, linkID string) (LinkRecord, error)
	// DispatchJob encrypts the request for the receiver key, stores it as a
	// blob and registers only hash, blob id and size on-chain (FR-F4).
	// Errors: ErrLinkInactive, ErrToolOutOfScope.
	DispatchJob(ctx context.Context, linkID, toolID string, args json.RawMessage) (JobRecord, error)
}

// IAgreementState answers run and delivery permission checks for execution
// and delivery (SDD Table 20). A refusal is a Decision with Allowed=false
// and a reason; the error return is only for failures to answer.
type IAgreementState interface {
	// GetAgreement returns status, validity, maximum and used runs and
	// conditions. Errors: ErrNotFound.
	GetAgreement(ctx context.Context, agreementID string) (AgreementState, error)
	// CheckRunAllowed: Active, inside the validity window and below the run
	// limit (FR-A7, FR-E2).
	CheckRunAllowed(ctx context.Context, agreementID string, now time.Time) (Decision, error)
	// CheckDeliveryAllowed: agreement active, template and version match,
	// size within limit (FR-D6, FR-H5).
	CheckDeliveryAllowed(ctx context.Context, agreementID, templateHash string, size int) (Decision, error)
}

// IToolScopeVerifier is the Protection Proxy check of SDD §3.5 (Table 21).
type IToolScopeVerifier interface {
	// IsToolInScope: for a local run, the tool is on the assignment
	// allow-list of an active agreement; for a remote job, the tool is in the
	// effective scope (agreed ∩ granted) of the current link version (FR-F3,
	// NFR-X5).
	IsToolInScope(ctx context.Context, caller CallerContext, toolID string) (ScopeDecision, error)
}

// IPeerAPI is the signed node-to-node HTTPS API (SDD Table 22): /peer/v1 on
// port 9443 and /v1/blobs on port 8098; endpoints in PeerEndpoints. It is an
// HTTP API: failures are HTTP status codes. HandlePeerMessage receives one
// /peer/v1 request after the PeerRestServer verified the sender node id,
// timestamp (±2 min), nonce and Ed25519 signature (NFR-X2, NFR-E2).
type IPeerAPI interface {
	HandlePeerMessage(ctx context.Context, msg PeerMessage) (PeerAck, error)
}

// ─────────────────────────────────────────────── 4.4 ExecutionAndValidation

// IRunTrigger is agent binding and run triggering (SDD Table 23); the
// CronScheduler uses it internally.
type IRunTrigger interface {
	// BindAgent: administrator, agreement Active, tools allowed for agents
	// (FR-E1). Errors: ErrAgreementNotActive, ErrToolNotAllowed.
	BindAgent(ctx context.Context, in BindAgentInput) (Assignment, error)
	// TriggerAssignment needs IAgreementState.CheckRunAllowed; at most one
	// queued trigger per assignment (NFR-P5); runs the bounded tool loop
	// (FR-E2–E5). Errors: ErrQuotaExhausted, ErrTriggerQueued.
	TriggerAssignment(ctx context.Context, assignmentID string, mode RunMode) (RunExecution, error)
	// GetRunStatus: turns, repairs, status and latency. Errors: ErrNotFound.
	GetRunStatus(ctx context.Context, runID string) (RunStatus, error)
}

// IDraftValidator is schema and egress validation and the canonical hash
// (SDD Table 24).
type IDraftValidator interface {
	// ValidateDraft validates the schema and applies the egress policy:
	// forbidden fields, PII patterns, minimum group size, maximum size
	// (FR-E6, FR-E7, NFR-L1). Errors: ErrTemplateNotFound.
	ValidateDraft(ctx context.Context, draft []byte, templateHash string) (ValidationReport, error)
	// CanonicalHash is JCS canonical form and SHA-256 (FR-E8), hex.
	// Errors: ErrNotCanonicalizable.
	CanonicalHash(report []byte) (string, error)
}

// IRepairPrompt builds the single repair turn's instruction from value-free
// violations (F-EXE-07). Internal to ExecutionAndValidation (SDD §4 intro).
type IRepairPrompt interface {
	BuildRepairPrompt(violations []Violation) string
}

// ILoreIngestion adds and removes verified reports in Lore (SDD Table 25).
type ILoreIngestion interface {
	// ChunkVerifiedReport splits a verified report along its structure and
	// attaches agreement id, report hash and date (FR-D7, FR-D8). Errors:
	// ErrNotVerified, ErrLoreDisabled, ErrLoreUnavailable.
	ChunkVerifiedReport(ctx context.Context, reportID, agreementID string) (ChunkingResult, error)
	// RemoveReportFromLore removes the chunks; the report stays (FR-D8).
	// Errors: ErrNotFound.
	RemoveReportFromLore(ctx context.Context, reportID string) error
}

// ─────────────────────────────────────────────── 4.5 ApprovalAndDelivery

// IApprovalQueue is the human approval queue (SDD Table 26).
type IApprovalQueue interface {
	// EnqueueDraft sets pending_approval and notifies officers (FR-H1,
	// FR-H4). Errors: ErrInvalidState.
	EnqueueDraft(ctx context.Context, reportID string) error
	// GetPendingDrafts: content, validation and egress results, tool-call
	// trace and content hash (FR-H2). Errors: ErrForbidden.
	GetPendingDrafts(ctx context.Context, page int) (Page[ReportReview], error)
	// SubmitApprovalDecision verifies the EIP-191 signature over
	// (contentHash, agreementId, decision, timestamp) (FR-H3); an approval
	// queues AnchorReport and then the outbox (FR-D1). Errors:
	// ErrSignatureInvalid, ErrReportVoid, ErrForbidden.
	SubmitApprovalDecision(ctx context.Context, reportID string, decision ApprovalKind, sig OfficerSignature) (DecisionAck, error)
	// VoidExpired marks pending reports void whose agreement has expired
	// (FR-H5) and returns how many.
	VoidExpired(ctx context.Context) (int, error)
}

// IOutboxService is outbox monitoring and manual retry (SDD Table 27).
type IOutboxService interface {
	// ListEnvelopes: attempts, next attempt time and status.
	ListEnvelopes(ctx context.Context, filter EnvelopeFilter) (Page[EnvelopeStatus], error)
	// RetryEnvelope resets the attempt counter of a dead envelope (FR-D3).
	// Errors: ErrInvalidState.
	RetryEnvelope(ctx context.Context, envelopeID string) error
}

// IInboundEnvelope verifies received report envelopes (SDD Table 28).
type IInboundEnvelope interface {
	// HandleInboundEnvelope detects duplicates by idempotency key, decrypts,
	// checks IAgreementState.CheckDeliveryAllowed, validates the schema
	// through IDraftValidator and compares the recomputed hash with
	// IChainAnchorService.GetAnchoredHash; it acknowledges only valid
	// deliveries (FR-D4–D6). Errors: ErrHashMismatch, ErrSchemaInvalid,
	// ErrNotForAgreement.
	HandleInboundEnvelope(ctx context.Context, envelope EncryptedEnvelope, senderNodeID string) (ReceiptAck, error)
}

// ─────────────────────────────────────────────── 4.6 BlockchainSubsystem
//
// Every transaction method only persists a task in chain_tasks and returns a
// TxTicket; the SingleSignerChainWorker sends it and the outcome arrives
// through IFinalizedEvents (NFR-R4).

// IChainRegistry is node, agreement, link and job transactions and views
// (SDD Table 29).
type IChainRegistry interface {
	// RegisterNode / UpdateNode need the keyring unsealed (FR-N2). Errors:
	// ErrRPCUnavailable, ErrReverted.
	RegisterNode(ctx context.Context, in NodeRegistration) (TxTicket, error)
	UpdateNode(ctx context.Context, in NodeRegistration) (TxTicket, error)
	// SubmitProposal calls proposeAgreement (FR-A3). Errors: ErrReverted.
	SubmitProposal(ctx context.Context, in ProposalTx) (TxTicket, error)
	// SubmitDecision calls acceptAgreement or rejectAgreement (FR-A5).
	SubmitDecision(ctx context.Context, agreementID string, decision DecisionKind, officerSigOrReason []byte) (TxTicket, error)
	// SubmitCancellation calls cancelAgreement or requestCancellation (FR-A6).
	SubmitCancellation(ctx context.Context, agreementID string, kind CancellationKind) (TxTicket, error)
	// SubmitLinkOrJob is a link or job transaction on EmbassyJobs.sol
	// (FR-F2–F5).
	SubmitLinkOrJob(ctx context.Context, op LinkOrJobOp) (TxTicket, error)
	// GetNode / GetAgreement are read-only contract views. Errors:
	// ErrRPCUnavailable, ErrNotFound.
	GetNode(ctx context.Context, nodeID string) (NodeRecord, error)
	GetAgreement(ctx context.Context, agreementID string) (AgreementOnChain, error)
}

// IChainAnchorService is report anchoring, receipt and dispute (SDD Table 30).
type IChainAnchorService interface {
	// AnchorReport: approved report, agreement Active (FR-D1). Errors:
	// ErrReverted.
	AnchorReport(ctx context.Context, agreementID, reportID, contentHash string) (TxTicket, error)
	// ConfirmReceipt: requester, hash verified (FR-D5). Errors:
	// ErrAlreadyConfirmed, ErrReverted.
	ConfirmReceipt(ctx context.Context, agreementID, reportID string) (TxTicket, error)
	// DisputeReport: requester, hash mismatch (FR-D5). Errors:
	// ErrNotAnchored.
	DisputeReport(ctx context.Context, agreementID, reportID, computedHash string) (TxTicket, error)
	// GetAnchoredHash is the read-only view used for inbound verification.
	GetAnchoredHash(ctx context.Context, agreementID, reportID string) (Anchor, error)
}

// IChainCheckpoints is audit head anchoring and on-chain event lists (SDD
// Table 31).
type IChainCheckpoints interface {
	// AnchorAuditHead: index larger than the last anchored one; every 100
	// entries or 24 hours (FR-U5). Errors: ErrReverted, ErrRPCUnavailable.
	AnchorAuditHead(ctx context.Context, index uint64, headHash string) (TxTicket, error)
	// ListOnChainEvents: finalized events of this node's agreements for the
	// cross-check (FR-U4).
	ListOnChainEvents(ctx context.Context, fromBlock, toBlock uint64) ([]ChainEvent, error)
}

// IFinalizedEvents publishes finalized contract events (SDD Table 32).
type IFinalizedEvents interface {
	// Subscribe delivers each event of a finalized block exactly once per
	// (chainId, txHash, logIndex) (NFR-R4, NFR-E3). Empty eventTypes means
	// all. The returned func unsubscribes.
	Subscribe(ctx context.Context, eventTypes []string) (<-chan ChainEvent, func())
	// GetCheckpoint returns the last processed finalized block.
	GetCheckpoint(ctx context.Context) (uint64, error)
}

// ─────────────────────────────────────────────── 4.7 AuditAndStorage

// IAuditLog is the append-only, hash-chained audit log (SDD Table 33). It
// deliberately has no update or delete operation (FR-U7).
type IAuditLog interface {
	// AppendAuditEntry computes payloadHash, links prevHash and flushes
	// before returning (FR-U1, FR-U2, NFR-R2). Payloads hold identifiers and
	// hashes only. Errors: ErrStorageFull (the operation fails closed).
	AppendAuditEntry(ctx context.Context, eventType, actor string, payloadRefs map[string]string) (AuditEntry, error)
	// VerifyAuditIntegrity recomputes the chain and reports the first broken
	// index (FR-U3, FR-U4, NFR-P4). Errors: ErrIntegrityBroken.
	VerifyAuditIntegrity(ctx context.Context, r AuditRange) (IntegrityReport, error)
	// QueryEntries is the filterable viewer (FR-U6). Errors: ErrForbidden.
	QueryEntries(ctx context.Context, filter AuditFilter) (Page[AuditEntry], error)
	// ExportSigned is the Ed25519-signed export (FR-U6). Errors:
	// ErrForbidden.
	ExportSigned(ctx context.Context, r AuditRange) (SignedExport, error)
	// Subscribe feeds the SSE broker and notifications. Empty eventTypes
	// means all; the returned func unsubscribes.
	Subscribe(ctx context.Context, eventTypes []string) (<-chan AuditEntry, func())
}

// IRepository is transactional typed data access (SDD Table 34): every write
// happens inside WithTx; versioned aggregates fail with ErrConflict on a
// stale version. BlobStore.Put/Get/Delete of Table 34 is IBlobStore.
type IRepository interface {
	// WithTx runs fn in one ACID transaction and commits with fsync (NFR-R2).
	// Errors: ErrConflict, ErrStorageFull.
	WithTx(ctx context.Context, fn func(tx RepoTx) error) error
}

// RepoTx exposes the <Aggregate>Repository of Table 34 bound to one
// transaction.
type RepoTx interface {
	Agreements() AggregateRepo[Agreement]
	Reports() AggregateRepo[Report]
	Envelopes() AggregateRepo[Envelope]
	Runs() AggregateRepo[Run]
	ChainTasks() AggregateRepo[ChainTask]
	Officers() AggregateRepo[Officer]
}

// AggregateRepo is Get/Save/List over one aggregate. Save inserts when
// Version is 0 and otherwise updates WHERE version = in.Version; it returns
// the stored value with the new Version. Errors: ErrNotFound, ErrConflict.
type AggregateRepo[T any] interface {
	Get(ctx context.Context, id string) (T, error)
	Save(ctx context.Context, v T) (T, error)
	List(ctx context.Context, limit int) ([]T, error)
}

// IKeyringVault unseals the node keys and signs without exporting them (SDD
// Table 35). Callers get signatures or derived secrets, never a key.
type IKeyringVault interface {
	// UnsealNodeKey derives the Argon2id KEK and unseals the keys into
	// memory (NFR-X4). Errors: ErrPassphraseIncorrect.
	UnsealNodeKey(ctx context.Context, passphrase []byte) error
	// Sign signs digest with the key of the given purpose: Ed25519, or HMAC
	// for PurposeSession. Errors: ErrSealed.
	Sign(purpose KeyPurpose, digest []byte) ([]byte, error)
	// SharedSecret is X25519 key agreement for opening envelopes. Errors:
	// ErrSealed.
	SharedSecret(ephemeralPublicKey []byte) ([]byte, error)
	// SignTransaction signs a 32-byte transaction digest with the wallet key
	// (65-byte [R‖S‖V]); used only by the SingleSignerChainWorker. Errors:
	// ErrSealed.
	SignTransaction(digest [32]byte) ([]byte, error)
	// RotateKeys creates a new key version and queues updateNode; returns the
	// new key version. Errors: ErrSealed.
	RotateKeys(ctx context.Context, reason RotationReason) (int, error)
}

// IFileStore is crash-safe file storage (F-STO-04): writes go temp → fsync →
// rename, names are validated against path traversal. Internal (Table 34
// storage helper).
type IFileStore interface {
	Write(ctx context.Context, name string, data []byte) error
	Read(ctx context.Context, name string) ([]byte, error)
	List(ctx context.Context, prefix string) ([]string, error)
	Delete(ctx context.Context, name string) error
}

// IBlobStore is Table 34's BlobStore: encrypted envelopes for peer download
// (F-STO-04/10). The store never sees plaintext. Errors: ErrStorageFull.
type IBlobStore interface {
	Put(ctx context.Context, blobID [32]byte, kind string, envelope []byte) error
	Get(ctx context.Context, blobID [32]byte) ([]byte, error)
	Delete(ctx context.Context, blobID [32]byte) error
	SweepExpired(ctx context.Context, now time.Time) (int, error)
}
