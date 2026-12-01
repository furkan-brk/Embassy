package embassyports

import (
	"encoding/json"
	"errors"
	"time"
)

// Typed errors shared across subsystems. Each maps to an error catalogue
// code at the edge (gateway.ErrCode*), never to free text.
var (
	ErrNotFound            = errors.New("embassy: not found")
	ErrConflict            = errors.New("embassy: concurrent update (stale version)")
	ErrPassphraseIncorrect = errors.New("embassy: passphrase incorrect")
	ErrVaultLocked         = errors.New("embassy: keyring vault is locked")
	ErrKeyNotFound         = errors.New("embassy: no key for this purpose")
	ErrTermsMismatch       = errors.New("embassy: terms hash mismatch")
	ErrNotOfficer          = errors.New("embassy: signer is not an active officer")
	ErrAgreementNotActive  = errors.New("embassy: agreement is not active")
	ErrRunLimitReached     = errors.New("embassy: run limit reached")
	ErrToolOutOfScope      = errors.New("embassy: tool is outside the agreed scope")
	ErrSchemaTooNew        = errors.New("embassy: database schema is newer than this binary")
	ErrNotImplemented      = errors.New("embassy: not implemented (contract-first mock)")
	ErrNotAnchored         = errors.New("embassy: report not anchored")
)

// ─── tool layer

type DataClass string

const (
	DataPublic       DataClass = "public"
	DataInternal     DataClass = "internal"
	DataConfidential DataClass = "confidential"
)

// ScopeContext names the run or remote job a tool call belongs to.
type ScopeContext struct {
	AgreementID string `json:"agreement_id,omitempty"`
	RunID       string `json:"run_id,omitempty"`
	JobID       string `json:"job_id,omitempty"`
	PeerWallet  string `json:"peer_wallet,omitempty"`
}

type ToolInfo struct {
	ToolID       string          `json:"tool_id"`
	Name         string          `json:"name"`
	Description  string          `json:"description"`
	InputSchema  json.RawMessage `json:"input_schema"`
	DataClass    DataClass       `json:"data_class"`
	AgentEnabled bool            `json:"agent_enabled"`
}

// ToolResult is returned to the caller; Trace is what may be stored.
type ToolResult struct {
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

type ImportRequest struct {
	SpecURL  string `json:"spec_url,omitempty"`
	SpecBody []byte `json:"-"`
	BaseURI  string `json:"base_uri"`
}

type ImportReport struct {
	Added   []string          `json:"added"`
	Changed []string          `json:"changed"`
	Removed []string          `json:"removed"`
	Skipped map[string]string `json:"skipped"` // operation → reason
}

type ToolPreview struct {
	Preview   string `json:"preview"` // ≤ 2 KB, masked
	Truncated bool   `json:"truncated"`
	Bytes     int    `json:"bytes"`
}

// ─── federation

type AgreementStatus string

const (
	AgreementProposed  AgreementStatus = "proposed"
	AgreementActive    AgreementStatus = "active"
	AgreementRejected  AgreementStatus = "rejected"
	AgreementCancelled AgreementStatus = "cancelled"
	AgreementExpired   AgreementStatus = "expired"
)

// Agreement mirrors plan §4 report_agreements.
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

type ProposeAgreement struct {
	CounterpartyWallet string          `json:"counterparty_wallet"`
	TemplateHash       string          `json:"template_hash"`
	Terms              json.RawMessage `json:"terms"`
	ValidUntil         int64           `json:"valid_until"`
	MaxRuns            int             `json:"max_runs"`
	OfficerSignature   []byte          `json:"officer_signature"`
}

type AgreementDecision struct {
	Decision         string `json:"decision"` // accept | reject | cancel | request_cancellation
	TermsHash        string `json:"terms_hash"`
	OfficerSignature []byte `json:"officer_signature"`
}

type AgreementFilter struct {
	Status AgreementStatus `json:"status,omitempty"`
	Limit  int             `json:"limit,omitempty"`
}

type Peer struct {
	Wallet     string `json:"wallet"`
	NodeID     string `json:"node_id"`
	Endpoint   string `json:"endpoint"`
	TrustState string `json:"trust_state"` // pending | trusted | revoked | rejected
}

type PairRequest struct {
	Wallet   string `json:"wallet"`
	Endpoint string `json:"endpoint"`
}

// PeerMessage is a verified /peer/v1 request (signature already checked).
type PeerMessage struct {
	FromNode  string          `json:"from_node"`
	MessageID string          `json:"message_id"`
	Kind      string          `json:"kind"`
	Body      json.RawMessage `json:"body"`
}

type PeerAck struct {
	MessageID string `json:"message_id"`
	Accepted  bool   `json:"accepted"`
	Reason    string `json:"reason,omitempty"`
}

// ─── execution

type RunMode string

const (
	RunScheduled RunMode = "scheduled"
	RunManual    RunMode = "manual"
	RunDryRun    RunMode = "dryrun"
	RunRerun     RunMode = "rerun"
)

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

type DryRunResult struct {
	OK        bool        `json:"ok"`
	Tools     []string    `json:"tools"`
	Violation []Violation `json:"violations"`
}

// Violation is value-free (path + kind), safe to log and to send to a model.
type Violation struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
}

type ValidationResult struct {
	OK         bool        `json:"ok"`
	Violations []Violation `json:"violations"`
}

// ─── delivery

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

type ApprovalDecision struct {
	ReportID      string `json:"report_id"`
	OfficerWallet string `json:"officer_wallet"`
	Decision      string `json:"decision"` // approve | reject | reject_rerun
	ReasonCode    string `json:"reason_code,omitempty"`
	SignedMessage []byte `json:"signed_message"`
	Signature     []byte `json:"signature"`
}

// Envelope mirrors plan §4 outbox_envelopes.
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

type EnvelopeFilter struct {
	Status string `json:"status,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}

type InboundEnvelope struct {
	ReportID       string `json:"report_id"`
	AgreementID    string `json:"agreement_id"`
	SenderNode     string `json:"sender_node"`
	IdempotencyKey string `json:"idempotency_key"`
	Ciphertext     []byte `json:"ciphertext"`
}

type Receipt struct {
	ReportID string `json:"report_id"`
	Accepted bool   `json:"accepted"`
	Reason   string `json:"reason,omitempty"`
}

// ─── chain

type NodeRecord struct {
	Node         string `json:"node"`
	Owner        string `json:"owner"`
	EncPubKey    string `json:"enc_pub_key"`
	BlobEndpoint string `json:"blob_endpoint"`
	DisplayName  string `json:"display_name"`
	Frozen       bool   `json:"frozen"`
}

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

type EventFilter struct {
	Contracts []string `json:"contracts,omitempty"`
	Events    []string `json:"events,omitempty"`
}

type ChainEvent struct {
	ChainID     uint64          `json:"chain_id"`
	TxHash      string          `json:"tx_hash"`
	LogIndex    uint            `json:"log_index"`
	BlockNumber uint64          `json:"block_number"`
	Contract    string          `json:"contract"`
	Event       string          `json:"event"`
	Payload     json.RawMessage `json:"payload"`
}

// ─── storage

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

type AuditRecord struct {
	EventType   string            `json:"event_type"`
	Actor       string            `json:"actor"`
	PayloadRefs map[string]string `json:"payload_refs"`
}

type AuditEntry struct {
	Idx         int64             `json:"idx"`
	Ts          int64             `json:"ts"`
	EventType   string            `json:"event_type"`
	Actor       string            `json:"actor"`
	PayloadRefs map[string]string `json:"payload_refs"`
	PrevHash    string            `json:"prev_hash"`
	EntryHash   string            `json:"entry_hash"`
}

type AuditQuery struct {
	EventType string    `json:"event_type,omitempty"`
	Actor     string    `json:"actor,omitempty"`
	From      time.Time `json:"from,omitempty"`
	To        time.Time `json:"to,omitempty"`
	Limit     int       `json:"limit,omitempty"`
	// AfterIdx pages forward: only entries with idx > AfterIdx (0 = start).
	AfterIdx int64 `json:"after_idx,omitempty"`
}

type AuditVerifyResult struct {
	Valid          bool   `json:"valid"`
	CheckedCount   int64  `json:"checked_count"`
	FirstBrokenIdx *int64 `json:"first_broken_idx,omitempty"`
}

// KeyPurpose names one key inside the vault (ADR-K01: purposes never share
// a key).
type KeyPurpose string

const (
	PurposePeerSigning KeyPurpose = "peer-ed25519"     // F-FED-01
	PurposeEnvelope    KeyPurpose = "envelope-x25519"  // F-DLV-04
	PurposeJWT         KeyPurpose = "jwt-hmac"         // F-GW-02
	PurposeWallet      KeyPurpose = "wallet-secp256k1" // F-CHN-02
)
