package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/llm"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
)

// The usability session of SC-10 (dev/embassy/usability): two real nodes on a
// local chain, the real panel, and two reports waiting for a decision. Every
// participant gets a fresh start, so all of them see the same screens. The
// drafts are fixed text, not model output, for the same reason: one fits the
// task sheet, the other covers the wrong region.
//
// EMBASSY_STUDY_ADDR (127.0.0.1:18443), EMBASSY_STUDY_WEB_DIR (panel build),
// EMBASSY_STUDY_KEY (hex key of the officer's test wallet), EMBASSY_STUDY_STOP
// (the session ends when this file appears), EMBASSY_STUDY_RESULT (JSON file).
func TestStudy_Session(t *testing.T) {
	addr, web, stop := os.Getenv("EMBASSY_STUDY_ADDR"), os.Getenv("EMBASSY_STUDY_WEB_DIR"), os.Getenv("EMBASSY_STUDY_STOP")
	if addr == "" || web == "" || stop == "" {
		t.Skip("EMBASSY_STUDY_ADDR, _WEB_DIR and _STOP are needed")
	}
	host, _, err := net.SplitHostPort(addr)
	require.NoError(t, err)
	require.Equal(t, "127.0.0.1", host, "the study node listens on this computer only")
	key, err := crypto.HexToECDSA(strings.TrimPrefix(os.Getenv("EMBASSY_STUDY_KEY"), "0x"))
	require.NoError(t, err)
	officer := crypto.PubkeyToAddress(key.PublicKey)

	studyOfficer = key
	defer func() { studyOfficer = nil }()
	e := newEvidenceNet(t, "usability")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a, b := e.a.n.Load(), e.b.n.Load()

	schema := `{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","additionalProperties":false,"required":["bolge","toplam_sevkiyat","geciken_sevkiyat","ozet"],"properties":{"bolge":{"type":"string"},"toplam_sevkiyat":{"type":"integer","minimum":0},"geciken_sevkiyat":{"type":"integer","minimum":0},"ozet":{"type":"string","maxLength":300}}}`
	draft := func(region string, total, late int) string {
		return fmt.Sprintf(`{"bolge":"%s","toplam_sevkiyat":%d,"geciken_sevkiyat":%d,"ozet":"%s bölgesinde bu hafta %d sevkiyat yapıldı, %d tanesi gecikti."}`, region, total, late, region, total, late)
	}
	jobs := []struct{ id, name, draft string }{
		{"ege-sevkiyat", "Ege sevkiyat raporu", draft("Ege", 42, 5)},
		{"akdeniz-sevkiyat", "Akdeniz sevkiyat raporu", draft("Karadeniz", 37, 3)},
	}
	store, err := embassy.NewFileStore(t.TempDir())
	require.NoError(t, err)
	script := &scriptProvider{}
	runner := embassy.NewRunner(script, e.wms, store, 5, false)
	b.wireRunner(store, runner, false)
	for _, j := range jobs {
		tpl, err := a.fed.CreateTemplate(ctx, "off-a", embassyfed.TemplateDef{TemplateID: j.id, Name: j.name,
			Purpose: "Bölgenin haftalık sevkiyat sayısı ve gecikenler", Format: "json", MaxBytes: 4096, Schema: json.RawMessage(schema)}, []byte(j.draft))
		require.NoError(t, err)
		e.template = tpl.TemplateHash
		id := e.agreements(t, 1, 4)[0]
		turns := func() []*llm.Response {
			return []*llm.Response{toolTurn("list_shipments", `{"limit":5}`), textTurn(j.draft)}
		}
		script.script = append(turns(), turns()...)
		res, err := runner.BindAgent(ctx, toolsOverride{BindSource: b.bindSource(), classes: map[string]string{"list_shipments": "internal"}},
			embassy.BindRequest{AgreementID: id, AllowList: []string{"list_shipments"}})
		require.NoError(t, err)
		require.True(t, res.Enabled, "%+v", res.DryRun)
		rep, err := runner.RunAssignment(ctx, res.Assignment)
		require.NoError(t, err)
		require.Equal(t, embassy.StateReportPendingApproval, rep.State, "%+v", rep)
	}

	// "Reject and run again" brings the corrected report.
	script.script = []*llm.Response{toolTurn("list_shipments", `{"limit":5}`), textTurn(draft("Akdeniz", 37, 3))}

	b.attachRunner(ctx, store, runner)
	d := embassy.NewDeliverer(store, embassy.RoutingSubmitter{Peer: b.reportDeliverer}, time.Second)
	b.wireDelivery(ctx, d, runner)
	b.decider = runnerDecider{r: runner, n: b}
	go d.Run(ctx)
	go func() {
		for ctx.Err() == nil {
			_ = runner.ReconcileAnchors(ctx, b.reportFed())
			time.Sleep(time.Second)
		}
	}()

	t.Setenv("EMBASSY_WEB_DIR", web)
	panel, err := b.dashboardEdgeHandler(ctx, nil, script, embassy.Config{})
	require.NoError(t, err)
	l, err := net.Listen("tcp", addr)
	require.NoError(t, err)
	srv := &http.Server{Handler: panel, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = srv.Serve(l) }()
	defer srv.Close()
	started := time.Now()
	fmt.Printf("READY http://%s officer=%s\n", strings.Replace(addr, "127.0.0.1", "localhost", 1), common.Address(officer).Hex())

	for time.Since(started) < 2*time.Hour {
		if _, err := os.Stat(stop); err == nil {
			break
		}
		time.Sleep(300 * time.Millisecond)
	}
	reports, err := store.ListReports(func(r embassy.Report) bool { return !r.DryRun })
	require.NoError(t, err)
	out := []map[string]any{}
	for _, r := range reports {
		row := map[string]any{"report": r.UID, "state": r.State, "delivered": r.DeliveredAt != nil}
		if v, err := b.fed.Agreement(ctx, r.AgreementID); err == nil {
			for _, j := range jobs {
				if h, err := b.fed.TemplateByHash(ctx, v.TemplateHash); err == nil && h.TemplateID == j.id {
					row["task"] = j.id
				}
			}
		}
		if r.ApprovedAt != nil {
			row["approved_at"] = r.ApprovedAt.Format(time.RFC3339)
		}
		out = append(out, row)
	}
	raw, _ := json.MarshalIndent(map[string]any{"started": started.Format(time.RFC3339), "ended": time.Now().Format(time.RFC3339), "reports": out}, "", "  ")
	if path := os.Getenv("EMBASSY_STUDY_RESULT"); path != "" {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, raw, 0o644))
	}
	fmt.Printf("RESULT %s\n", raw)
}
