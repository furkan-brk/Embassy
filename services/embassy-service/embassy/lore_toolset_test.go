package embassy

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
	readLayer                             string
	readChunkID                           uint64
	proposeContent                        string
	memLayer                              string
	graphEntity                           string
	skillQuery                            string
	skillSlug                             string
	wikiQuery                             string
	wikiSlug                              string
	wikiHops                              int
	codeQuery                             string
	codeSymbol                            string
}

func (f *fakeLoreBridge) Search(_ context.Context, wallet, slug, query string, topK int) (string, error) {
	f.searchWallet, f.searchSlug, f.searchQuery, f.searchTopK = wallet, slug, query, topK
	return "[Handbook]\ncredits are metered on monad", nil
}
func (f *fakeLoreBridge) ListDocuments(_ context.Context, _, slug string) (string, error) {
	f.listSlug = slug
	return "- Handbook [ready, 4 chunk(s)]\n", nil
}
func (f *fakeLoreBridge) ReadLore(_ context.Context, _, slug, layer string, chunkID uint64) (string, error) {
	f.readLayer = layer
	f.readChunkID = chunkID
	return "chunk content from layer " + layer, nil
}
func (f *fakeLoreBridge) ProposeMemory(_ context.Context, _, slug, content, _ string) (string, error) {
	f.proposeContent = content
	return "proposed: " + content, nil
}
func (f *fakeLoreBridge) SearchMemory(_ context.Context, _, _, query, layer string, _ int) (string, error) {
	f.memLayer = layer
	return "memory hit: " + query, nil
}
func (f *fakeLoreBridge) GraphNeighbors(_ context.Context, _, _, entity string) (string, error) {
	f.graphEntity = entity
	return "neighbors of " + entity, nil
}
func (f *fakeLoreBridge) SearchSkills(_ context.Context, _, _, query string, _ int) (string, error) {
	f.skillQuery = query
	return "skill: " + query, nil
}
func (f *fakeLoreBridge) GetSkill(_ context.Context, _, _, skillSlug string) (string, error) {
	f.skillSlug = skillSlug
	return "skill body", nil
}
func (f *fakeLoreBridge) WikiSearch(_ context.Context, _, _, query string, _ int) (string, error) {
	f.wikiQuery = query
	return "wiki hit: " + query, nil
}
func (f *fakeLoreBridge) WikiRead(_ context.Context, _, _, pageSlug string, hops int) (string, error) {
	f.wikiSlug = pageSlug
	f.wikiHops = hops
	return "wiki page: " + pageSlug, nil
}
func (f *fakeLoreBridge) CodeSearch(_ context.Context, _, _, query, _ string, _ int) (string, error) {
	f.codeQuery = query
	return "code symbol: " + query, nil
}
func (f *fakeLoreBridge) CodeCallers(_ context.Context, _, _, symbol string) (string, error) {
	f.codeSymbol = symbol
	return "caller of " + symbol, nil
}
func (f *fakeLoreBridge) CodeImpact(_ context.Context, _, _, symbol string, _ int) (string, error) {
	f.codeSymbol = symbol
	return "impact of " + symbol, nil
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
	names := make([]string, len(defs))
	for i, d := range defs {
		names[i] = d.Name
	}
	assert.ElementsMatch(t, []string{
		"search_lore", "list_documents", "read_lore", "propose_memory",
		"search_memory", "graph_neighbors", "search_skills", "get_skill",
		"wiki_search", "wiki_read", "code_search", "code_callers", "code_impact",
	}, names)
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

	// read_lore
	res, err = exec.Call(context.Background(), ts, defs, "0xowner", "test", "read_lore", map[string]any{"layer": "l1", "chunk_id": float64(42)}, 0)
	require.NoError(t, err)
	assert.Contains(t, res.Content[0].Text, "chunk content from layer l1")
	assert.Equal(t, "l1", fb.readLayer)
	assert.Equal(t, uint64(42), fb.readChunkID)

	// propose_memory
	res, err = exec.Call(context.Background(), ts, defs, "0xowner", "test", "propose_memory", map[string]any{"content": "New security rule proposed"}, 0)
	require.NoError(t, err)
	assert.Contains(t, res.Content[0].Text, "New security rule proposed")
	assert.Equal(t, "New security rule proposed", fb.proposeContent)

	// search_memory
	res, err = exec.Call(context.Background(), ts, defs, "0xowner", "test", "search_memory", map[string]any{"query": "auth", "layer": "l2"}, 0)
	require.NoError(t, err)
	assert.Contains(t, res.Content[0].Text, "memory hit: auth")
	assert.Equal(t, "l2", fb.memLayer)

	// graph_neighbors
	res, err = exec.Call(context.Background(), ts, defs, "0xowner", "test", "graph_neighbors", map[string]any{"entity": "Monad"}, 0)
	require.NoError(t, err)
	assert.Contains(t, res.Content[0].Text, "neighbors of Monad")
	assert.Equal(t, "Monad", fb.graphEntity)

	// search_skills & get_skill
	res, err = exec.Call(context.Background(), ts, defs, "0xowner", "test", "search_skills", map[string]any{"query": "deploy"}, 0)
	require.NoError(t, err)
	assert.Contains(t, res.Content[0].Text, "skill: deploy")
	res, err = exec.Call(context.Background(), ts, defs, "0xowner", "test", "get_skill", map[string]any{"skill_slug": "canary-deploy"}, 0)
	require.NoError(t, err)
	assert.Equal(t, "canary-deploy", fb.skillSlug)

	// wiki_search & wiki_read
	res, err = exec.Call(context.Background(), ts, defs, "0xowner", "test", "wiki_search", map[string]any{"query": "runbook"}, 0)
	require.NoError(t, err)
	assert.Contains(t, res.Content[0].Text, "wiki hit: runbook")
	res, err = exec.Call(context.Background(), ts, defs, "0xowner", "test", "wiki_read", map[string]any{"page_slug": "deploy-guide", "hops": float64(2)}, 0)
	require.NoError(t, err)
	assert.Equal(t, "deploy-guide", fb.wikiSlug)
	assert.Equal(t, 2, fb.wikiHops)

	// code_search, code_callers, code_impact
	res, err = exec.Call(context.Background(), ts, defs, "0xowner", "test", "code_search", map[string]any{"query": "BuildContext"}, 0)
	require.NoError(t, err)
	assert.Contains(t, res.Content[0].Text, "code symbol: BuildContext")
	res, err = exec.Call(context.Background(), ts, defs, "0xowner", "test", "code_callers", map[string]any{"symbol": "BuildContext"}, 0)
	require.NoError(t, err)
	assert.Contains(t, res.Content[0].Text, "caller of BuildContext")
	res, err = exec.Call(context.Background(), ts, defs, "0xowner", "test", "code_impact", map[string]any{"symbol": "BuildContext", "max_depth": float64(3)}, 0)
	require.NoError(t, err)
	assert.Contains(t, res.Content[0].Text, "impact of BuildContext")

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
