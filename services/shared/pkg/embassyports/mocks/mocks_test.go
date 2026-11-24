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
	if err := s.CheckRunAllowed(context.Background(), "ag-1", time.Now()); !errors.Is(err, embassyports.ErrNotImplemented) {
		t.Fatalf("err = %v, want ErrNotImplemented", err)
	}
}

func TestFnFieldIsUsed(t *testing.T) {
	var gotID string
	s := &mocks.IAgreementState{
		CheckRunAllowedFn: func(_ context.Context, id string, _ time.Time) error {
			gotID = id
			return embassyports.ErrRunLimitReached
		},
	}
	if err := s.CheckRunAllowed(context.Background(), "ag-7", time.Now()); !errors.Is(err, embassyports.ErrRunLimitReached) || gotID != "ag-7" {
		t.Fatalf("err = %v, id = %q", err, gotID)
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

// A method without results (Lock) and a channel-returning one must not panic.
func TestNoResultAndZeroValues(t *testing.T) {
	v := &mocks.IKeyringVault{}
	v.Lock()
	if v.Unlocked() {
		t.Fatal("zero bool expected")
	}
	ch, cancel := (&mocks.IFinalizedEvents{}).Subscribe(context.Background(), embassyports.EventFilter{})
	if ch != nil || cancel != nil {
		t.Fatal("zero values expected")
	}
}
