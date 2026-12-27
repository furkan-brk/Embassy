// Secrets for imported workflow nodes.

package models

import "time"

// ForeignCredential is a named secret a wallet keeps for components that came
// from another builder (a Langflow node's API key, say). A Legend "foreign" node
// refers to it BY NAME, never by id: the graph stores {"api_key": "my-openai"},
// and at run time the name is looked up for the wallet that is RUNNING the
// workflow. A forked or imported workflow therefore resolves against the
// forker's own credentials (or fails with "not set") — the owner's secret never
// travels with the graph.
//
// The value is a shared/pkg/crypto envelope (TOOLSET_ENCRYPTION_KEY) and is
// never returned; the list shows only ValueMasked.
type ForeignCredential struct {
	ID uint `gorm:"primaryKey;autoIncrement" json:"-"`

	// Wallet is stored lowercase. (Wallet, Name) is unique.
	Wallet string `gorm:"column:wallet;size:64;not null;uniqueIndex:idx_foreign_credential_wallet_name" json:"-"`
	Name   string `gorm:"column:name;size:64;not null;uniqueIndex:idx_foreign_credential_wallet_name" json:"name"`

	ValueEnc    string `gorm:"column:value_enc;type:text;not null" json:"-"`
	ValueMasked string `gorm:"column:value_masked;size:32" json:"masked"`

	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// TableName pins the table name.
func (ForeignCredential) TableName() string { return "foreign_credentials" }
