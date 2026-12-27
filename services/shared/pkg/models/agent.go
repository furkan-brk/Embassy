// Agents, library entries, trial tokens and use logs.

package models

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"
)

// CharacterRarity is an agent's rarity.
type CharacterRarity string

const (
	RarityCommon    CharacterRarity = "common"
	RarityUncommon  CharacterRarity = "uncommon"
	RarityRare      CharacterRarity = "rare"
	RarityEpic      CharacterRarity = "epic"
	RarityLegendary CharacterRarity = "legendary"
)

// Agent is a prompt published on the platform, with its character and image.
type Agent struct {
	ID                 uint            `gorm:"primaryKey;autoIncrement" json:"id"`
	Title              string          `gorm:"column:title;not null" json:"title"`
	Description        string          `gorm:"column:description" json:"description"`
	Prompt             string          `gorm:"column:prompt;type:text;not null" json:"prompt"`
	Category           string          `gorm:"column:category;index" json:"category"`
	CreatorWallet      string          `gorm:"column:creator_wallet;index" json:"creator_wallet"`
	CharacterType      string          `gorm:"column:character_type" json:"character_type"`
	Subclass           string          `gorm:"column:subclass" json:"subclass"`
	CharacterData      string          `gorm:"column:character_data;type:jsonb;not null;default:'{}'" json:"character_data"`
	Rarity             CharacterRarity `gorm:"column:rarity;default:'common'" json:"rarity"`
	Tags               pq.StringArray  `gorm:"column:tags;type:text[]" json:"tags"`
	GeneratedImage     string          `gorm:"column:generated_image;type:text" json:"generated_image,omitempty"`
	ImageURL           string          `gorm:"column:image_url;type:text" json:"image_url,omitempty"`
	UseCount           int64           `gorm:"column:use_count;default:0" json:"use_count"`
	SaveCount          int64           `gorm:"column:save_count;index;default:0" json:"save_count"`
	Price              float64         `gorm:"column:price;default:0" json:"price"`
	PromptScore        int             `gorm:"column:prompt_score;default:0" json:"prompt_score"`
	ServiceDescription string          `gorm:"column:service_description;type:text" json:"service_description"`
	CardVersion        string          `gorm:"column:card_version;default:'1.0'" json:"card_version"`
	LastImageRegen     *time.Time      `gorm:"column:last_image_regen" json:"last_image_regen,omitempty"`

	// --- Agent Sigil image system (sigil-v1) ---
	// Domain is the coarse 4-bucket used for card sections/filters (design|dev|qa|utility).
	Domain string `gorm:"column:domain;index" json:"domain"`
	// RoleFamily is the fine-grained identity driver (security, data, writing, finance, ...)
	// that selects the sigil glyph + accent. Same family = same iconic idea.
	RoleFamily string `gorm:"column:role_family" json:"role_family"`
	// Capabilities (YETENEKLER) and Tools (ARAÇLAR) are rendered on the card.
	Capabilities pq.StringArray `gorm:"column:capabilities;type:text[]" json:"capabilities"`
	Tools        pq.StringArray `gorm:"column:tools;type:text[]" json:"tools"`
	// AccentColor themes the whole card + the sigil rim; GradientEnd is the dark plate/placeholder tone.
	AccentColor string `gorm:"column:accent_color" json:"accent_color"`
	GradientEnd string `gorm:"column:gradient_end" json:"gradient_end"`
	Emoji       string `gorm:"column:emoji" json:"emoji"`
	// ImageStatus drives async generation: pending -> ready | failed.
	ImageStatus string `gorm:"column:image_status;default:'pending'" json:"image_status"`
	// Fork lineage: primary ID remains numeric, while forked agents can expose
	// display IDs such as "1-2" without breaking relational links.
	ForkParentID *uint `gorm:"column:fork_parent_id;index:idx_agent_fork_parent_number,unique" json:"fork_parent_id,omitempty"`
	ForkNumber   int   `gorm:"column:fork_number;default:0;index:idx_agent_fork_parent_number,unique" json:"fork_number,omitempty"`
	// Slug uniquely identifies imported catalog agents (empty for user-created).
	Slug       string `gorm:"column:slug;index" json:"slug,omitempty"`
	SourceRepo string `gorm:"column:source_repo" json:"source_repo,omitempty"`
	SourceURL  string `gorm:"column:source_url" json:"source_url,omitempty"`
	// PolicyVersion records which sigil policy produced the image (on-chain provenance).
	PolicyVersion string `gorm:"column:policy_version" json:"policy_version,omitempty"`
	// DeckID is the image deck the agent renders with (imagedeck: "sigil" default,
	// "character" opt-in). Server-owned; persisted so regeneration keeps the
	// user's chosen art direction. Empty = legacy sigil.
	DeckID string `gorm:"column:deck_id;default:'sigil'" json:"deck_id,omitempty"`
	// ImageAspect is the served image's aspect ratio ("1:1" live sigil, "3:4" batch
	// card) — the frontend picks the portrait vs landscape plate from it.
	// Server-owned; values match imagedeck aspect_ratio formats. No omitempty:
	// the frontend wants a stable key.
	ImageAspect string `gorm:"column:image_aspect;default:'1:1'" json:"image_aspect"`
	ImageSeed   int64  `gorm:"column:image_seed" json:"image_seed,omitempty"`
	// On-chain provenance (AgentRegistry on Monad testnet) — all server-owned.
	// ChainStatus: '' (never attempted) | pending | registered | failed.
	ChainStatus string `gorm:"column:chain_status" json:"chain_status,omitempty"`
	ChainTxHash string `gorm:"column:chain_tx_hash" json:"chain_tx_hash,omitempty"`
	// ContentHash/ImageHash are 0x-hex keccak256 of the prompt / sigil bytes.
	ContentHash string    `gorm:"column:content_hash" json:"content_hash,omitempty"`
	ImageHash   string    `gorm:"column:image_hash" json:"image_hash,omitempty"`
	RevisionID  uint64    `gorm:"column:revision_id;default:1" json:"revision_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// CreatorUsername is populated by a post-query lookup against users.wallet_address
	// (see AgentService.attachCreatorUsernames) — not a real column, never persisted.
	// Empty when the creator has no username set; callers fall back to CreatorWallet.
	CreatorUsername string `gorm:"-" json:"creator_username,omitempty"`
}

// DisplayID is the public route-friendly identifier. Regular agents keep their
// numeric ID; forks expose "<parent>-<fork_number>" (for example "1-2").
func (a Agent) DisplayID() string {
	if a.ForkParentID != nil && a.ForkNumber > 0 {
		return fmt.Sprintf("%d-%d", *a.ForkParentID, a.ForkNumber)
	}
	return fmt.Sprintf("%d", a.ID)
}

// MarshalJSON adds DisplayID while preserving the ordinary Agent JSON shape.
func (a Agent) MarshalJSON() ([]byte, error) {
	type Alias Agent
	return json.Marshal(struct {
		Alias
		DisplayID string `json:"display_id"`
	}{
		Alias:     Alias(a),
		DisplayID: a.DisplayID(),
	})
}

// BeforeCreate ensures RevisionID starts at 1 for new rows.
func (a *Agent) BeforeCreate(tx *gorm.DB) error {
	if a.RevisionID == 0 {
		a.RevisionID = 1
		tx.Statement.SetColumn("revision_id", a.RevisionID)
	}
	a.normalizeCharacterData(tx)
	return nil
}

// normalizeCharacterData keeps character_data valid JSON. The column is jsonb
// in PostgreSQL, which rejects "" with SQLSTATE 22P02 — sqlite (the test DB)
// accepts it silently, so the DB default alone would not be caught in tests and
// does not cover an explicitly-written empty string either.
func (a *Agent) normalizeCharacterData(tx *gorm.DB) {
	if strings.TrimSpace(a.CharacterData) == "" {
		a.CharacterData = "{}"
		tx.Statement.SetColumn("character_data", a.CharacterData)
	}
}

// BeforeUpdate increments the revision id on every update so optimistic-locking
// PATCH callers can detect concurrent writes. Uses Statement.SetColumn so the
// bump is applied for both struct-based and map-based GORM updates.
func (a *Agent) BeforeUpdate(tx *gorm.DB) error {
	a.RevisionID++
	tx.Statement.SetColumn("revision_id", a.RevisionID)
	return nil
}

// TrialUse records that a user has consumed their one-time trial for an agent.
type TrialUse struct {
	ID      uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Wallet  string    `gorm:"column:wallet;not null;index" json:"wallet"`
	AgentID uint      `gorm:"column:agent_id;not null" json:"agent_id"`
	UsedAt  time.Time `gorm:"column:used_at;autoCreateTime" json:"used_at"`
}

// TrialToken stores a one-time token for the encrypted CLI trial system.
type TrialToken struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Token       string    `gorm:"column:token;uniqueIndex;not null" json:"token"`
	AgentID     uint      `gorm:"column:agent_id;not null" json:"agent_id"`
	Wallet      string    `gorm:"column:wallet;not null" json:"wallet"`
	Provider    string    `gorm:"column:provider;not null" json:"provider"`
	UserMessage string    `gorm:"column:user_message;type:text" json:"user_message"`
	Used        bool      `gorm:"column:used;default:false" json:"used"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	ExpiresAt   time.Time `gorm:"column:expires_at;not null" json:"expires_at"`
}

// LibraryEntry is an agent saved in a user's Collection.
type LibraryEntry struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserWallet string    `gorm:"column:user_wallet;not null" json:"user_wallet"`
	AgentID    uint      `gorm:"column:agent_id;not null" json:"agent_id"`
	Agent      Agent     `gorm:"foreignKey:AgentID" json:"agent,omitempty"`
	SavedAt    time.Time `gorm:"column:saved_at;autoCreateTime" json:"saved_at"`
}

// AgentUseLog records each use_count increment so anti-abuse middleware can
// enforce per-wallet/per-IP cooldowns. Wallet may be empty for anonymous calls;
// IPHash is the SHA-256 hex of the request IP (never the raw IP).
type AgentUseLog struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	AgentID   uint      `gorm:"column:agent_id;not null;index:idx_use_log_agent_wallet,priority:1;index:idx_use_log_agent_iphash,priority:1" json:"agent_id"`
	Wallet    string    `gorm:"column:wallet;index:idx_use_log_agent_wallet,priority:2" json:"wallet"`
	IPHash    string    `gorm:"column:ip_hash;index:idx_use_log_agent_iphash,priority:2" json:"ip_hash"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime;index" json:"created_at"`
}
