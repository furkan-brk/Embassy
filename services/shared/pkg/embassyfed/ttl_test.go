package embassyfed

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/canon"
)

// F-STO-10: a received envelope is deleted after the TTL, its row keeps the
// evidence (hashes, outcome) and BLOB_EXPIRED is audited exactly once.
func TestSweepInbox_DeletesExpiredEnvelopes(t *testing.T) {
	ctx := context.Background()
	a, b, _, clk, agr, off := activeAgreement(t, 3)
	body := []byte(`{"sku":"SKU-1001","qty":42}`)
	ch, _ := canon.ReportContentHash("json", body)
	dg, deadline, err := b.svc.ApprovalDigest(ctx, agr, "rep-ttl", ch, 0)
	if err != nil {
		t.Fatal(err)
	}
	who, err := b.svc.VerifyOfficer(ctx, dg, off.signHex(t, dg), deadline)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.svc.AnchorReport(ctx, who, agr, "rep-ttl", ch, deadline, off.signHex(t, dg)); err != nil {
		t.Fatal(err)
	}
	if ack, err := b.svc.DeliverReport(ctx, DeliverRequest{AgreementID: agr, UID: "rep-ttl", ContentHash: ch, Format: "json", Body: body}); err != nil || !ack.Accepted {
		t.Fatalf("deliver: %+v %v", ack, err)
	}
	in, err := a.svc.Inbound(ctx, "rep-ttl")
	if err != nil || in.BlobPath == "" {
		t.Fatalf("inbound: %+v %v", in, err)
	}
	if _, err := os.Stat(in.BlobPath); err != nil {
		t.Fatalf("envelope not on disk: %v", err)
	}

	// Inside the window nothing goes.
	if n, err := a.svc.SweepInbox(ctx, clk.now().Add(6*24*time.Hour), 0); err != nil || n != 0 {
		t.Fatalf("early sweep: %d %v", n, err)
	}
	// After 7 days the file goes, the row stays.
	n, err := a.svc.SweepInbox(ctx, clk.now().Add(DefaultInboundTTL+time.Minute), 0)
	if err != nil || n != 1 {
		t.Fatalf("sweep: %d %v", n, err)
	}
	if _, err := os.Stat(in.BlobPath); !os.IsNotExist(err) {
		t.Fatalf("envelope still on disk: %v", err)
	}
	after, err := a.svc.Inbound(ctx, "rep-ttl")
	if err != nil || after.BlobPath != "" || after.Status != in.Status || after.RecomputedHash != in.RecomputedHash {
		t.Fatalf("row after sweep: %+v %v", after, err)
	}
	if strings.Count(a.events(), EvBlobExpired) != 1 {
		t.Fatalf("audit: %s", a.events())
	}
	// Idempotent.
	if n, err := a.svc.SweepInbox(ctx, clk.now().Add(30*24*time.Hour), 0); err != nil || n != 0 {
		t.Fatalf("second sweep: %d %v", n, err)
	}
}

// A file someone already removed still clears its row.
func TestSweepInbox_MissingFileClearsRow(t *testing.T) {
	ctx := context.Background()
	a, b, _, clk, agr, off := activeAgreement(t, 3)
	body := []byte(`{"sku":"SKU-1001","qty":1}`)
	ch, _ := canon.ReportContentHash("json", body)
	dg, deadline, _ := b.svc.ApprovalDigest(ctx, agr, "rep-gone", ch, 0)
	who, _ := b.svc.VerifyOfficer(ctx, dg, off.signHex(t, dg), deadline)
	if _, err := b.svc.AnchorReport(ctx, who, agr, "rep-gone", ch, deadline, off.signHex(t, dg)); err != nil {
		t.Fatal(err)
	}
	if _, err := b.svc.DeliverReport(ctx, DeliverRequest{AgreementID: agr, UID: "rep-gone", ContentHash: ch, Format: "json", Body: body}); err != nil {
		t.Fatal(err)
	}
	in, _ := a.svc.Inbound(ctx, "rep-gone")
	if err := os.Remove(in.BlobPath); err != nil {
		t.Fatal(err)
	}
	if n, err := a.svc.SweepInbox(ctx, clk.now().Add(8*24*time.Hour), 0); err != nil || n != 1 {
		t.Fatalf("sweep: %d %v", n, err)
	}
	if after, _ := a.svc.Inbound(ctx, "rep-gone"); after.BlobPath != "" {
		t.Fatalf("row not cleared: %+v", after)
	}
}
