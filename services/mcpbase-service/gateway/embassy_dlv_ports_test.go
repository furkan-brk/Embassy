package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/embassyports"
)

type fakeDecider struct {
	got []embassy.Decision
	err error
}

func (f *fakeDecider) DecisionRequest(_ context.Context, uid, decision, reason string) (embassy.SigningRequest, error) {
	return embassy.SigningRequest{ReportID: uid, Decision: decision, Reason: reason, Digest: "0xd1", Deadline: 7}, f.err
}

func (f *fakeDecider) Decide(_ context.Context, uid string, d embassy.Decision) (embassy.Report, error) {
	f.got = append(f.got, d)
	if d.Decision == embassy.DecisionRejectRerun {
		return embassy.Report{UID: "agr-2", State: embassy.StateReportPendingApproval}, f.err
	}
	return embassy.Report{UID: uid, State: embassy.StateReportAnchoring}, f.err
}

type fakeInbound struct{}

func (fakeInbound) PreviewInbound(_ context.Context, _, _ string) ([]byte, string, error) {
	return []byte(`{"qty":42}`), "json", nil
}
func (fakeInbound) DownloadInbound(_ context.Context, _, _ string) ([]byte, string, error) {
	return []byte(`{"qty":42}`), "json", nil
}

func (fakeInbound) ChunkVerifiedReport(context.Context, string, string) (embassyports.ChunkingResult, error) {
	return embassyports.ChunkingResult{}, nil
}

func (fakeInbound) RemoveReportFromLore(context.Context, string) error { return nil }

func (fakeInbound) SearchLore(context.Context, string, int) ([]embassyfed.LoreChunk, error) {
	return []embassyfed.LoreChunk{}, nil
}

func TestRequesterCanDownloadWithoutRunner(t *testing.T) {
	ports := NewEmbassyPorts(EmbassyPortsConfig{Inbound: fakeInbound{}})
	got, err := ports.Delivery.DownloadInbound(context.Background(), "officer", "report-1")
	content, _ := got["content"].(json.RawMessage)
	if err != nil || got["format"] != "json" || string(content) != `{"qty":42}` {
		t.Fatalf("download without a runner: %v, %v", got, err)
	}
}

func (fakeInbound) InboundReports(context.Context, int) ([]embassyfed.InboundReport, error) {
	ok := true
	return []embassyfed.InboundReport{{ReportID: "ab", AgreementID: "cd", Status: embassyfed.InboundVerified, SchemaOK: &ok,
		LoreStatus: "indexed", AckJSON: `{"status":"verified","format":"json"}`}}, nil
}

func (fakeInbound) Inbound(_ context.Context, id string) (embassyfed.InboundReport, error) {
	if id == "missing" {
		return embassyfed.InboundReport{}, embassyports.ErrNotFound
	}
	return embassyfed.InboundReport{ReportID: id, Status: embassyfed.InboundDisputed, LoreStatus: "removed", AckJSON: `{"status":"disputed"}`}, nil
}

type fakeDisputeInbound struct {
	fakeInbound
	gotSig string
}

func (f *fakeDisputeInbound) ManualDispute(_ context.Context, _, _, _ string, _ int64, sig string) (map[string]any, error) {
	f.gotSig = sig
	return map[string]any{"status": "pending", "taskId": "task-1"}, nil
}

func TestDeliveryPort_LoreStatusAndDisputeOfficerSig(t *testing.T) {
	ctx := context.Background()
	inb := &fakeDisputeInbound{}
	ports := NewEmbassyPorts(EmbassyPortsConfig{Inbound: inb})

	list, err := ports.Delivery.ListInbound(ctx)
	if err != nil {
		t.Fatalf("ListInbound: %v", err)
	}
	rows := list["reports"].([]map[string]any)
	if len(rows) != 1 || rows[0]["loreStatus"] != "indexed" {
		t.Fatalf("expected loreStatus=indexed in ListInbound, got %+v", rows)
	}
	one, err := ports.Delivery.GetInbound(ctx, "ff")
	if err != nil || one["loreStatus"] != "removed" {
		t.Fatalf("expected loreStatus=removed in GetInbound, got %+v %v", one, err)
	}
	res, err := ports.Delivery.DisputeInbound(ctx, "0xoff", "ff", map[string]any{
		"reason": "schema violation", "deadline": float64(1799000000), "officer_sig": "0xsig",
	})
	if err != nil || res["status"] != "pending" || inb.gotSig != "0xsig" {
		t.Fatalf("DisputeInbound officer_sig fallback: %+v %v sig=%q", res, err, inb.gotSig)
	}
}

// F-DLV-02/03 on the dashboard: an agreement report decision answers the
// message to sign, then applies the signed decision; errors map to codes.
func TestApprovalPort_AgreementDecisions(t *testing.T) {
	ctx := context.Background()
	store := newTestReportStore(t)
	_ = store.SaveReport(embassy.Report{UID: "agr-1", AgreementID: "0xagr", State: embassy.StateReportPendingApproval})
	dec := &fakeDecider{}
	p := NewEmbassyPorts(EmbassyPortsConfig{Store: store, Decider: dec, Inbound: fakeInbound{}})

	res, err := p.Approval.SubmitApprovalDecision(ctx, "0xoff", "agr-1", map[string]any{"decision": "approve"})
	if err != nil || res["needsSignature"] != true {
		t.Fatalf("unsigned: %v %v", res, err)
	}
	if sr := res["toSign"].(embassy.SigningRequest); sr.Digest != "0xd1" || sr.Decision != "approve" {
		t.Fatalf("toSign: %+v", sr)
	}
	res, err = p.Approval.SubmitApprovalDecision(ctx, "0xoff", "agr-1", map[string]any{"decision": "reject", "rerun": true,
		"reason": "again", "signature": "0xsig", "deadline": float64(7)})
	if err != nil || res["decision"] != embassy.DecisionRejectRerun || len(dec.got) != 1 || dec.got[0].Deadline != 7 {
		t.Fatalf("signed: %v %v %+v", res, err, dec.got)
	}
	old, next := res["report"].(map[string]any), res["rerun"].(map[string]any)
	if old["reportId"] != "agr-1" || old["state"] != "rejected" || next["reportId"] != "agr-2" || next["state"] != "pending_approval" {
		t.Fatalf("rerun must keep the original and successor distinct: %+v", res)
	}
	for _, c := range []struct {
		err  error
		code string
	}{
		{fmt.Errorf("%w: 0xabc", embassyfed.ErrNotOfficer), ErrCodeNotOfficer},
		{embassy.ErrTamper, ErrCodeTamperDetected},
		{embassy.ErrDecisionState, ErrCodeConflict},
		{embassyfed.ErrSignatureExpired, ErrCodeSignatureInvalid},
		{embassy.ErrReasonRequired, ErrCodeBadRequest},
		{embassyfed.ErrNoChain, ErrCodeServiceUnavailable},
		{fmt.Errorf("%w: full", embassyports.ErrRunLimitReached), ErrCodeRunLimitReached},
	} {
		dec.err = c.err
		_, err := p.Approval.SubmitApprovalDecision(ctx, "0xoff", "agr-1", map[string]any{"decision": "approve", "signature": "0xs"})
		if got := catalogCode(err); got != c.code {
			t.Errorf("%v → %s, want %s", c.err, got, c.code)
		}
	}
	// A local platform report cannot appear approved through a mock response.
	if res, err := p.Approval.SubmitApprovalDecision(ctx, "a", "rep-pending", map[string]any{"decision": "approve"}); catalogCode(err) != ErrCodeServiceUnavailable || res != nil {
		t.Fatalf("platform report: %v %v", res, err)
	}

	// F-DLV-07 / F-GW-04: inbound list and detail are real.
	list, err := p.Delivery.ListInbound(ctx)
	if err != nil || list["total"] != 1 {
		t.Fatalf("inbound list: %v %v", list, err)
	}
	if one, err := p.Delivery.GetInbound(ctx, "ff"); err != nil || one["status"] != embassyfed.InboundDisputed {
		t.Fatalf("inbound get: %v %v", one, err)
	}
	if _, err := p.Delivery.GetInbound(ctx, "missing"); catalogCode(err) != ErrCodeNotFound {
		t.Fatalf("missing inbound: %v", err)
	}
}
