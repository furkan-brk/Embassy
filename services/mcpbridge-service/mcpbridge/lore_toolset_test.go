package mcpbridge

import (
	"context"
	"testing"

	"github.com/agenttale/shared/pkg/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeLoreBridge struct {
	searchWallet, searchSlug, searchQuery string
	searchTopK                            int
	listSlug                              string
}

func (f *fakeLoreBridge) Search(_ context.Context, wallet, slug, query string, topK int) (string, error) {
	f.searchWallet, f.searchSlug, f.searchQuery, f.searchTopK = wallet, slug, query, topK
	return "[Handbook]\ncredits are metered on monad", nil
}
func (f *fakeLoreBridge) ListDocuments(_ context.Context, _, slug string) (string, error) {
	f.listSlug = slug
	return "- Handbook [ready, 4 chunk(s)]\n", nil
}

func TestImportLoreCreatesToolset(t *testing.T) {
	svc, _ := newTestService(t)
	ts, err := svc.ImportLore(context.Background(), "0xowner", "handbook", "")
	require.NoError(t, err)
	assert.Equal(t, KindLore, ts.Kind)
	assert.Equal(t, "lore://handbook", ts.BaseURL)
	assert.Equal(t, "lore-handbook", ts.Slug)

	_, defs, err := svc.GetBySlug(ts.Slug)
	require.NoError(t, err)
	names := []string{defs[0].Name, defs[1].Name}
	assert.ElementsMatch(t, []string{"search_lore", "list_documents"}, names)
}

func TestCallLoreDispatch(t *testing.T) {
	svc, _ := newTestService(t)
	exec := NewExecutor(svc, nil)
	fb := &fakeLoreBridge{}
	exec.SetLoreBridge(fb)

	ts, err := svc.ImportLore(context.Background(), "0xowner", "handbook", "KB")
	require.NoError(t, err)
	_, defs, _ := svc.GetBySlug(ts.Slug)

	// search_lore — owner call, no spend gate needed.
	res, err := exec.Call(context.Background(), ts, defs, "0xowner", "test", "search_lore",
		map[string]any{"query": "how are credits metered", "top_k": float64(3)}, 0)
	require.NoError(t, err)
	assert.False(t, res.IsError)
	assert.Contains(t, res.Content[0].Text, "credits are metered")
	assert.Equal(t, "handbook", fb.searchSlug)
	assert.Equal(t, "how are credits metered", fb.searchQuery)
	assert.Equal(t, 3, fb.searchTopK)

	// list_documents
	res, err = exec.Call(context.Background(), ts, defs, "0xowner", "test", "list_documents", nil, 0)
	require.NoError(t, err)
	assert.Contains(t, res.Content[0].Text, "Handbook [ready")
	assert.Equal(t, "handbook", fb.listSlug)

	// missing query → tool error, not a crash
	res, err = exec.Call(context.Background(), ts, defs, "0xowner", "test", "search_lore", map[string]any{}, 0)
	require.NoError(t, err)
	assert.True(t, res.IsError)
}

func TestCallLoreWithoutBridge(t *testing.T) {
	svc, _ := newTestService(t)
	exec := NewExecutor(svc, nil) // no SetLoreBridge
	ts := &models.ToolSet{Kind: KindLore, BaseURL: "lore://x", OwnerWallet: "0xo"}
	defs := []models.ToolDef{{Name: "search_lore", Status: "active", InputSchema: loreSearchSchema}}
	res, err := exec.Call(context.Background(), ts, defs, "0xo", "t", "search_lore", map[string]any{"query": "q"}, 0)
	require.NoError(t, err)
	assert.True(t, res.IsError)
	assert.Contains(t, res.Content[0].Text, "lore bridge not available")
}
