package embassyfed

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
)

func TestTemplateWorkspaceLifecycle(t *testing.T) {
	ctx := context.Background()
	a, _, _, _ := newPair(t)
	svc := a.svc
	def, example := wmsTemplate()
	workspace := func(op string) map[string]any {
		t.Helper()
		result, err := svc.TemplateWorkspace(ctx, "off-a", op, def, example)
		require.NoError(t, err)
		return result
	}
	workspace("draft")
	data, err := json.Marshal(workspace(""))
	require.NoError(t, err)
	require.Contains(t, string(data), "wms-stock")
	require.NotContains(t, string(data), "SKU-1001")
	preview := workspace("preview")
	tpl, err := svc.CreateTemplate(ctx, "off-a", def, example)
	require.NoError(t, err)
	require.Equal(t, tpl.TemplateHash, preview["templateHash"])
	require.Empty(t, workspace("")["items"])
	def.Version = tpl.Version
	workspace("archived")
	visible, err := svc.Templates(ctx)
	require.NoError(t, err)
	require.Empty(t, visible)
	saved, err := svc.TemplateByHash(ctx, tpl.TemplateHash)
	require.NoError(t, err)
	require.Equal(t, tpl.TemplateHash, saved.TemplateHash)
	workspace("restore")
	visible, err = svc.Templates(ctx)
	require.NoError(t, err)
	require.Len(t, visible, 1)
}

func TestLinkCapabilityAndTermsTransport(t *testing.T) {
	ctx := context.Background()
	a, b, _, _ := newPair(t)
	client := Client{Self: a.key.addr, Sign: a.key.sign}
	_, err := client.LinkCapabilities(ctx, b.srv.URL, b.key.addr)
	require.Error(t, err, "legacy peer")
	hash := strings.Repeat("a", 64)
	doc := json.RawMessage(`{"callsPerHour":1,"tools":["erp/r&d"],"v":2,"validUntil":2000000000}`)
	srv := httptest.NewServer(NewServer(ServerConfig{
		DB: b.db, Registry: newRegistry(a.key.addr, b.key.addr), API: b.svc, Self: b.key.addr,
		LinkCatalog: func(_ context.Context, caller common.Address) ([]string, bool) {
			return []string{"erp/r&d"}, caller == a.key.addr
		},
		ScopeList: func(context.Context, string, string, string) ([]string, bool, error) { return nil, false, nil },
		ScopeDocument: func(_ context.Context, from, to, h string) json.RawMessage {
			if from == a.key.addr.Hex() && to == b.key.addr.Hex() && h == hash {
				return doc
			}
			return nil
		},
	}))
	defer srv.Close()
	tools, err := client.LinkCapabilities(ctx, srv.URL, b.key.addr)
	require.NoError(t, err)
	require.Equal(t, []string{"erp/r&d"}, tools)
	_, err = client.LinkCapabilities(ctx, srv.URL, a.key.addr)
	require.Error(t, err, "wrong peer")
	got, err := client.FetchTerms(ctx, srv.URL, a.key.addr, b.key.addr, hash)
	require.NoError(t, err)
	require.Equal(t, doc, got)
	_, err = client.FetchTerms(ctx, srv.URL, b.key.addr, a.key.addr, hash)
	require.Error(t, err, "wrong direction")
}
