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
	all, err := p.ListEnvelopes(ctx, embassyports.EnvelopeFilter{})
	if err != nil || len(all) != 4 {
		t.Fatalf("all = %d %v (pending approval must not be in the outbox)", len(all), err)
	}
	dead, _ := p.ListEnvelopes(ctx, embassyports.EnvelopeFilter{Status: "dead"})
	if len(dead) != 1 || dead[0].EnvelopeID != "r-dead" || dead[0].IdempotencyKey != "r-dead" {
		t.Fatalf("dead = %+v", dead)
	}
	if one, _ := p.ListEnvelopes(ctx, embassyports.EnvelopeFilter{Limit: 1}); len(one) != 1 {
		t.Fatalf("limit ignored: %d", len(one))
	}
	if err := p.RetryEnvelope(ctx, "r-done"); !errors.Is(err, embassyports.ErrConflict) {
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
