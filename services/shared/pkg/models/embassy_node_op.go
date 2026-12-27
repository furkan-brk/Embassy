// Registry operations this node sent.

package models

import "time"

// EmbassyNodeOp is one EmbassyRegistry operation this node attempted on its
// own record (E9 #20: register / rotate-key / update / deregister), written
// by embassyjobs. Only public data: the op, the operator wallet, the key
// VERSION (never key bytes), the tx hash and the outcome type.
type EmbassyNodeOp struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	Op         string `gorm:"size:32;not null;index" json:"op"`
	Operator   string `gorm:"size:64" json:"operator"`
	KeyVersion uint32 `json:"key_version,omitempty"`
	TxHash     string `gorm:"size:80" json:"tx_hash,omitempty"`
	// Status: ok | pending (sent, receipt not seen / ambiguous send) |
	// converged (chain already matched, nothing sent) | failed.
	Status    string    `gorm:"size:16;not null" json:"status"`
	ErrorType string    `gorm:"size:64" json:"error_type,omitempty"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

// Embassy node op statuses.
const (
	EmbassyNodeOpOK        = "ok"
	EmbassyNodeOpPending   = "pending"
	EmbassyNodeOpConverged = "converged"
	EmbassyNodeOpFailed    = "failed"
)
