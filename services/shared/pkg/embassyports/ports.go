// Package embassyports holds the Embassy subsystem contracts (F-FND-02, plan
// §3 and §9): one Go interface per SDD Section 4 interface, with the same
// name, plus the DTOs and typed errors they exchange.
//
// Contract-first (plan §9): the owner of a subsystem implements the
// interface; everyone else codes against it and a hand-written mock
// (package embassyports/mocks) until the real implementation lands, then
// wiring is a one-line change. Changing a signature needs a PR with two
// approvals and the regenerated mocks in the same PR (go generate).
//
// Names follow the plan's diagram and table (§3.2). Method signatures were
// derived from the plan text and the existing code because SDD Section 4 is
// not in the repository; they have NOT been compared with the SDD. See
// README.md for the mapping to existing code.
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

// ─────────────────────────────────────────────── presentation (gateway)

// IDashboardAPI is the node's REST surface (plan §6.1); implemented by
// mcpbase-service/gateway.DashboardRouter.
type IDashboardAPI interface {
	Handler() http.Handler
}

// ISSEStream is the live event stream (plan §6.2, F-GW-05); implemented by
// gateway.SSEEventBroker.
type ISSEStream interface {
	// ServeEvents streams events the caller is allowed to see, resuming after
	// Last-Event-ID when present.
	ServeEvents(w http.ResponseWriter, r *http.Request)
}

// ─────────────────────────────────────────────── MCP tool layer (Furkan)

// IMCPToolCaller runs a tool for an agent or a remote job (plan §3.7,
// F-MCP-04/07): scope is checked first, the call is traced by digest only.
type IMCPToolCaller interface {
	ListTools(ctx context.Context, scope ScopeContext) ([]ToolInfo, error)
	CallTool(ctx context.Context, scope ScopeContext, name string, args json.RawMessage) (ToolResult, error)
}

// IMCPAdminService is the operator's tool catalogue (F-MCP-02/03/05).
type IMCPAdminService interface {
	ImportSpec(ctx context.Context, req ImportRequest) (ImportReport, error)
	ListCatalog(ctx context.Context) ([]ToolInfo, error)
	SetToolPolicy(ctx context.Context, toolID string, class DataClass, agentEnabled bool) error
	// TestTool returns a masked preview (≤ 2 KB) that is never stored.
	TestTool(ctx context.Context, toolID string, args json.RawMessage) (ToolPreview, error)
}

// ─────────────────────────────────────────────── federation (Furkan)

// IAgreement is the agreement lifecycle seen from the dashboard (F-FED-05..08).
type IAgreement interface {
	Propose(ctx context.Context, in ProposeAgreement) (Agreement, error)
	Decide(ctx context.Context, agreementID string, d AgreementDecision) (Agreement, error)
	Get(ctx context.Context, agreementID string) (Agreement, error)
	List(ctx context.Context, f AgreementFilter) ([]Agreement, error)
}

// IFederation is peer pairing and the peer directory (F-FED-03, F-FED-11).
type IFederation interface {
	Pair(ctx context.Context, req PairRequest) (Peer, error)
	GetPeer(ctx context.Context, wallet string) (Peer, error)
	ListPeers(ctx context.Context) ([]Peer, error)
	RevokePeer(ctx context.Context, wallet string) error
}

// IAgreementState answers "may this happen now?" for execution and delivery
// (F-FED-09, ADR-K05).
type IAgreementState interface {
	GetAgreement(ctx context.Context, agreementID string) (Agreement, error)
	// CheckRunAllowed: Active, validUntil > now, runs_approved +
	// runs_pending_delivery < maxRuns. Returns ErrAgreementNotActive or
	// ErrRunLimitReached.
	CheckRunAllowed(ctx context.Context, agreementID string, now time.Time) error
	CheckDeliveryAllowed(ctx context.Context, agreementID string, now time.Time) error
}

// IToolScopeVerifier says whether a tool is inside the agreed scope of a run
// or a remote job (F-FED-17).
type IToolScopeVerifier interface {
	IsToolInScope(ctx context.Context, scope ScopeContext, toolName string) (bool, error)
}

// IPeerAPI receives a signed message from another node (F-FED-01, /peer/v1).
type IPeerAPI interface {
	HandlePeerMessage(ctx context.Context, msg PeerMessage) (PeerAck, error)
}

// ─────────────────────────────────────────────── execution (Yiğit)

// IRunTrigger starts agent runs (F-EXE-02..04).
type IRunTrigger interface {
	Trigger(ctx context.Context, assignmentID string, mode RunMode, note string) (runID string, err error)
	DryRun(ctx context.Context, assignmentID string) (DryRunResult, error)
}

// IDraftValidator checks a report draft against its template (F-EXE-05/06).
type IDraftValidator interface {
	Validate(ctx context.Context, templateHash string, body []byte) (ValidationResult, error)
}

// IRepairPrompt builds the single repair turn's instruction from value-free
// violations (F-EXE-07).
type IRepairPrompt interface {
	BuildRepairPrompt(violations []Violation) string
}

// ILoreIngestion adds an accepted inbound report to the receiver's Lore
// (F-EXE-10).
type ILoreIngestion interface {
	Ingest(ctx context.Context, agreementID, reportID string, body []byte) error
	Remove(ctx context.Context, reportID string) error
}

// ─────────────────────────────────────────────── delivery (Yiğit)

// IApprovalQueue holds drafts until an Officer decides (F-DLV-01..03).
type IApprovalQueue interface {
	Enqueue(ctx context.Context, r Report) error
	ListPending(ctx context.Context) ([]Report, error)
	GetReport(ctx context.Context, reportID string) (Report, error)
	// Decide verifies the Officer's signature (F-DLV-02) before recording.
	Decide(ctx context.Context, d ApprovalDecision) error
}

// IOutboxService is the reliable send queue (F-DLV-06/08).
type IOutboxService interface {
	ListEnvelopes(ctx context.Context, f EnvelopeFilter) ([]Envelope, error)
	RetryEnvelope(ctx context.Context, envelopeID string) error
}

// IInboundEnvelope accepts a report sent by a peer (F-DLV-07).
type IInboundEnvelope interface {
	Receive(ctx context.Context, env InboundEnvelope) (Receipt, error)
}

// ─────────────────────────────────────────────── chain (Furkan)

// IChainRegistry reads the finalized EmbassyRegistry projection (F-CHN-01/05).
type IChainRegistry interface {
	OwnerOf(ctx context.Context, node string) (string, error)
	IsOfficer(ctx context.Context, node, wallet string) (bool, error)
	Node(ctx context.Context, node string) (NodeRecord, error)
}

// IChainAnchorService queues chain writes through the single signer
// (F-CHN-02/05): every call returns a task id, not a receipt.
type IChainAnchorService interface {
	SubmitAgreement(ctx context.Context, tx AgreementTx) (taskID string, err error)
	AnchorReport(ctx context.Context, req AnchorRequest) (taskID string, err error)
	ConfirmReceipt(ctx context.Context, agreementID, reportID string) (taskID string, err error)
	DisputeReport(ctx context.Context, agreementID, reportID, computedHash string) (taskID string, err error)
	TaskStatus(ctx context.Context, taskID string) (ChainTask, error)
	GetAnchoredHash(ctx context.Context, agreementID, reportID string) (AnchorRecord, error)
}

// IChainCheckpoints stores the listener's position (F-CHN-04).
type IChainCheckpoints interface {
	LastFinalized(ctx context.Context, chainID uint64) (uint64, error)
	Advance(ctx context.Context, chainID, block uint64) error
}

// IFinalizedEvents publishes decoded events from finalized blocks (K-10).
type IFinalizedEvents interface {
	Subscribe(ctx context.Context, f EventFilter) (<-chan ChainEvent, func())
}

// ─────────────────────────────────────────────── storage (Furkan / Yiğit)

// IAuditLog is the hash-chained, append-only audit log (F-STO-06..09).
type IAuditLog interface {
	Append(ctx context.Context, rec AuditRecord) (AuditEntry, error)
	Query(ctx context.Context, q AuditQuery) ([]AuditEntry, error)
	Verify(ctx context.Context, fromIdx, toIdx int64) (AuditVerifyResult, error)
	Export(ctx context.Context, q AuditQuery) ([]byte, error)
	Subscribe(ctx context.Context) (<-chan AuditEntry, func())
}

// IRepository is the single gate to the database (F-STO-03): every write
// happens inside WithTx; versioned aggregates fail with ErrConflict on a
// stale version.
type IRepository interface {
	WithTx(ctx context.Context, fn func(tx RepoTx) error) error
}

// RepoTx exposes the aggregate repositories bound to one transaction.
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
// the stored value with the new Version.
type AggregateRepo[T any] interface {
	Get(ctx context.Context, id string) (T, error)
	Save(ctx context.Context, v T) (T, error)
	List(ctx context.Context, limit int) ([]T, error)
}

// IKeyringVault holds the node's private keys sealed under a passphrase
// (F-STO-05). Keys never leave it: callers ask it to sign, MAC or agree.
type IKeyringVault interface {
	Unlock(ctx context.Context, passphrase []byte) error
	Lock()
	Unlocked() bool
	// PublicKey returns the public half for an asymmetric purpose.
	PublicKey(purpose KeyPurpose) ([]byte, error)
	Sign(purpose KeyPurpose, msg []byte) ([]byte, error)
	MAC(purpose KeyPurpose, msg []byte) ([]byte, error)
	SharedSecret(purpose KeyPurpose, peerPublic []byte) ([]byte, error)
	// SignTransaction signs a 32-byte transaction digest with the node's
	// secp256k1 wallet key (65-byte [R‖S‖V] signature).
	SignTransaction(digest [32]byte) ([]byte, error)
}

// IFileStore is crash-safe file storage (F-STO-04): writes go temp → fsync →
// rename, names are validated against path traversal.
type IFileStore interface {
	Write(ctx context.Context, name string, data []byte) error
	Read(ctx context.Context, name string) ([]byte, error)
	List(ctx context.Context, prefix string) ([]string, error)
	Delete(ctx context.Context, name string) error
}

// IBlobStore holds encrypted envelopes for peer download (F-STO-04/10). The
// store never sees plaintext.
type IBlobStore interface {
	Put(ctx context.Context, blobID [32]byte, kind string, envelope []byte) error
	Get(ctx context.Context, blobID [32]byte) ([]byte, error)
	Delete(ctx context.Context, blobID [32]byte) error
	SweepExpired(ctx context.Context, now time.Time) (int, error)
}
