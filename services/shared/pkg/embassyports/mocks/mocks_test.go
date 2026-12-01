package mocks_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/embassyports/mocks"
)

func TestUnsetMethodFailsLoudly(t *testing.T) {
	var s embassyports.IAgreementState = &mocks.IAgreementState{}
	if d, err := s.CheckRunAllowed(context.Background(), "ag-1", time.Now()); !errors.Is(err, embassyports.ErrNotImplemented) || d.Allowed {
		t.Fatalf("decision = %+v, err = %v, want ErrNotImplemented", d, err)
	}
}

func TestFnFieldIsUsed(t *testing.T) {
	var gotID string
	s := &mocks.IAgreementState{
		CheckRunAllowedFn: func(_ context.Context, id string, _ time.Time) (embassyports.Decision, error) {
			gotID = id
			return embassyports.Decision{Reason: "run limit reached"}, nil
		},
	}
	if d, err := s.CheckRunAllowed(context.Background(), "ag-7", time.Now()); err != nil || d.Allowed || gotID != "ag-7" {
		t.Fatalf("decision = %+v, err = %v, id = %q", d, err, gotID)
	}
}

func TestGenericRepoMock(t *testing.T) {
	var r embassyports.AggregateRepo[embassyports.Report] = &mocks.AggregateRepo[embassyports.Report]{
		GetFn: func(_ context.Context, id string) (embassyports.Report, error) {
			return embassyports.Report{ReportID: id}, nil
		},
	}
	got, err := r.Get(context.Background(), "r1")
	if err != nil || got.ReportID != "r1" {
		t.Fatalf("got %+v, %v", got, err)
	}
	if _, err := r.Save(context.Background(), embassyports.Report{}); !errors.Is(err, embassyports.ErrNotImplemented) {
		t.Fatal("unset Save must fail")
	}
}

// A method without error result and a channel-returning one must not panic.
func TestNoErrorResultAndZeroValues(t *testing.T) {
	if got := (&mocks.IRepairPrompt{}).BuildRepairPrompt(nil); got != "" {
		t.Fatal("zero string expected")
	}
	ch, cancel := (&mocks.IFinalizedEvents{}).Subscribe(context.Background(), embassyports.EventFilter{})
	if ch != nil || cancel != nil {
		t.Fatal("zero values expected")
	}
}
