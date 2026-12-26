package aiconfig

import (
	"context"
	"testing"

	"github.com/agenttale/shared/testutil"
)

func newResolver(t *testing.T) (*Resolver, context.Context) {
	t.Helper()
	db := testutil.NewTestDB(t)
	return NewResolver(db, "test-encryption-key"), context.Background()
}

func TestView_DefaultsWhenNoRowSaved(t *testing.T) {
	r, ctx := newResolver(t)
	view, err := r.View(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(view) != len(Slots) {
		t.Fatalf("View returned %d slots, want %d (registry size)", len(view), len(Slots))
	}
	for _, sv := range view {
		if sv.IsActive {
			t.Fatalf("slot %q reported active with no row saved: %+v", sv.Slot, sv)
		}
		if sv.KeySet {
			t.Fatalf("slot %q reported a key set with no row saved", sv.Slot)
		}
		if len(sv.ProviderSpecs) == 0 {
			t.Fatalf("slot %q has no provider specs", sv.Slot)
		}
	}
}

func TestSaveAndResolve_RoundTripAndMasking(t *testing.T) {
	r, ctx := newResolver(t)

	sv, err := r.Save(ctx, "0xadmin", SaveInput{
		Slot: "assistant.chat", Provider: "openai_compat",
		APIKey: "sk-test-1234567890abcdef", BaseURL: "https://integrate.api.nvidia.com/v1",
		Model: "meta/llama-3.1-70b-instruct",
	})
	if err != nil {
		t.Fatalf("Save: %v", err)
	}
	if !sv.KeySet || sv.KeyMasked == "" {
		t.Fatalf("saved slot didn't report a masked key: %+v", sv)
	}
	if sv.KeyMasked == "sk-test-1234567890abcdef" {
		t.Fatal("KeyMasked leaked the plaintext key")
	}

	view, err := r.View(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, s := range view {
		if s.Slot == "assistant.chat" {
			found = true
			if !s.IsActive || s.Provider != "openai_compat" {
				t.Fatalf("assistant.chat view wrong: %+v", s)
			}
		}
	}
	if !found {
		t.Fatal("assistant.chat missing from View")
	}

	p, active := r.ChatProvider(ctx, "assistant.chat")
	if !active || p == nil {
		t.Fatalf("ChatProvider(assistant.chat) = (%v, %v), want a provider", p, active)
	}
	if p.Name() != "openai-compat" {
		t.Fatalf("provider name = %q, want openai-compat", p.Name())
	}
}

func TestSave_RetainsKeyOnEmptyWithSameProvider(t *testing.T) {
	r, ctx := newResolver(t)
	first, err := r.Save(ctx, "0xadmin", SaveInput{
		Slot: "mcpbridge.infer", Provider: "anthropic", APIKey: "sk-ant-abcdefghijk",
	})
	if err != nil {
		t.Fatal(err)
	}
	second, err := r.Save(ctx, "0xadmin", SaveInput{
		Slot: "mcpbridge.infer", Provider: "anthropic", APIKey: "", Model: "haiku",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !second.KeySet || second.KeyMasked != first.KeyMasked {
		t.Fatalf("key not retained across empty-key resave: first=%+v second=%+v", first, second)
	}
}

func TestSave_KeyDroppedOnProviderChange(t *testing.T) {
	r, ctx := newResolver(t)
	if _, err := r.Save(ctx, "0xadmin", SaveInput{
		Slot: "mcpbase.case", Provider: "anthropic", APIKey: "sk-ant-abcdefghijk",
	}); err != nil {
		t.Fatal(err)
	}
	changed, err := r.Save(ctx, "0xadmin", SaveInput{
		Slot: "mcpbase.case", Provider: "openai_compat", BaseURL: "http://localhost:11434/v1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if changed.KeySet {
		t.Fatalf("switching provider without a new key must not carry over the old one: %+v", changed)
	}
}

func TestSave_ValidationErrors(t *testing.T) {
	r, ctx := newResolver(t)
	cases := []SaveInput{
		{Slot: "no.such.slot", Provider: "anthropic"},
		{Slot: "assistant.chat", Provider: "not-a-real-provider"},
		{Slot: "assistant.chat", Provider: "openai_compat"}, // missing base_url
	}
	for _, in := range cases {
		if _, err := r.Save(ctx, "0xadmin", in); err == nil {
			t.Fatalf("Save(%+v) succeeded, want a validation error", in)
		}
	}
}

func TestSave_KeepsHistorySingleActiveRow(t *testing.T) {
	r, ctx := newResolver(t)
	if _, err := r.Save(ctx, "0xadmin", SaveInput{Slot: "lore.distill", Provider: "anthropic", APIKey: "sk-ant-first-key12"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Save(ctx, "0xadmin", SaveInput{Slot: "lore.distill", Provider: "anthropic", APIKey: "sk-ant-second-key1"}); err != nil {
		t.Fatal(err)
	}
	var rows int64
	r.db.Table("ai_configurations").Where("slot = ?", "lore.distill").Count(&rows)
	if rows != 2 {
		t.Fatalf("expected 2 historical rows for lore.distill, got %d", rows)
	}
	var active int64
	r.db.Table("ai_configurations").Where("slot = ? AND is_active = ?", "lore.distill", true).Count(&active)
	if active != 1 {
		t.Fatalf("expected exactly 1 active row for lore.distill, got %d", active)
	}
}

func TestChatProvider_NoOverrideReturnsInactive(t *testing.T) {
	r, ctx := newResolver(t)
	p, active := r.ChatProvider(ctx, "legend.agent")
	if active || p != nil {
		t.Fatalf("ChatProvider with no saved row = (%v, %v), want (nil, false)", p, active)
	}
}

func TestChatProvider_DisabledReturnsActiveNilProvider(t *testing.T) {
	r, ctx := newResolver(t)
	if _, err := r.Save(ctx, "0xadmin", SaveInput{Slot: "lore.distill", Provider: "disabled"}); err != nil {
		t.Fatal(err)
	}
	p, active := r.ChatProvider(ctx, "lore.distill")
	if !active || p != nil {
		t.Fatalf("ChatProvider(disabled) = (%v, %v), want (nil, true)", p, active)
	}
}

func TestEmbedder_OpenAICompatAndLocal(t *testing.T) {
	r, ctx := newResolver(t)
	if _, err := r.Save(ctx, "0xadmin", SaveInput{
		Slot: "aipipeline.embed", Provider: "openai_compat", BaseURL: "http://localhost:11434/v1", Model: "nomic-embed-text",
	}); err != nil {
		t.Fatal(err)
	}
	e, active := r.Embedder(ctx, "aipipeline.embed")
	if !active || e == nil {
		t.Fatalf("Embedder(openai_compat) = (%v, %v), want an embedder", e, active)
	}

	if _, err := r.Save(ctx, "0xadmin", SaveInput{Slot: "lore.embed", Provider: "local"}); err != nil {
		t.Fatal(err)
	}
	e2, active2 := r.Embedder(ctx, "lore.embed")
	if !active2 || e2 == nil {
		t.Fatalf("Embedder(local) = (%v, %v), want an embedder", e2, active2)
	}
}

func TestEmbedder_NoOverrideReturnsInactive(t *testing.T) {
	r, ctx := newResolver(t)
	e, active := r.Embedder(ctx, "lore.embed")
	if active || e != nil {
		t.Fatalf("Embedder with no saved row = (%v, %v), want (nil, false)", e, active)
	}
}

func TestTest_ValidatesBeforePinging(t *testing.T) {
	r, ctx := newResolver(t)
	res := r.Test(ctx, TestInput{Provider: "anthropic"}) // no api key
	if res.Success || res.Message == "" {
		t.Fatalf("Test(anthropic, no key) = %+v, want a failure message", res)
	}
	res2 := r.Test(ctx, TestInput{Provider: "openai_compat"}) // no base_url
	if res2.Success || res2.Message == "" {
		t.Fatalf("Test(openai_compat, no base_url) = %+v, want a failure message", res2)
	}
	res3 := r.Test(ctx, TestInput{}) // no provider at all
	if res3.Success || res3.Message == "" {
		t.Fatalf("Test(no provider) = %+v, want a failure message", res3)
	}
}

func TestSave_UnconfiguredEncryptionKeyRejected(t *testing.T) {
	db := testutil.NewTestDB(t)
	r := NewResolver(db, "") // no encryption key
	if _, err := r.Save(context.Background(), "0xadmin", SaveInput{Slot: "lore.distill", Provider: "disabled"}); err == nil {
		t.Fatal("Save with no encryption key configured should be rejected")
	}
}

// Ensure the sqlite test path (dialect-agnostic) is exercised through GORM's
// normal query builder, not raw SQL — activeRow's ordering must still pick
// the most recent row deterministically across the two Postgres/sqlite
// dialects testutil bridges (services/CLAUDE.md convention).
func TestActiveRow_OrdersByNewestID(t *testing.T) {
	r, ctx := newResolver(t)
	if _, err := r.Save(ctx, "0xadmin", SaveInput{Slot: "legend.agent", Provider: "anthropic", APIKey: "sk-ant-key-one12345"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Save(ctx, "0xadmin", SaveInput{Slot: "legend.agent", Provider: "openai_compat", BaseURL: "http://localhost:8000/v1"}); err != nil {
		t.Fatal(err)
	}
	row, err := r.activeRow(ctx, "legend.agent")
	if err != nil || row.Provider != "openai_compat" {
		t.Fatalf("activeRow = (%+v, %v), want the newest (openai_compat) row", row, err)
	}
}
