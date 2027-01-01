// Data types, typed errors and endpoint tables used by the interfaces in
// ports.go.

package embassyports

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
)

// Typed errors of SDD Section 4, in table order, plus the few the code
// needs beyond it (marked). Each maps to an error catalogue code at the edge
// (gateway.ErrCode*), never to free text.
var (
	// Table 15 ISSEStream
	ErrUnauthorized = errors.New("embassy: unauthorized")
	// Table 16 IMCPAdminService
	ErrSpecParse       = errors.New("embassy: OpenAPI spec could not be parsed")
	ErrSSRFBlocked     = errors.New("embassy: address blocked by the SSRF guard")
	ErrRangeNotAllowed = errors.New("embassy: range is outside ALLOWED_TOOL_CIDRS")
	ErrToolNotFound    = errors.New("embassy: tool not found")
	ErrUpstream        = errors.New("embassy: upstream service error")
	// Table 17 IMCPToolCaller
	ErrAssignmentNotFound = errors.New("embassy: assignment not found")
	ErrToolDenied         = errors.New("embassy: tool is not allowed for this run")
	ErrUpstreamTimeout    = errors.New("embassy: upstream service timed out")
	// Table 18 IAgreement
	ErrInvalidSchema = errors.New("embassy: template schema is invalid")
	ErrPeerUntrusted = errors.New("embassy: peer is not trusted")
	ErrTermsInvalid  = errors.New("embassy: agreement terms are invalid")
	ErrTermsMismatch = errors.New("embassy: terms hash mismatch")
	ErrExpired       = errors.New("embassy: expired")
	ErrInvalidState  = errors.New("embassy: operation not allowed in the current state")
	// Table 19 IFederation
	ErrPeerUnreachable  = errors.New("embassy: peer is unreachable")
	ErrSignatureInvalid = errors.New("embassy: signature is invalid")
	ErrPeerNotFound     = errors.New("embassy: peer not found")
	ErrRPCUnavailable   = errors.New("embassy: chain RPC unavailable")
	ErrScopeMismatch    = errors.New("embassy: scope hash mismatch")
	ErrLinkInactive     = errors.New("embassy: tool link is not active")
	ErrToolOutOfScope   = errors.New("embassy: tool is outside the agreed scope")
	// Table 20 IAgreementState
	ErrNotFound = errors.New("embassy: not found")
	// Table 23 IRunTrigger
	ErrAgreementNotActive = errors.New("embassy: agreement is not active")
	ErrToolNotAllowed     = errors.New("embassy: tool is not allowed for agents")
	ErrQuotaExhausted     = errors.New("embassy: run quota exhausted")
	ErrTriggerQueued      = errors.New("embassy: a trigger is already queued for this assignment")
	// Table 24 IDraftValidator
	ErrTemplateNotFound   = errors.New("embassy: template not found")
	ErrNotCanonicalizable = errors.New("embassy: report cannot be canonicalized")
	// Table 25 ILoreIngestion
	ErrNotVerified     = errors.New("embassy: report is not verified")
	ErrLoreDisabled    = errors.New("embassy: Lore is disabled for this agreement")
	ErrLoreUnavailable = errors.New("embassy: Lore is unavailable")
	// Table 26 IApprovalQueue
	ErrForbidden  = errors.New("embassy: forbidden")
	ErrReportVoid = errors.New("embassy: report is void")
	// Table 28 IInboundEnvelope
	ErrHashMismatch    = errors.New("embassy: content hash mismatch")
	ErrSchemaInvalid   = errors.New("embassy: report does not match the template schema")
	ErrNotForAgreement = errors.New("embassy: envelope does not belong to this agreement")
	// Table 29–31 BlockchainSubsystem
	ErrReverted         = errors.New("embassy: transaction reverted")
	ErrAlreadyConfirmed = errors.New("embassy: report receipt already confirmed")
	ErrNotAnchored      = errors.New("embassy: report is not anchored")
	// Table 33–34 AuditAndStorage
	ErrStorageFull     = errors.New("embassy: storage full")
	ErrIntegrityBroken = errors.New("embassy: audit chain integrity broken")
	ErrConflict        = errors.New("embassy: concurrent update (stale version)")
	// Table 35 IKeyringVault
	ErrPassphraseIncorrect = errors.New("embassy: passphrase incorrect")
	ErrSealed              = errors.New("embassy: keyring vault is sealed")

	// Beyond the SDD (README "SDD'den sapmalar").
	ErrVaultLocked     = errors.New("embassy: keyring vault is locked")
	ErrKeyNotFound     = errors.New("embassy: no key for this purpose")
	ErrNotOfficer      = errors.New("embassy: signer is not an active officer")
	ErrRunLimitReached = errors.New("embassy: run limit reached")
	ErrSchemaTooNew    = errors.New("embassy: database schema is newer than this binary")
	ErrNotImplemented  = errors.New("embassy: not implemented (contract-first mock)")
)

// ─── shared

// Page is the SDD's Page<T>: one page of a paginated list (NFR-P2). Next is
// the cursor for the following page, empty on the last one.
type Page[T any] struct {
	Items []T    `json:"items"`
	Next  string `json:"next,omitempty"`
}

// TxTicket is TxTicketDTO: a queued chain_tasks row, not a receipt (§4.6).
type TxTicket struct {
	TaskID string `json:"task_id"`
	Kind   string `json:"kind"`
	Status string `json:"status"`
	TxHash string `json:"tx_hash,omitempty"`
}

// Decision is the SDD's Decision{allowed, reason} (Table 20).
type Decision struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason,omitempty"`
}

// DecisionKind is the SDD's Accept|Reject parameter (Tables 18, 19, 29).
type DecisionKind string

const (
	DecisionAccept DecisionKind = "accept"
	DecisionReject DecisionKind = "reject"
)

// Endpoint is one route of an HTTP-API interface (IDashboardAPI, IPeerAPI).
type Endpoint struct {
	Method string
	Path   string
}

// DashboardEndpoints are the IDashboardAPI routes of SDD v4 Table 14.
var DashboardEndpoints = []Endpoint{
	{http.MethodPost, "/api/v1/auth/nonce"},
	{http.MethodPost, "/api/v1/auth/verify"},
	{http.MethodGet, "/api/v1/health"},
	{http.MethodGet, "/api/v1/agreements"},
	{http.MethodGet, "/api/v1/approvals"},
	{http.MethodPost, "/admin/mcp"},
	{http.MethodGet, "/api/v1/audit"},
	{http.MethodPost, "/api/v1/audit/export"},
	{http.MethodGet, "/api/v1/notifications"},
	{http.MethodPost, "/api/v1/dungeon-master/turns"},
}

// PeerEndpoints are the IPeerAPI routes of SDD v4 Table 22.
var PeerEndpoints = []Endpoint{
	{http.MethodPost, "/peer/v1/messages"},
	{http.MethodGet, "/peer/v1/health"},
	{http.MethodGet, "/peer/v1/links/{from}/{to}/scope"},
	{http.MethodGet, "/v1/blobs/{blobId}"},
}

// ─── 4.1 gateway

// NodeEvent is NodeEventDTO, one SSE event.
type NodeEvent struct {
	ID   string          `json:"id"`
	Type string          `json:"type"` // run | approval | delivery | ...
	Ts   int64           `json:"ts"`
	Data json.RawMessage `json:"data"`
}

// ─── 4.2 tool layer

// DataClass is a tool's sensitivity.
type DataClass string

const (
	DataPublic       DataClass = "public"
	DataInternal     DataClass = "internal"
	DataConfidential DataClass = "confidential"
)

// SpecSource is the SDD's File|URL import source: exactly one is set.
type SpecSource struct {
	URL  string `json:"url,omitempty"`
	Body []byte `json:"-"`
}

// ServiceAuth names how the node authenticates to the upstream service. The
// secret itself stays in the keyring; SecretRef only names it.
type ServiceAuth struct {
	Kind      string `json:"kind"` // none | bearer | header | basic
	Header    string `json:"header,omitempty"`
	SecretRef string `json:"secret_ref,omitempty"`
}

// ImportResult is ImportResultDTO.
type ImportResult struct {
	Added   []string          `json:"added"`
	Changed []string          `json:"changed"`
	Removed []string          `json:"removed"`
	Skipped map[string]string `json:"skipped"` // operation → reason
}

// CandidateSpec is CandidateSpecDTO, a discovered service to import.
type CandidateSpec struct {
	BaseURI string `json:"base_uri"`
	SpecURL string `json:"spec_url"`
	Title   string `json:"title,omitempty"`
	Source  string `json:"source"` // cidr | docker
}

// ToolFilter is ToolFilterDTO.
type ToolFilter struct {
	DataClass    DataClass `json:"data_class,omitempty"`
	AgentAllowed *bool     `json:"agent_allowed,omitempty"`
	Query        string    `json:"query,omitempty"`
}

// ToolDefinition is McpToolDefinitionDTO.
type ToolDefinition struct {
	ToolID       string          `json:"tool_id"`
	Name         string          `json:"name"`
	Description  string          `json:"description"`
	InputSchema  json.RawMessage `json:"input_schema"`
	DataClass    DataClass       `json:"data_class"`
	AgentAllowed bool            `json:"agent_allowed"`
}

// ToolTestResult is ToolTestResultDTO: the preview is masked and never
// stored.
type ToolTestResult struct {
	Status    int    `json:"status"`
	LatencyMs int64  `json:"latency_ms"`
	Preview   string `json:"preview"` // ≤ 2 KB, masked
	Truncated bool   `json:"truncated"`
	Bytes     int    `json:"bytes"`
}

// ToolExecutionResult is ToolExecutionResultDTO. Content goes to the
// caller's memory only; Trace is what may be stored.
type ToolExecutionResult struct {
	Content json.RawMessage `json:"content"`
	IsError bool            `json:"is_error"`
	Trace   ToolTrace       `json:"trace"`
}

// ToolTrace is digest-only (plan §4 agent_runs.tool_trace): no raw values.
type ToolTrace struct {
	Seq          int    `json:"seq"`
	Tool         string `json:"tool"`
	ArgHash      string `json:"arg_hash"`
	ResultDigest string `json:"result_digest"`
	Bytes        int    `json:"bytes"`
	Err          string `json:"err,omitempty"`
	Ms           int64  `json:"ms"`
}

// ─── 4.3 federation

// AgreementStatus is where an agreement stands.
type AgreementStatus string

const (
	AgreementProposed  AgreementStatus = "proposed"
	AgreementActive    AgreementStatus = "active"
	AgreementRejected  AgreementStatus = "rejected"
	AgreementCancelled AgreementStatus = "cancelled"
	AgreementExpired   AgreementStatus = "expired"
)

// Agreement mirrors plan §4 report_agreements. It is also the SDD's
// AgreementRecordDTO and AgreementStateDTO (status, validity, maximum and
// used runs, conditions).
type Agreement struct {
	AgreementID        string          `json:"agreement_id"`
	LocalRole          string          `json:"local_role"` // requester | provider
	CounterpartyWallet string          `json:"counterparty_wallet"`
	RequesterWallet    string          `json:"requester_wallet"`
	ProviderWallet     string          `json:"provider_wallet"`
	TemplateHash       string          `json:"template_hash"`
	Terms              json.RawMessage `json:"terms"`
	TermsHash          string          `json:"terms_hash"`
	ValidFrom          int64           `json:"valid_from"`  // unix ms
	ValidUntil         int64           `json:"valid_until"` // unix ms
	MaxRuns            int             `json:"max_runs"`
	RunsApproved       int             `json:"runs_approved"`
	RunsConfirmed      int             `json:"runs_confirmed"`
	Status             AgreementStatus `json:"status"`
	Version            int64           `json:"version"`
}

// AgreementRecord is AgreementRecordDTO.
type AgreementRecord = Agreement

// AgreementState is AgreementStateDTO.
type AgreementState = Agreement

// TemplateInput is CreateTemplate's parameters (Table 18).
type TemplateInput struct {
	Name            string          `json:"name"`
	Format          string          `json:"format"` // json | csv
	Schema          json.RawMessage `json:"schema"`
	Aggregation     json.RawMessage `json:"aggregation,omitempty"`
	ForbiddenFields []string        `json:"forbidden_fields,omitempty"`
	// TemplateID names the template across versions ("" = slug of Name);
	// Example is the record the definition is checked against (FR-A1,
	// UC-06); MaxBytes caps one report (0 = 1 MiB).
	TemplateID string          `json:"template_id,omitempty"`
	Example    json.RawMessage `json:"example,omitempty"`
	MaxBytes   int             `json:"max_bytes,omitempty"`
}

// TemplateRecord is TemplateRecordDTO.
type TemplateRecord struct {
	TemplateHash string `json:"template_hash"`
	Name         string `json:"name"`
	Format       string `json:"format"`
	Version      int    `json:"version"`
	CreatedAt    int64  `json:"created_at"`
}

// ProposeAgreement is ProposeAgreement's parameters (peerWallet,
// templateRef, terms, officerSig).
type ProposeAgreement struct {
	CounterpartyWallet string          `json:"counterparty_wallet"`
	TemplateHash       string          `json:"template_hash"`
	Terms              json.RawMessage `json:"terms"`
	ValidUntil         int64           `json:"valid_until"`
	MaxRuns            int             `json:"max_runs"`
	OfficerSignature   []byte          `json:"officer_signature"`
}

// AgreementFilter is AgreementFilterDTO: counterparty, status or date.
type AgreementFilter struct {
	Status       AgreementStatus `json:"status,omitempty"`
	Counterparty string          `json:"counterparty,omitempty"`
	From         time.Time       `json:"from,omitempty"`
	To           time.Time       `json:"to,omitempty"`
	Cursor       string          `json:"cursor,omitempty"`
	Limit        int             `json:"limit,omitempty"`
}

// AgreementSummary is AgreementSummaryDTO.
type AgreementSummary struct {
	AgreementID        string          `json:"agreement_id"`
	CounterpartyWallet string          `json:"counterparty_wallet"`
	Status             AgreementStatus `json:"status"`
	ValidUntil         int64           `json:"valid_until"`
	MaxRuns            int             `json:"max_runs"`
	RunsApproved       int             `json:"runs_approved"`
	TxHashes           []string        `json:"tx_hashes,omitempty"`
}

// PeerLink is PeerLinkDTO, the pairing state with one node.
type PeerLink struct {
	Wallet     string `json:"wallet"`
	NodeID     string `json:"node_id"`
	Endpoint   string `json:"endpoint"`
	TrustState string `json:"trust_state"` // pending | trusted | revoked | rejected
}

// NodeDirectoryEntry is NodeDirectoryEntryDTO.
type NodeDirectoryEntry struct {
	Node       NodeRecord `json:"node"`
	LinkActive bool       `json:"link_active"`
	Paired     bool       `json:"paired"`
}

// LinkRecord is LinkRecordDTO, one tool link version.
type LinkRecord struct {
	LinkID     string   `json:"link_id"`
	PeerWallet string   `json:"peer_wallet"`
	Direction  string   `json:"direction"` // outgoing | incoming
	ScopeHash  string   `json:"scope_hash"`
	Agreed     []string `json:"agreed"`
	Granted    []string `json:"granted"`
	Version    int      `json:"version"`
	Status     string   `json:"status"` // proposed | active | revoked | rejected
}

// JobRecord is JobRecordDTO.
type JobRecord struct {
	JobID       string   `json:"job_id"`
	LinkID      string   `json:"link_id"`
	ToolID      string   `json:"tool_id"`
	RequestHash string   `json:"request_hash"`
	BlobID      string   `json:"blob_id"`
	Size        int      `json:"size"`
	Status      string   `json:"status"`
	Ticket      TxTicket `json:"ticket"`
}

// CallerContext is the SDD's CallerContext{runId | jobId}: exactly one of
// RunID and JobID is set. AgreementID and PeerWallet narrow the check when
// known.
type CallerContext struct {
	AgreementID string `json:"agreement_id,omitempty"`
	RunID       string `json:"run_id,omitempty"`
	JobID       string `json:"job_id,omitempty"`
	PeerWallet  string `json:"peer_wallet,omitempty"`
}

// ScopeDecision is ScopeDecisionDTO.
type ScopeDecision struct {
	InScope bool   `json:"in_scope"`
	Reason  string `json:"reason,omitempty"`
}

// PeerMessage is a verified /peer/v1 request (signature already checked).
type PeerMessage struct {
	FromNode  string          `json:"from_node"`
	MessageID string          `json:"message_id"`
	Kind      string          `json:"kind"`
	Body      json.RawMessage `json:"body"`
}

// PeerAck is the Ack of Table 22.
type PeerAck struct {
	MessageID string `json:"message_id"`
	Accepted  bool   `json:"accepted"`
	Reason    string `json:"reason,omitempty"`
	// Code is a machine-readable refusal code (e.g. TERMS_MISMATCH);
	// empty for accepted messages and plain refusals.
	Code string `json:"code,omitempty"`
}

// ─── 4.4 execution

// RunMode says what started a run.
type RunMode string

const (
	RunScheduled RunMode = "scheduled"
	RunManual    RunMode = "manual"
	RunDryRun    RunMode = "dryrun"
	RunRerun     RunMode = "rerun"
)

// BindAgentInput is BindAgent's parameters (agreementId, prompt,
// toolAllowList, maxTurns, cron).
type BindAgentInput struct {
	AgreementID   string   `json:"agreement_id"`
	Prompt        string   `json:"prompt"`
	ToolAllowList []string `json:"tool_allow_list"`
	MaxTurns      int      `json:"max_turns"`
	Cron          string   `json:"cron,omitempty"`
}

// Assignment is AssignmentDTO.
type Assignment struct {
	AssignmentID  string   `json:"assignment_id"`
	AgreementID   string   `json:"agreement_id"`
	ToolAllowList []string `json:"tool_allow_list"`
	MaxTurns      int      `json:"max_turns"`
	Cron          string   `json:"cron,omitempty"`
	Enabled       bool     `json:"enabled"`
}

// RunExecution is RunExecutionDTO. Violations is filled for a dry run.
type RunExecution struct {
	RunID      string      `json:"run_id"`
	Mode       RunMode     `json:"mode"`
	Status     string      `json:"status"`
	Tools      []string    `json:"tools,omitempty"`
	Violations []Violation `json:"violations,omitempty"`
}

// RunStatus is RunStatusDTO.
type RunStatus struct {
	RunID     string `json:"run_id"`
	Status    string `json:"status"`
	Turns     int    `json:"turns"`
	Repairs   int    `json:"repairs"`
	LatencyMs int64  `json:"latency_ms"`
	Reason    string `json:"reason,omitempty"`
}

// Run mirrors plan §4 agent_runs.
type Run struct {
	RunID        string      `json:"run_id"`
	AssignmentID string      `json:"assignment_id"`
	Mode         RunMode     `json:"mode"`
	Model        string      `json:"model"`
	Status       string      `json:"status"`
	Reason       string      `json:"reason,omitempty"`
	Turns        int         `json:"turns"`
	Repairs      int         `json:"repairs"`
	StartedAt    int64       `json:"started_at"`
	EndedAt      int64       `json:"ended_at"`
	ToolTrace    []ToolTrace `json:"tool_trace"`
	Version      int64       `json:"version"`
}

// Violation is value-free (path + kind), safe to log and to send to a model.
type Violation struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
}

// ValidationReport is ValidationReportDTO.
type ValidationReport struct {
	OK          bool        `json:"ok"`
	Violations  []Violation `json:"violations"`
	ContentHash string      `json:"content_hash,omitempty"`
}

// ChunkingResult is ChunkingResultDTO.
type ChunkingResult struct {
	ReportID string `json:"report_id"`
	Chunks   int    `json:"chunks"`
	LoreID   string `json:"lore_id,omitempty"`
}

// ─── 4.5 delivery

// Report mirrors plan §4 reports.
type Report struct {
	ReportID      string          `json:"report_id"`
	AgreementID   string          `json:"agreement_id"`
	RunID         string          `json:"run_id"`
	BodyCanonical []byte          `json:"-"`
	ContentHash   string          `json:"content_hash"`
	Validation    json.RawMessage `json:"validation,omitempty"`
	Status        string          `json:"status"`
	CreatedAt     int64           `json:"created_at"`
	Version       int64           `json:"version"`
}

// ReportReview is ReportReviewDTO: what an Officer sees before deciding.
type ReportReview struct {
	Report     Report           `json:"report"`
	Validation ValidationReport `json:"validation"`
	ToolTrace  []ToolTrace      `json:"tool_trace"`
}

// ApprovalKind is the SDD's Approve|Reject|RejectRerun.
type ApprovalKind string

const (
	ApprovalApprove     ApprovalKind = "approve"
	ApprovalReject      ApprovalKind = "reject"
	ApprovalRejectRerun ApprovalKind = "reject_rerun"
)

// OfficerSignature is the EIP-191 signature over (contentHash, agreementId,
// decision, timestamp) and the values needed to verify it.
type OfficerSignature struct {
	Wallet     string `json:"wallet"`
	Timestamp  int64  `json:"timestamp"` // unix ms, part of the signed message
	ReasonCode string `json:"reason_code,omitempty"`
	Signature  []byte `json:"signature"`
}

// DecisionAck is DecisionAckDTO.
type DecisionAck struct {
	ReportID string       `json:"report_id"`
	Decision ApprovalKind `json:"decision"`
	Status   string       `json:"status"`
	Ticket   *TxTicket    `json:"ticket,omitempty"` // set on approve (AnchorReport)
}

// Envelope mirrors plan §4 outbox_envelopes. It is also the SDD's
// EnvelopeStatusDTO (attempts, next attempt time, status).
type Envelope struct {
	EnvelopeID     string `json:"envelope_id"`
	ReportID       string `json:"report_id"`
	IdempotencyKey string `json:"idempotency_key"`
	BlobPath       string `json:"-"` // sealed envelope in the file store
	ExpiresAt      int64  `json:"expires_at"`
	Attempts       int    `json:"attempts"`
	NextAttemptAt  int64  `json:"next_attempt_at"`
	LastError      string `json:"last_error,omitempty"`
	Status         string `json:"status"` // pending | inflight | acked | dead
	Version        int64  `json:"version"`
}

// EnvelopeStatus is EnvelopeStatusDTO.
type EnvelopeStatus = Envelope

// EnvelopeFilter is EnvelopeFilterDTO.
type EnvelopeFilter struct {
	Status string `json:"status,omitempty"`
	Cursor string `json:"cursor,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}

// EncryptedEnvelope is EncryptedEnvelopeDTO plus its idempotency key.
type EncryptedEnvelope struct {
	ReportID       string `json:"report_id"`
	AgreementID    string `json:"agreement_id"`
	IdempotencyKey string `json:"idempotency_key"`
	Ciphertext     []byte `json:"ciphertext"`
}

// ReceiptAck is ReceiptAckDTO.
type ReceiptAck struct {
	ReportID string    `json:"report_id"`
	Accepted bool      `json:"accepted"`
	Reason   string    `json:"reason,omitempty"`
	Ticket   *TxTicket `json:"ticket,omitempty"` // ConfirmReceipt or DisputeReport
}

// ─── 4.6 chain

// NodeRegistration is RegisterNode / UpdateNode's (nodeId, publicKeys,
// endpoint).
type NodeRegistration struct {
	NodeID       string `json:"node_id"`
	SignPubKey   string `json:"sign_pub_key"`
	EncPubKey    string `json:"enc_pub_key"`
	BlobEndpoint string `json:"blob_endpoint"`
	DisplayName  string `json:"display_name,omitempty"`
}

// ProposalTx is SubmitProposal's (agreementId, provider, templateHash,
// termsHash, validUntil).
type ProposalTx struct {
	AgreementID  string `json:"agreement_id"`
	Provider     string `json:"provider"`
	TemplateHash string `json:"template_hash"`
	TermsHash    string `json:"terms_hash"`
	ValidUntil   int64  `json:"valid_until"`
	MaxRuns      int    `json:"max_runs"`
	OfficerSig   []byte `json:"officer_sig"`
}

// CancellationKind is the SDD's Withdraw|Request.
type CancellationKind string

const (
	CancelWithdraw CancellationKind = "withdraw"
	CancelRequest  CancellationKind = "request"
)

// LinkOrJobOp is one EmbassyJobs.sol transaction (FR-F2–F5).
type LinkOrJobOp struct {
	Op      string          `json:"op"` // propose_link | accept_link | grant | revoke_link | submit_job | ...
	LinkID  string          `json:"link_id,omitempty"`
	JobID   string          `json:"job_id,omitempty"`
	Payload json.RawMessage `json:"payload"`
}

// NodeRecord is NodeRecordDTO.
type NodeRecord struct {
	Node         string `json:"node"`
	Owner        string `json:"owner"`
	EncPubKey    string `json:"enc_pub_key"`
	BlobEndpoint string `json:"blob_endpoint"`
	DisplayName  string `json:"display_name"`
	Frozen       bool   `json:"frozen"`
}

// AgreementOnChain is AgreementOnChainDTO.
type AgreementOnChain struct {
	AgreementID  string          `json:"agreement_id"`
	Requester    string          `json:"requester"`
	Provider     string          `json:"provider"`
	TemplateHash string          `json:"template_hash"`
	TermsHash    string          `json:"terms_hash"`
	ValidUntil   int64           `json:"valid_until"`
	MaxRuns      int             `json:"max_runs"`
	Status       AgreementStatus `json:"status"`
}

// AgreementTx is a signed agreement transaction (propose | decide) queued on
// the chain task queue by IChainAnchorService.SubmitAgreement.
type AgreementTx struct {
	Kind        string `json:"kind"` // propose | decide
	AgreementID string `json:"agreement_id"`
	Payload     []byte `json:"payload"`
	Signature   []byte `json:"signature"`
}

// AgreementTxPayload is the JSON body inside AgreementTx.Payload.
type AgreementTxPayload struct {
	Op           string `json:"op"`
	Provider     string `json:"provider,omitempty"`
	TemplateHash string `json:"template_hash,omitempty"`
	TermsHash    string `json:"terms_hash,omitempty"`
	ValidUntil   uint64 `json:"valid_until,omitempty"`
	MaxRuns      uint32 `json:"max_runs,omitempty"`
	ReasonHash   string `json:"reason_hash,omitempty"`
	Deadline     int64  `json:"deadline,omitempty"`
}

// AnchorRequest asks for a report's hash to be written on-chain.
type AnchorRequest struct {
	AgreementID       string `json:"agreement_id"`
	ReportID          string `json:"report_id"`
	ContentHash       string `json:"content_hash"`
	Deadline          int64  `json:"deadline,omitempty"`
	ApprovalSignature []byte `json:"approval_signature"`
}

// AnchorRecord is the on-chain anchor projection returned by GetAnchoredHash.
type AnchorRecord struct {
	ContentHash string `json:"content_hash"`
	BlockTime   uint64 `json:"block_time"`
}

// ChainTask mirrors plan §4 chain_tasks.
type ChainTask struct {
	TaskID    string `json:"task_id"`
	Kind      string `json:"kind"`
	RefID     string `json:"ref_id"`
	TxHash    string `json:"tx_hash,omitempty"`
	Attempts  int    `json:"attempts"`
	Status    string `json:"status"`
	Error     string `json:"error,omitempty"`
	CreatedAt int64  `json:"created_at"`
	Version   int64  `json:"version"`
}

// EventFilter selects finalized events by contract address and event name
// (empty = all).
type EventFilter struct {
	Contracts []string `json:"contracts,omitempty"`
	Events    []string `json:"events,omitempty"`
}

// ChainEvent is a finalized contract event (ContractEventDTO in the SDD).
type ChainEvent struct {
	ChainID     uint64          `json:"chain_id"`
	TxHash      string          `json:"tx_hash"`
	LogIndex    uint            `json:"log_index"`
	BlockNumber uint64          `json:"block_number"`
	Contract    string          `json:"contract"`
	Event       string          `json:"event"`
	Payload     json.RawMessage `json:"payload"`
}

// ─── 4.7 storage

// Officer mirrors plan §4 officers_and_roles.
type Officer struct {
	WalletAddr   string `json:"wallet_addr"`
	Role         string `json:"role"` // admin | officer | auditor
	DisplayName  string `json:"display_name"`
	FailedCount  int    `json:"failed_count"`
	BlockedUntil int64  `json:"blocked_until"`
	CreatedAt    int64  `json:"created_at"`
	Version      int64  `json:"version"`
}

// AuditRecord is AppendAuditEntry's (eventType, actor, payloadRefs) as one
// value, for the implementation's own API.
type AuditRecord struct {
	EventType   string            `json:"event_type"`
	Actor       string            `json:"actor"`
	PayloadRefs map[string]string `json:"payload_refs"`
}

// AuditEntry is AuditEntryDTO.
type AuditEntry struct {
	Idx         int64             `json:"idx"`
	Ts          int64             `json:"ts"`
	EventType   string            `json:"event_type"`
	Actor       string            `json:"actor"`
	PayloadRefs map[string]string `json:"payload_refs"`
	PrevHash    string            `json:"prev_hash"`
	EntryHash   string            `json:"entry_hash"`
}

// AuditFilter is AuditFilterDTO.
type AuditFilter struct {
	EventType  string    `json:"event_type,omitempty"`
	EventTypes []string  `json:"event_types,omitempty"` // any of these; empty = all
	Actor      string    `json:"actor,omitempty"`
	From       time.Time `json:"from,omitempty"`
	To         time.Time `json:"to,omitempty"`
	Limit      int       `json:"limit,omitempty"`
	Object     string    `json:"object,omitempty"`
	Descending bool      `json:"descending,omitempty"`
	// Text is the free search, see MatchesText. TextTypes are the event types
	// whose readable name matched it, which only the caller's language knows.
	Text      string   `json:"text,omitempty"`
	TextTypes []string `json:"text_types,omitempty"`
	// AfterIdx is exclusive in the requested direction (0 = start).
	AfterIdx int64 `json:"after_idx,omitempty"`
}

// MatchesObject uses the same exact, case-insensitive reference match for
// in-memory reads, persistent pages and signed exports.
func (q AuditFilter) MatchesObject(refs map[string]string) bool {
	if q.Object == "" {
		return true
	}
	for _, value := range refs {
		if strings.EqualFold(value, q.Object) {
			return true
		}
	}
	return false
}

// MatchesText reports whether Text is part of the event type, the actor, a
// reference value or a hash, ignoring case. "#12" finds entry 12.
func (q AuditFilter) MatchesText(e AuditEntry) bool {
	text := strings.ToLower(strings.TrimSpace(q.Text))
	if text == "" || slices.Contains(q.TextTypes, e.EventType) || text == fmt.Sprintf("#%d", e.Idx) {
		return true
	}
	for _, value := range []string{e.EventType, e.Actor, e.EntryHash, e.PrevHash} {
		if strings.Contains(strings.ToLower(value), text) {
			return true
		}
	}
	for _, value := range e.PayloadRefs {
		if strings.Contains(strings.ToLower(value), text) {
			return true
		}
	}
	return false
}

// AuditRange is RangeDTO, an inclusive index range; 0 means open.
type AuditRange struct {
	FromIdx int64 `json:"from_idx"`
	ToIdx   int64 `json:"to_idx"`
}

// IntegrityReport is IntegrityReportDTO.
type IntegrityReport struct {
	Valid          bool   `json:"valid"`
	CheckedCount   int64  `json:"checked_count"`
	FirstBrokenIdx *int64 `json:"first_broken_idx,omitempty"`
}

// SignedExport is SignedExportDTO: the entries (JSON or CSV) and an Ed25519
// signature over the JCS form of the manifest fields; checkable offline with
// the node public key (embassydb.VerifySignedExport).
type SignedExport struct {
	Format        string `json:"format"` // json | csv
	Count         int    `json:"count"`
	FirstIdx      int64  `json:"first_idx"`
	LastIdx       int64  `json:"last_idx"`
	HeadHash      string `json:"head_hash"`
	ContentSHA256 string `json:"content_sha256"`
	ExportedAt    int64  `json:"exported_at"`
	FormatVersion int    `json:"format_version"`
	Content       string `json:"content"`
	PublicKey     string `json:"public_key"` // Ed25519, base64
	Signature     string `json:"signature"`  // over JCS(manifest), base64
}

// KeyPurpose names one key inside the vault (ADR-K01: purposes never share
// a key). The SDD's Sign purposes PeerRequest|Envelope|Export|Session map to
// PurposePeerSigning (peer requests and exports), PurposeEnvelope and
// PurposeSession.
type KeyPurpose string

const (
	PurposePeerSigning KeyPurpose = "peer-ed25519"     // F-FED-01
	PurposeEnvelope    KeyPurpose = "envelope-x25519"  // F-DLV-04
	PurposeSession     KeyPurpose = "jwt-hmac"         // F-GW-02
	PurposeWallet      KeyPurpose = "wallet-secp256k1" // F-CHN-02
)

// RotationReason is the SDD's Scheduled|Compromised.
type RotationReason string

const (
	RotationScheduled   RotationReason = "scheduled"
	RotationCompromised RotationReason = "compromised"
)
