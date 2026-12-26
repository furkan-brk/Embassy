package aiconfig

import (
	"context"
	"testing"

	"github.com/agenttale/shared/pkg/database"
)

// A standalone/DB-less binary can construct a Resolver with a nil handle and
// never get a database. That must degrade to "no override", not panic.
func TestResolverWithoutDatabase(t *testing.T) {
	prev := database.DB
	database.DB = nil
	t.Cleanup(func() { database.DB = prev })

	r := NewResolver(nil, "")
	ctx := context.Background()

	if p, active := r.ChatProvider(ctx, "lore.distill"); active || p != nil {
		t.Fatalf("ChatProvider = (%v, %v), want (nil, false)", p, active)
	}
	if e, active := r.Embedder(ctx, "lore.embed"); active || e != nil {
		t.Fatalf("Embedder = (%v, %v), want (nil, false)", e, active)
	}
	if _, _, _, _, active := r.ResolveRaw(ctx, "assistant.chat"); active {
		t.Fatal("ResolveRaw active = true, want false")
	}
}
