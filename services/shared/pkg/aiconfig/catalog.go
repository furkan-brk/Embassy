// Package aiconfig is the platform-wide admin-editable AI provider
// configuration (v3.80) — the generalized successor to lore-service's v3.77
// Lore-only admin AI config. One shared table (models.AIConfig), one row per
// active "slot" (a named AI usage point across the platform), read directly
// by every service that owns one via its own *gorm.DB — no cross-service RPC
// needed for resolution, only lore-service's admin HTTP surface writes to it.
//
// Scope: chat/completion (incl. tool-use) and text embedding only. Image
// generation (Imagen) and multimodal vision QA don't have a
// provider-portable wire shape the way chat/completions and embeddings do,
// so they stay hardcoded to their native provider (Gemini/Vertex) — a
// deliberate, disclosed boundary, not an oversight.
package aiconfig

// Capability decides which provider set is valid for a slot and how
// Resolver builds a client from its row.
const (
	CapabilityChat  = "chat"
	CapabilityEmbed = "embed"
)

// SlotDef describes one registered AI usage point. Group is the label the
// admin UI sections slots under.
type SlotDef struct {
	Slot        string
	Capability  string
	Group       string
	Label       string
	Description string
}

// Slots is the platform-wide registry (v3.80). Adding a new AI call site
// elsewhere means adding one entry here plus wiring that service's resolver
// lookup — nothing else needs to change (catalog/resolver/admin/frontend are
// all generic over this list).
var Slots = []SlotDef{
	{
		Slot: "lore.distill", Capability: CapabilityChat, Group: "Lore",
		Label:       "Memory distiller",
		Description: "L0→L1→L2→L3 conversation distillation (services/lore-service/lore/distill.go)",
	},
	{
		Slot: "lore.embed", Capability: CapabilityEmbed, Group: "Lore",
		Label:       "Embedding",
		Description: "Document/memory chunk vectorization (services/lore-service/lore/ingest.go)",
	},
	{
		Slot: "assistant.chat", Capability: CapabilityChat, Group: "Assistant",
		Label:       "In-app chat",
		Description: "The user-facing assistant chat + tool-use loop (services/assistant-service/assistant/chat.go)",
	},
	{
		Slot: "agent.chat", Capability: CapabilityChat, Group: "Agents",
		Label:       "Agent chat",
		Description: "Direct agent chat run + MCP tool-use loop, POST /agents/:id/chat (services/agent-service/agent/service.go, chat_loop.go)",
	},
	{
		Slot: "legend.agent", Capability: CapabilityChat, Group: "Legend",
		Label:       "Agent / prompt nodes",
		Description: "Legend workflow agent-node tool loop (services/workspace-service/workspace/legend_service.go)",
	},
	{
		Slot: "aipipeline.text", Capability: CapabilityChat, Group: "AI Pipeline",
		Label:       "Text completion",
		Description: "Sigil prompt analysis, chat, scoring, art-brief (services/aipipeline-service/aipipeline/{gemini,score,artbrief}.go)",
	},
	{
		Slot: "aipipeline.embed", Capability: CapabilityEmbed, Group: "AI Pipeline",
		Label:       "Embedding",
		Description: "OpenSearch hybrid-search indexing (services/aipipeline-service/aipipeline/embed.go)",
	},
	{
		Slot: "mcpbridge.infer", Capability: CapabilityChat, Group: "MCP Bridge",
		Label:       "Toolset inference",
		Description: "Guesses a toolset's config/schema from a description (services/embassy-service/embassy/infer.go)",
	},
	{
		Slot: "mcpbase.case", Capability: CapabilityChat, Group: "MCP Base",
		Label:       "Case execution",
		Description: "Completion for case runs against registered MCP servers (services/mcpbase-service/mcpbase/claude_adapter.go)",
	},
	{
		Slot: "finter.agent", Capability: CapabilityChat, Group: "Finter Tail",
		Label:       "Finter agent",
		Description: "Review rounds and owner chat over aggregate tools only; no personal data reaches the model (services/finter-service/finter/agenttools)",
	},
}

func slotDef(slot string) (SlotDef, bool) {
	for _, s := range Slots {
		if s.Slot == slot {
			return s, true
		}
	}
	return SlotDef{}, false
}

// ProviderSpec is one selectable provider for a capability — the admin UI's
// dropdown option plus its validation/default-fill rules.
type ProviderSpec struct {
	ID              string `json:"id"`
	RequiresAPIKey  bool   `json:"requires_api_key"`
	RequiresBaseURL bool   `json:"requires_base_url"`
	DefaultBaseURL  string `json:"default_base_url"`
	DefaultModel    string `json:"default_model"`
}

// geminiDefaultBase is the Generative Language API root (not Vertex — Vertex
// needs OAuth2 ADC, out of scope for a base-URL+key override).
const geminiDefaultBase = "https://generativelanguage.googleapis.com/v1beta"

// chatProviderSpecs — "" (native default, e.g. Claude for assistant/legend/
// embassy/mcpbase, Gemini/Vertex for aipipeline) is always implicit and not
// listed here; the UI renders it as a "Default" option.
var chatProviderSpecs = []ProviderSpec{
	{ID: "anthropic", RequiresAPIKey: true, DefaultBaseURL: "https://api.anthropic.com", DefaultModel: "claude-3-5-haiku-20241022"},
	{ID: "gemini", RequiresAPIKey: true, DefaultBaseURL: geminiDefaultBase, DefaultModel: "gemini-3.8-flash"},
	{ID: "openai_compat", RequiresAPIKey: true, RequiresBaseURL: true},
	{ID: "disabled"},
}

// embedProviderSpecs mirrors Lore's original embed catalog (v3.77).
var embedProviderSpecs = []ProviderSpec{
	{ID: "gemini", RequiresAPIKey: true, DefaultBaseURL: geminiDefaultBase, DefaultModel: "text-embedding-004"},
	{ID: "openai_compat", RequiresAPIKey: true, RequiresBaseURL: true},
	{ID: "local"},
}

// specsFor returns the provider catalog for a capability.
func specsFor(capability string) []ProviderSpec {
	if capability == CapabilityEmbed {
		return embedProviderSpecs
	}
	return chatProviderSpecs
}

func findSpec(specs []ProviderSpec, id string) (ProviderSpec, bool) {
	for _, s := range specs {
		if s.ID == id {
			return s, true
		}
	}
	return ProviderSpec{}, false
}
