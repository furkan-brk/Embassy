// Cross-organisation jobs, their events, keys, scopes and blobs.

package models

import "time"

// Embassy cross-node jobs (E9 #17, docs/mimari/rfc/zincir-federasyonu.md §3.3/§5).
// Nothing in these tables is ever plaintext tool input or output: the only
// decrypted content a node keeps (an inbound job's call, an outbound job's
// result) sits in ContentEnc, sealed under a per-row data key that is itself
// sealed with the node KEK (EMBASSY_KEY_ENCRYPTION_KEY, not stored in the DB).
// Deleting the wrapped data key is the crypto-shred (ADR §10).

// Job directions.
const (
	EmbassyJobOut = "out" // this node sent the job (A)
	EmbassyJobIn  = "in"  // this node received the job (B)
)

// Local job states. The on-chain JobState is kept separately in ChainState.
const (
	EmbassyJobSubmitted       = "submitted"        // out: row + outbox event written, workflow not started yet
	EmbassyJobCreating        = "creating"         // out: payload sealed, createJob in flight
	EmbassyJobOpen            = "open"             // out: createJob landed; waiting for the peer
	EmbassyJobReceived        = "received"         // in: JobCreated seen, cheap checks running
	EmbassyJobWaitingApproval = "waiting_approval" // in: parked for the operator (#18 policy)
	EmbassyJobAccepted        = "accepted"         // both: acceptJob landed (in: waiting for the finalized event)
	EmbassyJobRunning         = "running"          // in: tool executing (only after the FINALIZED JobAccepted)
	EmbassyJobCompleted       = "completed"
	EmbassyJobRejected        = "rejected"
	EmbassyJobCancelled       = "cancelled"
	EmbassyJobExpired         = "expired" // out: no answer within the local deadline (K10: no on-chain expiry)
	EmbassyJobFailed          = "failed"  // local failure (send reverted, result unusable, …)
)

// EmbassyJobTerminal reports whether a local state is final.
func EmbassyJobTerminal(state string) bool {
	switch state {
	case EmbassyJobCompleted, EmbassyJobRejected, EmbassyJobCancelled, EmbassyJobExpired, EmbassyJobFailed:
		return true
	}
	return false
}

// EmbassyJob is one cross-node job as seen by this node.
type EmbassyJob struct {
	ID        uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Direction string `gorm:"size:3;not null;uniqueIndex:uq_embassy_job_dir_id,priority:1;index" json:"direction"`
	// JobID is the on-chain uint256, decimal. NULL until createJob lands
	// (outbound); unique per direction.
	JobID *string `gorm:"size:80;uniqueIndex:uq_embassy_job_dir_id,priority:2" json:"job_id,omitempty"`
	// Peer is the counterparty node wallet (out: job.to, in: job.from), checksummed hex.
	Peer       string `gorm:"size:42;not null;index" json:"peer"`
	State      string `gorm:"size:24;not null;index" json:"state"`
	ChainState string `gorm:"size:16" json:"chain_state"` // chain.JobState.String(); "" before createJob
	// Tool is "<toolsetSlug>/<toolName>" (ADR §4 — tool names are not
	// personal data). Inbound rows learn it only after decryption.
	Tool         string `gorm:"size:255" json:"tool"`
	LinkVersion  uint32 `json:"link_version"`
	ToKeyVersion uint32 `json:"to_key_version"`
	ReasonCode   uint8  `json:"reason_code"` // ADR §3.3 reason when Rejected (either side)
	// Payload / result blob references (all public on-chain anyway). Hex, no 0x.
	PayloadBlobID string `gorm:"size:64" json:"payload_blob_id,omitempty"`
	PayloadHash   string `gorm:"size:64" json:"payload_hash,omitempty"`
	PayloadSize   uint32 `json:"payload_size"`
	ResultBlobID  string `gorm:"size:64" json:"result_blob_id,omitempty"`
	ResultHash    string `gorm:"size:64" json:"result_hash,omitempty"`
	ResultSize    uint32 `json:"result_size"`
	ResultOK      bool   `json:"result_ok"`
	// InboundBlobKey = "<peer>:<payloadBlobId>" on inbound rows (NULL on
	// outbound). UNIQUE → a reused blob is rejected with reason 8 (ADR §6.1).
	InboundBlobKey *string `gorm:"size:120;uniqueIndex" json:"-"`
	// RequestNonce is A's random per-request nonce inside the plaintext.
	RequestNonce string `gorm:"size:64" json:"-"`
	WorkflowID   string `gorm:"size:128" json:"workflow_id,omitempty"`
	CreateTxHash string `gorm:"size:66" json:"create_tx_hash,omitempty"`
	// RequesterWallet is the local user who submitted an outbound job ("" inbound).
	RequesterWallet string `gorm:"size:42;index" json:"requester_wallet,omitempty"`
	// Error is a short, content-free failure note (never echoes args/results).
	Error string `gorm:"size:255" json:"error,omitempty"`
	// DecidedBy is the operator wallet that approved/rejected an inbound job.
	DecidedBy string `gorm:"size:42" json:"decided_by,omitempty"`
	// AdmittedAt (inbound): when the job passed every cheap check (link,
	// size, limits, duplicate, key) and may fetch its blob. The #19 open-job
	// caps and byte budget count admitted rows only, so a flood that is
	// rejected early cannot fill another peer's quota.
	QuotaAt    *time.Time `json:"-"`
	AdmittedAt *time.Time `gorm:"index" json:"admitted_at,omitempty"`
	// ContentEnc holds the decrypted call (in) / the submitted call and later
	// the result (out), sealed with ContentKeyEnc's data key.
	ContentEnc       string     `gorm:"type:text" json:"-"`
	ContentKeyEnc    string     `gorm:"type:text" json:"-"`
	ContentExpiresAt *time.Time `gorm:"index" json:"content_expires_at,omitempty"`
	ShreddedAt       *time.Time `json:"shredded_at,omitempty"`
	TerminalAt       *time.Time `json:"terminal_at,omitempty"`
	// Version is the optimistic-concurrency counter (F-STO-03): every update
	// goes through embassydb.Jobs with WHERE version = ?, a stale write fails
	// with ErrConflict. Schema: embassydb migration 0004.
	Version   int64     `gorm:"not null;default:1" json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// EmbassyJobEvent is the node's index of finalized EmbassyJobs logs that
// involve it, written by the chain listener's dispatcher (chaintq) before it
// signals the job's workflow. A workflow that was not running when its signal
// was sent catches up from here. UNIQUE(tx_hash, log_index) = idempotent.
type EmbassyJobEvent struct {
	ID           uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Kind         string `gorm:"size:16;not null" json:"kind"`
	JobID        string `gorm:"size:80;not null;index" json:"job_id"`
	From         string `gorm:"column:from_node;size:42;not null" json:"from"`
	To           string `gorm:"column:to_node;size:42;not null" json:"to"`
	LinkVersion  uint32 `json:"link_version"`
	ToKeyVersion uint32 `json:"to_key_version"`
	PayloadHash  string `gorm:"size:64" json:"payload_hash,omitempty"`
	PayloadBlob  string `gorm:"size:64" json:"payload_blob_id,omitempty"`
	PayloadSize  uint32 `json:"payload_size"`
	ReasonCode   uint8  `json:"reason_code"`
	ResultHash   string `gorm:"size:64" json:"result_hash,omitempty"`
	ResultBlob   string `gorm:"size:64" json:"result_blob_id,omitempty"`
	ResultSize   uint32 `json:"result_size"`
	OK           bool   `json:"ok"`
	TxHash       string `gorm:"size:66;not null;uniqueIndex:uq_embassy_job_event,priority:1;index" json:"tx_hash"`
	LogIndex     uint   `gorm:"not null;uniqueIndex:uq_embassy_job_event,priority:2" json:"log_index"`
	Block        uint64 `json:"block"`
	CreatedAt    time.Time
}

// Node key states.
const (
	EmbassyKeyCurrent = "current"
	EmbassyKeyRetired = "retired" // normal rotation: kept for grace + blob TTL
)

// EmbassyNodeKey persists one X25519 key of this node's embassycrypto.Keyring.
// SealedPriv is embassycrypto.SealPrivateKey output (KEK outside the DB). A
// compromised version keeps its row with SealedPriv emptied so the reject(6)
// rule survives a restart.
type EmbassyNodeKey struct {
	Version     uint32     `gorm:"primaryKey;autoIncrement:false" json:"version"`
	EncPubKey   string     `gorm:"size:66;not null" json:"enc_pub_key"`
	SealedPriv  string     `gorm:"type:text" json:"-"`
	State       string     `gorm:"size:16;not null" json:"state"`
	Compromised bool       `json:"compromised"`
	RotatedAt   *time.Time `json:"rotated_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// Link scope kinds (ADR §3.2: effective scope = agreed ∪ grant).
const (
	EmbassyScopeAgreed = "agreed"
	EmbassyScopeGrant  = "grant"
)

// EmbassyLinkScope is the plain tool list behind one on-chain scope hash for
// one link version (ADR §4: both parties keep the list per version). #18's
// link management writes it; inbound jobs are checked against the rows of
// their own LinkVersion. No row ⇒ nothing is allowed.
type EmbassyLinkScope struct {
	ID          uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	FromNode    string `gorm:"size:42;not null;uniqueIndex:uq_embassy_link_scope,priority:1" json:"from_node"`
	ToNode      string `gorm:"size:42;not null;uniqueIndex:uq_embassy_link_scope,priority:2" json:"to_node"`
	LinkVersion uint32 `gorm:"not null;uniqueIndex:uq_embassy_link_scope,priority:3" json:"link_version"`
	Kind        string `gorm:"size:8;not null;uniqueIndex:uq_embassy_link_scope,priority:4" json:"kind"`
	ToolsJSON   string `gorm:"type:text;not null" json:"tools_json"` // JSON array of "<slug>/<tool>"
	ScopeHash   string `gorm:"size:64;not null" json:"scope_hash"`   // keccak256(JCS), hex no 0x
	CreatedAt   time.Time
}

// EmbassyBlob is the DB-backed embassyblob.Catalog row: metadata of one
// encrypted blob this node SENT (the bytes live in the object store).
type EmbassyBlob struct {
	BlobID     string     `gorm:"primaryKey;size:64" json:"blob_id"`
	Kind       uint8      `gorm:"not null" json:"kind"`
	Hash       string     `gorm:"size:64;not null" json:"hash"`
	Size       uint32     `gorm:"not null" json:"size"`
	JobID      *string    `gorm:"size:80;index" json:"job_id,omitempty"`
	TerminalAt *time.Time `gorm:"index" json:"terminal_at,omitempty"`
	CreatedAt  time.Time  `gorm:"index" json:"created_at"`
}
