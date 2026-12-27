// Platform roles and their history.

package models

import "time"

// Platform roles (RBAC, 2026-12-07). ADMIN_WALLETS stays the bootstrap: a
// wallet listed there is an admin whatever this table says. Rows here add
// roles on top, granted and revoked by an admin at runtime.
//
// mcpbase-service's chain-backed node roles (gateway/rbac.go) are a separate
// system and do not read this table.
const (
	RoleAdmin    = "admin"
	RoleOperator = "operator"
)

// UserRole grants one role to one wallet.
type UserRole struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Wallet    string    `gorm:"column:wallet;size:42;not null;uniqueIndex:idx_user_roles_wallet_role" json:"wallet"`
	Role      string    `gorm:"column:role;size:32;not null;uniqueIndex:idx_user_roles_wallet_role" json:"role"`
	GrantedBy string    `gorm:"column:granted_by;size:42" json:"granted_by"`
	CreatedAt time.Time `json:"created_at"`
}

// UserRoleEvent is the append-only audit trail of role changes.
type UserRoleEvent struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	Wallet string `gorm:"column:wallet;size:42;not null;index" json:"wallet"`
	Role   string `gorm:"column:role;size:32;not null" json:"role"`
	// Action: "grant" | "revoke".
	Action    string    `gorm:"column:action;size:16;not null" json:"action"`
	Actor     string    `gorm:"column:actor;size:42;not null" json:"actor"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}
