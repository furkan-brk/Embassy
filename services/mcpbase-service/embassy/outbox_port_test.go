package embassy

import (
	"context"
	"errors"
	"testing"

	"github.com/agenttale/shared/pkg/embassyports"
)

func TestOutboxPort_ListAndRetry(t *testing.T) {
	ctx := context.Background()
	s := newTestStore(t)
	for uid, st := range map[string]ReportState{"r-pend": StateReportPendingApproval, "r-appr": StateReportApproved,
		"r-fly": StateReportDelivering, "r-done": StateReportDelivered, "r-dead": StateReportDead} {
		if err := s.SaveReport(Report{UID: uid, State: st, Attempts: 3, LastError: "boom"}); err != nil {
			t.Fatal(err)
		}
	}
	p := OutboxPort{Store: s}
	allPage, err := p.ListEnvelopes(ctx, embassyports.EnvelopeFilter{})
	all := allPage.Items
	if err != nil || len(all) != 4 || allPage.Next != "" {
		t.Fatalf("all = %d %v (pending approval must not be in the outbox)", len(all), err)
	}
	deadPage, _ := p.ListEnvelopes(ctx, embassyports.EnvelopeFilter{Status: "dead"})
	dead := deadPage.Items
	if len(dead) != 1 || dead[0].EnvelopeID != "r-dead" || dead[0].IdempotencyKey != "r-dead" {
		t.Fatalf("dead = %+v", dead)
	}
	one, _ := p.ListEnvelopes(ctx, embassyports.EnvelopeFilter{Limit: 1})
	if len(one.Items) != 1 || one.Next != one.Items[0].EnvelopeID {
		t.Fatalf("limit ignored: %+v", one)
	}
	// Paging with the cursor walks every envelope exactly once.
	seen := map[string]bool{}
	for f := (embassyports.EnvelopeFilter{Limit: 1}); ; {
		pg, err := p.ListEnvelopes(ctx, f)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range pg.Items {
			if seen[e.EnvelopeID] {
				t.Fatalf("envelope %s twice", e.EnvelopeID)
			}
			seen[e.EnvelopeID] = true
		}
		if pg.Next == "" {
			break
		}
		f.Cursor = pg.Next
	}
	if len(seen) != 4 {
		t.Fatalf("paged %d envelopes, want 4", len(seen))
	}
	if err := p.RetryEnvelope(ctx, "r-done"); !errors.Is(err, embassyports.ErrInvalidState) {
		t.Fatalf("retry acked: %v", err)
	}
	if err := p.RetryEnvelope(ctx, "missing"); !errors.Is(err, embassyports.ErrNotFound) {
		t.Fatalf("retry missing: %v", err)
	}
	if err := p.RetryEnvelope(ctx, "r-dead"); err != nil {
		t.Fatal(err)
	}
	r, _, _ := s.LoadReport("r-dead")
	if r.State != StateReportApproved || r.Attempts != 0 || r.LastError != "" {
		t.Fatalf("after retry: %+v", r)
	}
}
