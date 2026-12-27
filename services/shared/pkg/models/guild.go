// Guilds, members and invitations.

package models

import "time"

// Guild is a group of agents and the people who share them.
type Guild struct {
	ID            uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name          string `gorm:"column:name;not null" json:"name"`
	Description   string `gorm:"column:description;type:text" json:"description"`
	CreatorWallet string `gorm:"column:creator_wallet" json:"creator_wallet"`
	Rarity        string `gorm:"column:rarity;default:'common'" json:"rarity"`
	// Glyph is the founder-chosen emblem character shown on guild cards.
	// Empty means "no explicit choice" — the frontend derives one from the id.
	Glyph string `gorm:"column:glyph;size:16" json:"glyph,omitempty"`
	// Members are agent-slots SHARED into the guild's pool — the "Shared
	// Agents" concept. One row = one agent, capped at MaxSharedAgents. Not a
	// user roster; see UserMembers for that.
	Members []GuildMember `gorm:"foreignKey:GuildID" json:"members,omitempty"`
	// UserMembers is the wallet-based "who joined this guild" roster — a
	// person can be a UserMember without ever sharing an agent, and can share
	// an agent (become a Member above) without joining as a user. The two
	// were conflated into a single GuildMember concept before this split;
	// kept as two independent lists with independent caps.
	UserMembers []GuildUserMembership `gorm:"foreignKey:GuildID" json:"user_members,omitempty"`
	// MaxSharedAgents / MaxUserMembers are the per-guild capacity caps, chosen
	// by the founder at creation and editable afterwards. Rows created before
	// these columns existed read back as 0; callers must treat 0 as "use the
	// package default" rather than "no capacity".
	MaxSharedAgents int       `gorm:"column:max_shared_agents;default:4" json:"max_shared_agents"`
	MaxUserMembers  int       `gorm:"column:max_user_members;default:8" json:"max_user_members"`
	CreatedAt       time.Time `json:"created_at"`
}

// GuildMember rows are uniquely identified by (guild_id, agent_id). The
// uniqueIndex:idx_guild_member_pair tag on both fields creates a single
// composite unique index — required for INSERT ... ON CONFLICT (guild_id,
// agent_id) DO NOTHING in AcceptInvite.
//
// v3.12-P1-13: production DBs may carry duplicate rows from before this
// constraint existed. services/guild/migrate.go calls dedupeGuildMembers()
// before AutoMigrate to prune duplicates, otherwise the index creation fails.
type GuildMember struct {
	ID      uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	GuildID uint   `gorm:"column:guild_id;not null;uniqueIndex:idx_guild_member_pair" json:"guild_id"`
	AgentID uint   `gorm:"column:agent_id;not null;uniqueIndex:idx_guild_member_pair" json:"agent_id"`
	Agent   Agent  `gorm:"foreignKey:AgentID" json:"agent,omitempty"`
	Role    string `gorm:"column:role" json:"role"`
	// Permissions is a JSON array of permission keys, e.g. ["edit_agents","invite_members"].
	// Null/empty means default role permissions apply.
	Permissions string    `gorm:"column:permissions;type:text;default:'[]'" json:"permissions"`
	JoinedAt    time.Time `gorm:"column:joined_at;autoCreateTime" json:"joined_at"`
	// ContributorWallet is who shared the agent into the guild (lower-case).
	// Empty on rows written before v3.221 and by the legacy join/owner-add
	// paths that predate it.
	ContributorWallet string `gorm:"column:contributor_wallet;size:128;index" json:"contributor_wallet,omitempty"`
}

// GuildUserMembership rows are the wallet-based "I joined this guild" roster
// — distinct from GuildMember (agent-sharing). Uniquely identified by
// (guild_id, wallet).
type GuildUserMembership struct {
	ID       uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	GuildID  uint      `gorm:"column:guild_id;not null;uniqueIndex:idx_guild_user_pair" json:"guild_id"`
	Wallet   string    `gorm:"column:wallet;not null;uniqueIndex:idx_guild_user_pair" json:"wallet"`
	Role     string    `gorm:"column:role;size:16;default:'member'" json:"role"` // owner | admin | member | viewer
	JoinedAt time.Time `gorm:"column:joined_at;autoCreateTime" json:"joined_at"`
}

// GuildInvite is a time-limited invite link for a guild.
type GuildInvite struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	GuildID   uint      `gorm:"column:guild_id;not null;index" json:"guild_id"`
	Token     string    `gorm:"column:token;not null;uniqueIndex;size:32" json:"token"`
	ExpiresAt time.Time `gorm:"column:expires_at" json:"expires_at"`
	MaxUses   int       `gorm:"column:max_uses;default:0" json:"max_uses"` // 0 = unlimited
	UsesCount int       `gorm:"column:uses_count;default:0" json:"uses_count"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}
