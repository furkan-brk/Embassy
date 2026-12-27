// Lore: bases, documents, chunks, entities, access rights, skills and wiki.

package models

import (
	"time"

	"gorm.io/gorm"
)

// Lore is one agent-memory container: a portable knowledge/memory unit that
// carries its OWN embedding + chunking configuration on the row, so the global
// schema is never locked to a single vector dimension. Three faces share this
// model, discriminated by Kind (+ the GraphEnabled layer):
//
//   - Kind=="corpus"  — uploaded documents → chunks → vectors (Track A).
//   - Kind=="memory"  — auto-captured conversation, distilled L0→L1→L2→L3,
//     session/layer-filtered recall (Track B).
//   - GraphEnabled     — a typed entity graph extracted from either of the
//     above, incrementally maintained (Track C).
//
// Ownership mirrors ToolSet: a Lore belongs to OwnerWallet, starts private, and
// can be scoped to a Guild (team memory pool) or narrowed per-agent via
// AgentLore + the v3.67 grant/authority pattern.
type Lore struct {
	ID          uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Slug        string `gorm:"column:slug;uniqueIndex;size:80;not null" json:"slug"`
	Name        string `gorm:"column:name;not null" json:"name"`
	Description string `gorm:"column:description;type:text" json:"description"`
	OwnerWallet string `gorm:"column:owner_wallet;index;size:64;not null" json:"owner_wallet"`
	GuildID     *uint  `gorm:"column:guild_id;index" json:"guild_id,omitempty"`

	// Visibility follows the TencentDB Memory-Assets semantics:
	// private | team | restricted | agent.
	Visibility string `gorm:"column:visibility;default:'private'" json:"visibility"`
	// Kind: corpus | memory.
	Kind string `gorm:"column:kind;default:'corpus'" json:"kind"`
	// ScopeKind / ScopeRef (06-lore §6.6) say which memory boundary the Lore
	// belongs to: personal | project | org | finter | embassy. Empty is read
	// as personal (or org when GuildID is set). ScopeRef names the boundary:
	// a Dungeon Master project id, "business:<id>/branch:<id>" for Finter, an
	// Embassy node address. Finter Lores of different branches never mix.
	ScopeKind string `gorm:"column:scope_kind;size:16;index" json:"scope_kind,omitempty"`
	ScopeRef  string `gorm:"column:scope_ref;size:120;index" json:"scope_ref,omitempty"`
	// GraphEnabled turns on the Track-C entity-graph extraction layer.
	GraphEnabled bool `gorm:"column:graph_enabled;default:false" json:"graph_enabled"`

	// --- portability manifest: this Lore carries its own config on the row ---
	EmbedProvider    string `gorm:"column:embed_provider;size:32" json:"embed_provider"` // gemini | openai_compat
	EmbedModel       string `gorm:"column:embed_model;size:128" json:"embed_model"`
	EmbedDim         int    `gorm:"column:embed_dim" json:"embed_dim"`
	EmbedVersion     string `gorm:"column:embed_version;not null;default:''" json:"embed_version,omitempty"`
	IndexedEmbedding string `gorm:"column:indexed_embedding;not null;default:''" json:"-"`
	VectorIndex      string `gorm:"column:vector_index;not null;default:''" json:"-"`

	ChunkStrategy      string `gorm:"column:chunk_strategy;default:'rule'" json:"chunk_strategy"` // rule | llm
	ChunkModel         string `gorm:"column:chunk_model;size:128" json:"chunk_model"`
	ChunkTargetTokens  int    `gorm:"column:chunk_target_tokens;default:800" json:"chunk_target_tokens"`
	ChunkOverlapTokens int    `gorm:"column:chunk_overlap_tokens;default:120" json:"chunk_overlap_tokens"`

	// IndexBackend is resolved at runtime: postgres (brute-force cosine + BM25)
	// or opensearch (per-Lore kb-<slug> k-NN index + hybridPipeline RRF).
	IndexBackend string `gorm:"column:index_backend;default:'postgres'" json:"index_backend"`

	// RetrievalBudget* cap what BuildContext may inject (item count + char
	// budget); a timeout is applied on top in code.
	RetrievalBudgetItems int `gorm:"column:retrieval_budget_items;default:12" json:"retrieval_budget_items"`
	RetrievalBudgetChars int `gorm:"column:retrieval_budget_chars;default:8000" json:"retrieval_budget_chars"`

	// MemoryMaxChunks caps how many memory chunks a Kind=="memory" Lore keeps
	// (per session); oldest are pruned. 0 = unbounded.
	MemoryMaxChunks int `gorm:"column:memory_max_chunks;default:0" json:"memory_max_chunks"`

	// MemoryTTLDays (E8b #11), when > 0, stamps new L1 atoms with
	// ExpiresAt = now + TTL; the retention sweeper deletes expired atoms.
	MemoryTTLDays int `gorm:"column:memory_ttl_days;default:0" json:"memory_ttl_days"`

	// ExcludeAgents (E8b #10) is a JSON array of agent ids whose turns must
	// never be captured/distilled into this Lore (e.g. "[12,40]").
	ExcludeAgents string `gorm:"column:exclude_agents;type:text;default:'[]'" json:"exclude_agents"`

	DocCount   int    `gorm:"column:doc_count;default:0" json:"doc_count"`
	ChunkCount int    `gorm:"column:chunk_count;default:0" json:"chunk_count"`
	Status     string `gorm:"column:status;default:'ready'" json:"status"` // ready | indexing | failed

	// RevisionID supports optimistic concurrency control via If-Match header.
	RevisionID uint64    `gorm:"column:revision_id;not null;default:1" json:"revision_id"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// TableName pins the table to "lore" (GORM would otherwise pluralize to "lores").
func (Lore) TableName() string { return "lore" }

// BeforeUpdate bumps RevisionID on every update so optimistic-locking callers
// can detect concurrent writes (same pattern as ToolSet).
func (l *Lore) BeforeUpdate(tx *gorm.DB) error {
	l.RevisionID++
	tx.Statement.SetColumn("revision_id", l.RevisionID)
	return nil
}

// LoreDoc is one source document in a corpus Lore. The original file is stored
// in object storage (ObjectKey) only when MinIO is configured — otherwise just
// its extracted chunks and vectors persist, and reindex is unavailable.
type LoreDoc struct {
	ID          uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	LoreID      uint   `gorm:"column:lore_id;index;not null" json:"lore_id"`
	Title       string `gorm:"column:title" json:"title"`
	SourceType  string `gorm:"column:source_type;size:16" json:"source_type"` // file | url | paste
	SourceURI   string `gorm:"column:source_uri;type:text" json:"source_uri"`
	ContentType string `gorm:"column:content_type;size:128" json:"content_type"`
	SizeBytes   int64  `gorm:"column:size_bytes" json:"size_bytes"`
	ObjectKey   string `gorm:"column:object_key" json:"object_key,omitempty"`
	ContentHash string `gorm:"column:content_hash;index;size:64" json:"content_hash"`

	Status     string `gorm:"column:status;default:'pending'" json:"status"` // pending | processing | ready | failed
	ErrorMsg   string `gorm:"column:error_msg;type:text" json:"error_msg,omitempty"`
	ChunkCount int    `gorm:"column:chunk_count;default:0" json:"chunk_count"`

	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// LoreChunk is one retrievable unit: a contiguous slice of a document's text
// (corpus) or a distilled memory atom/scenario/core block (memory). Vector is
// little-endian packed float32 stored as bytea (Postgres) / BLOB (sqlite) —
// deliberately dialect-agnostic so testutil.NewTestDB exercises the same path.
type LoreChunk struct {
	EmbeddingKey string `gorm:"column:embedding_key;not null;default:''" json:"-"`
	ID           uint64 `gorm:"primaryKey;autoIncrement" json:"id"`
	LoreID       uint   `gorm:"column:lore_id;index;not null" json:"lore_id"`
	DocumentID   *uint  `gorm:"column:document_id;index" json:"document_id,omitempty"`
	ChunkIndex   int    `gorm:"column:chunk_index" json:"chunk_index"`
	Content      string `gorm:"column:content;type:text" json:"content"`
	TokenEst     int    `gorm:"column:token_est" json:"token_est"`

	Vector []byte  `gorm:"column:vector" json:"-"`            // LE float32
	Norm   float64 `gorm:"column:norm" json:"-"`              // precomputed L2 for cosine
	Meta   string  `gorm:"column:meta;type:text" json:"meta"` // JSON: heading/page/section

	// --- Track B (memory) columns; empty for corpus chunks ---
	Layer     string     `gorm:"column:layer;size:8;index" json:"layer,omitempty"` // l1 | l2 | l3
	SessionID string     `gorm:"column:session_id;size:80;index" json:"session_id,omitempty"`
	Sender    string     `gorm:"column:sender;size:32" json:"sender,omitempty"`
	Ts        *time.Time `gorm:"column:ts" json:"ts,omitempty"`
	// SourceChunkIDs traces an L2 block back to the L1 atoms it summarizes
	// (JSON array, e.g. "[1,2,3]"). A plain string, not json.RawMessage — the
	// same choice as the sibling text-JSON fields below (Meta, Attributes,
	// EvidenceChunkIDs). json.RawMessage's underlying []byte only scans
	// cleanly when a driver returns []byte for a text column (sqlite does);
	// Postgres returns a plain string, which is not assignable to a named
	// []byte type, so this field failed on every read against real Postgres
	// while local sqlite-backed tests passed — the "dialect-agnostic SQL"
	// requirement below is aspirational for a field typed like this.
	SourceChunkIDs string `gorm:"column:source_chunk_ids;type:text;default:'[]'" json:"source_chunk_ids,omitempty"`

	// SupersededBy (E8b #9) points at the newer L1 atom that replaced this one
	// (conflict resolution update/merge). Superseded atoms are kept for audit
	// and .lorepack history but excluded from retrieval and BuildContext.
	SupersededBy *uint64 `gorm:"column:superseded_by;index" json:"superseded_by,omitempty"`

	// ExpiresAt / UsageCount / LastUsedAt (E8b #11): TTL-based retention and
	// retrieval usage telemetry.
	ExpiresAt  *time.Time `gorm:"column:expires_at;index" json:"expires_at,omitempty"`
	UsageCount int        `gorm:"column:usage_count;default:0" json:"usage_count"`
	LastUsedAt *time.Time `gorm:"column:last_used_at" json:"last_used_at,omitempty"`

	// ApprovalStatus / UserEdited (E8b #13): Governance state machine
	// (draft → candidate → approved → deprecated → archived) and human-edit protection.
	// Only approved chunks participate in retrieval.
	// Distillation and sync NEVER overwrite a chunk with UserEdited=true.
	ApprovalStatus string `gorm:"column:approval_status;size:20;default:'approved';index" json:"approval_status"`
	UserEdited     bool   `gorm:"column:user_edited;default:false" json:"user_edited"`

	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

// LoreEntity is one node of the Track-C typed entity graph: a person, place,
// item, faction, event or concept extracted from a Lore's chunks and merged
// incrementally as more text arrives.
type LoreEntity struct {
	EmbeddingKey string `gorm:"column:embedding_key;not null;default:''" json:"-"`
	ID           uint64 `gorm:"primaryKey;autoIncrement" json:"id"`
	LoreID       uint   `gorm:"column:lore_id;index;not null" json:"lore_id"`
	Kind         string `gorm:"column:kind;size:16;index" json:"kind"` // character|location|item|faction|event|concept
	Name         string `gorm:"column:name" json:"name"`
	NameNorm     string `gorm:"column:name_norm;index;size:200" json:"-"` // lowercased/punct-stripped, for dedupe
	Summary      string `gorm:"column:summary;type:text" json:"summary"`
	// Attributes is a free-form JSON object merged across mentions.
	Attributes   string    `gorm:"column:attributes;type:text;default:'{}'" json:"attributes"`
	MentionCount int       `gorm:"column:mention_count;default:1" json:"mention_count"`
	FirstSeenAt  time.Time `gorm:"column:first_seen_at" json:"first_seen_at"`
	LastSeenAt   time.Time `gorm:"column:last_seen_at" json:"last_seen_at"`
	Vector       []byte    `gorm:"column:vector" json:"-"` // name+summary embedding, for fuzzy dedupe
	Norm         float64   `gorm:"column:norm" json:"-"`
}

// TableName pins the table (GORM would pluralize to "lore_entities" — fine, but
// be explicit alongside the other Lore models).
func (LoreEntity) TableName() string { return "lore_entities" }

// LoreRelation is one typed edge between two LoreEntity rows.
type LoreRelation struct {
	ID           uint64  `gorm:"primaryKey;autoIncrement" json:"id"`
	LoreID       uint    `gorm:"column:lore_id;index;not null" json:"lore_id"`
	FromEntityID uint64  `gorm:"column:from_entity_id;index;not null" json:"from_entity_id"`
	ToEntityID   uint64  `gorm:"column:to_entity_id;index;not null" json:"to_entity_id"`
	Kind         string  `gorm:"column:kind;size:48" json:"kind"`
	Weight       float64 `gorm:"column:weight;default:1" json:"weight"`
	// EvidenceChunkIDs is a JSON array of LoreChunk ids that support this edge.
	EvidenceChunkIDs string    `gorm:"column:evidence_chunk_ids;type:text;default:'[]'" json:"evidence_chunk_ids"`
	CreatedAt        time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

// TableName pins the table.
func (LoreRelation) TableName() string { return "lore_relations" }

// AgentLore binds an agent to a Lore. Mode=="auto" injects into context via
// BuildContext; Mode=="tool" exposes it only when the agent calls search_lore.
// ACL narrowing reuses the v3.67 AgentToolSetGrant / authority.go pattern.
type AgentLore struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	AgentID   uint      `gorm:"column:agent_id;uniqueIndex:idx_agent_lore;not null" json:"agent_id"`
	LoreID    uint      `gorm:"column:lore_id;uniqueIndex:idx_agent_lore;not null" json:"lore_id"`
	Wallet    string    `gorm:"column:wallet;index;size:64" json:"wallet"`
	Mode      string    `gorm:"column:mode;default:'auto'" json:"mode"` // auto | tool
	Priority  int       `gorm:"column:priority;default:0" json:"priority"`
	TopK      int       `gorm:"column:top_k;default:5" json:"top_k"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

// TableName pins the join table (GORM would pluralize to "agent_lores").
func (AgentLore) TableName() string { return "agent_lore_bindings" }

// LoreACL grants read or write access on a Lore to a specific subject
// (E8b #2):
//   - SubjectType == "wallet"     (SubjectID = lowercase wallet address)
//   - SubjectType == "agent"      (SubjectID = numeric agent id as string)
//   - SubjectType == "guild_role" (SubjectID = "owner" | "admin" | "member" | "viewer")
//
// Permission is "read" or "write" ("write" implies "read").
type LoreACL struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	LoreID      uint      `gorm:"column:lore_id;uniqueIndex:idx_lore_acl_subject;index;not null" json:"lore_id"`
	SubjectType string    `gorm:"column:subject_type;uniqueIndex:idx_lore_acl_subject;size:16;not null" json:"subject_type"` // wallet | agent | guild_role
	SubjectID   string    `gorm:"column:subject_id;uniqueIndex:idx_lore_acl_subject;size:80;not null" json:"subject_id"`
	Permission  string    `gorm:"column:permission;size:16;not null;default:'read'" json:"permission"` // read | write
	GrantedBy   string    `gorm:"column:granted_by;size:64" json:"granted_by"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

// TableName pins the table.
func (LoreACL) TableName() string { return "lore_acls" }

// LoreSkill represents a declarative skill package (E8b #18) containing
// markdown prompt instructions (SKILL.md), templates, and JSON schemas
// stored in object storage (MinIO). Per security policy, executable scripts
// (.py, .sh, binaries) are strictly forbidden.
type LoreSkill struct {
	EmbeddingKey   string     `gorm:"column:embedding_key;not null;default:''" json:"-"`
	ID             uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	LoreID         uint       `gorm:"column:lore_id;index;not null" json:"lore_id"`
	Slug           string     `gorm:"column:slug;uniqueIndex:idx_lore_skill_slug;size:80;not null" json:"slug"`
	Name           string     `gorm:"column:name;size:120;not null" json:"name"`
	Description    string     `gorm:"column:description;type:text" json:"description"`
	Trigger        string     `gorm:"column:trigger;type:text" json:"trigger"`
	Version        string     `gorm:"column:version;size:32;default:'1.0.0'" json:"version"`
	AuthorWallet   string     `gorm:"column:author_wallet;size:64;index;not null" json:"author_wallet"`
	Status         string     `gorm:"column:status;size:20;default:'active';index" json:"status"`                     // active | deprecated
	ApprovalStatus string     `gorm:"column:approval_status;size:16;default:'approved';index" json:"approval_status"` // draft | candidate | approved | deprecated | archived
	UserEdited     bool       `gorm:"column:user_edited;default:false" json:"user_edited"`
	UsageCount     int        `gorm:"column:usage_count;default:0" json:"usage_count"`
	LastUsedAt     *time.Time `gorm:"column:last_used_at" json:"last_used_at,omitempty"`
	MinioPath      string     `gorm:"column:minio_path;size:255" json:"minio_path"`
	ManifestJSON   string     `gorm:"column:manifest_json;type:text;default:'{}'" json:"manifest_json"` // schemas, parameters, declared tool deps
	Vector         []byte     `gorm:"column:vector" json:"-"`
	VectorNorm     float64    `gorm:"column:vector_norm" json:"-"`
	CreatedAt      time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// TableName pins the table.
func (LoreSkill) TableName() string { return "lore_skills" }

// LoreMemoryPrompt stores customizable prompt templates per scope and layer
// (E8b #18). Resolution order: agent -> lore -> guild -> instance -> system.
type LoreMemoryPrompt struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Scope      string    `gorm:"column:scope;uniqueIndex:idx_lore_mem_prompt;size:16;not null" json:"scope"`       // system | instance | guild | lore | agent
	ScopeID    string    `gorm:"column:scope_id;uniqueIndex:idx_lore_mem_prompt;size:80;not null" json:"scope_id"` // "" for system/instance, numeric id or slug otherwise
	Layer      string    `gorm:"column:layer;uniqueIndex:idx_lore_mem_prompt;size:16;not null" json:"layer"`       // l1 | l2 | l3 | graph | skill | wiki
	PromptText string    `gorm:"column:prompt_text;type:text;not null" json:"prompt_text"`
	Version    int       `gorm:"column:version;default:1" json:"version"`
	UpdatedBy  string    `gorm:"column:updated_by;size:64" json:"updated_by"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// TableName pins the table.
func (LoreMemoryPrompt) TableName() string { return "lore_memory_prompts" }

// LoreWikiPage represents a synthesized or human-authored hierarchical Wiki
// page inside a Lore base with [[wikilink]] cross-references merged into the
// Track C entity graph (E8b #20).
type LoreWikiPage struct {
	EmbeddingKey  string `gorm:"column:embedding_key;not null;default:''" json:"-"`
	ID            uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	LoreID        uint   `gorm:"column:lore_id;uniqueIndex:idx_lore_wiki_slug;index;not null" json:"lore_id"`
	Slug          string `gorm:"column:slug;uniqueIndex:idx_lore_wiki_slug;size:120;not null" json:"slug"`
	PageType      string `gorm:"column:page_type;size:32;default:'concept';index" json:"page_type"` // overview | concept | guide | entity | architecture
	Title         string `gorm:"column:title;size:200;not null" json:"title"`
	Summary       string `gorm:"column:summary;type:text" json:"summary"`
	MarkdownBody  string `gorm:"column:markdown_body;type:text" json:"markdown_body"`
	WikilinksJSON string `gorm:"column:wikilinks_json;type:text;default:'[]'" json:"wikilinks_json"` // JSON array of target wiki slugs
	// SourceRefs traces a synthesized or drafted page back to the records it
	// was made from: JSON array of {base, channel, id, title, content_hash}.
	SourceRefs     string     `gorm:"column:source_refs;type:text;default:'[]'" json:"source_refs"`
	ApprovalStatus string     `gorm:"column:approval_status;size:16;default:'approved';index" json:"approval_status"`
	UserEdited     bool       `gorm:"column:user_edited;default:false" json:"user_edited"`
	UsageCount     int        `gorm:"column:usage_count;default:0" json:"usage_count"`
	LastUsedAt     *time.Time `gorm:"column:last_used_at" json:"last_used_at,omitempty"`
	Vector         []byte     `gorm:"column:vector" json:"-"`
	VectorNorm     float64    `gorm:"column:vector_norm" json:"-"`
	CreatedAt      time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

// TableName pins the table.
func (LoreWikiPage) TableName() string { return "lore_wiki_pages" }
