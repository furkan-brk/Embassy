package chaintq

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/eip712"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/testsuite"
)

type fakeAgreements struct {
	from  common.Address
	hash  string
	err   error
	calls []string
	last  []interface{}
}

func (f *fakeAgreements) rec(op string, args ...interface{}) (string, error) {
	f.calls = append(f.calls, op)
	f.last = args
	return f.hash, f.err
}
func (f *fakeAgreements) Propose(_ context.Context, p eip712.Proposal, a chain.OfficerAuth) (string, error) {
	return f.rec("propose", p, a)
}
func (f *fakeAgreements) Accept(_ context.Context, id [32]byte, a chain.OfficerAuth) (string, error) {
	return f.rec("accept", id, a)
}
func (f *fakeAgreements) Reject(_ context.Context, id, r [32]byte, a chain.OfficerAuth) (string, error) {
	return f.rec("reject", id, r, a)
}
func (f *fakeAgreements) Cancel(_ context.Context, id [32]byte, a chain.OfficerAuth) (string, error) {
	return f.rec("cancel", id, a)
}
func (f *fakeAgreements) RequestCancellation(_ context.Context, id [32]byte, a chain.OfficerAuth) (string, error) {
	return f.rec("requestCancellation", id, a)
}
func (f *fakeAgreements) AnchorReport(_ context.Context, id, r, c [32]byte, a chain.OfficerAuth) (string, error) {
	return f.rec("anchorReport", id, r, c, a)
}
func (f *fakeAgreements) ConfirmReceipt(_ context.Context, id, r [32]byte) (string, error) {
	return f.rec("confirmReceipt", id, r)
}
func (f *fakeAgreements) DisputeReport(_ context.Context, id, r, c [32]byte) (string, error) {
	return f.rec("disputeReport", id, r, c)
}
func (f *fakeAgreements) AnchorAuditHead(_ context.Context, i uint64, h [32]byte) (string, error) {
	return f.rec("anchorAuditHead", i, h)
}
func (f *fakeAgreements) From() common.Address { return f.from }

var (
	h32a = "0x" + strings.Repeat("aa", 32)
	h32b = "0x" + strings.Repeat("bb", 32)
	sig  = "0x" + strings.Repeat("11", 64) + "1c"
)

func TestAgreementWrite_EveryOpReachesTheClient(t *testing.T) {
	f := &fakeAgreements{hash: "0xfeed", from: common.HexToAddress("0x01")}
	a := &Activities{Agreements: f}
	ctx := context.Background()
	prov := "0x0000000000000000000000000000000000000002"
	ins := []AgreementWriteInput{
		{Op: AgreementOpPropose, AgreementID: h32a, Provider: prov, TemplateHash: h32b, TermsHash: h32b, ValidUntil: 9, MaxRuns: 2, Deadline: "100", Signature: sig},
		{Op: AgreementOpAccept, AgreementID: h32a, Deadline: "100", Signature: sig},
		{Op: AgreementOpReject, AgreementID: h32a, Deadline: "100", Signature: sig},
		{Op: AgreementOpCancel, AgreementID: h32a, Deadline: "100", Signature: sig},
		{Op: AgreementOpRequestCancellation, AgreementID: h32a, Deadline: "100", Signature: sig},
		{Op: AgreementOpAnchorReport, AgreementID: h32a, ReportID: h32b, ContentHash: h32b, Deadline: "100", Signature: sig},
		{Op: AgreementOpConfirmReceipt, AgreementID: h32a, ReportID: h32b},
		{Op: AgreementOpDisputeReport, AgreementID: h32a, ReportID: h32b, ComputedHash: h32b},
	}
	for _, in := range ins {
		res, err := a.AgreementWrite(ctx, in)
		require.NoError(t, err, in.Op)
		require.Equal(t, "0xfeed", res.TxHash)
	}
	res, err := a.AuditHeadWrite(ctx, AgreementWriteInput{Op: AgreementOpAnchorAuditHead, AuditIndex: 7, HeadHash: h32a})
	require.NoError(t, err)
	require.Equal(t, "0xfeed", res.TxHash)
	require.Equal(t, []string{"propose", "accept", "reject", "cancel", "requestCancellation", "anchorReport",
		"confirmReceipt", "disputeReport", "anchorAuditHead"}, f.calls)

	// The proposal's requester is always the chain worker's own address.
	f.calls = nil
	_, _ = a.AgreementWrite(ctx, ins[0])
	p := f.last[0].(eip712.Proposal)
	require.Equal(t, f.from, p.Requester)
	require.Equal(t, uint32(2), p.MaxRuns)
	require.Equal(t, int64(100), p.Deadline.Int64())
}

func TestAgreementWrite_BadInputNeverSent(t *testing.T) {
	f := &fakeAgreements{}
	a := &Activities{Agreements: f}
	ctx := context.Background()
	cases := map[string]struct {
		in   AgreementWriteInput
		want string
	}{
		"bad id":        {AgreementWriteInput{Op: AgreementOpAccept, AgreementID: "0x12", Deadline: "1", Signature: sig}, ErrTypeEmbassyAgreementBadInput},
		"bad provider":  {AgreementWriteInput{Op: AgreementOpPropose, AgreementID: h32a, Provider: "x", TemplateHash: h32a, TermsHash: h32a}, ErrTypeEmbassyAgreementBadInput},
		"bad deadline":  {AgreementWriteInput{Op: AgreementOpAccept, AgreementID: h32a, Deadline: "-1", Signature: sig}, ErrTypeEmbassyOfficerSignature},
		"short sig":     {AgreementWriteInput{Op: AgreementOpAccept, AgreementID: h32a, Deadline: "1", Signature: "0x00"}, ErrTypeEmbassyOfficerSignature},
		"no report id":  {AgreementWriteInput{Op: AgreementOpConfirmReceipt, AgreementID: h32a}, ErrTypeEmbassyAgreementBadInput},
		"unknown op":    {AgreementWriteInput{Op: "steal", AgreementID: h32a}, ErrTypeEmbassyAgreementBadInput},
		"bad head hash": {AgreementWriteInput{Op: AgreementOpAnchorAuditHead, AuditIndex: 1, HeadHash: "zz"}, ErrTypeEmbassyAgreementBadInput},
	}
	for name, tc := range cases {
		var err error
		if tc.in.Op == AgreementOpAnchorAuditHead {
			_, err = a.AuditHeadWrite(ctx, tc.in)
		} else {
			_, err = a.AgreementWrite(ctx, tc.in)
		}
		typ, _ := appErrType(t, err)
		require.Equal(t, tc.want, typ, name)
	}
	require.Empty(t, f.calls)

	_, err := (&Activities{}).AgreementWrite(ctx, AgreementWriteInput{})
	typ, _ := appErrType(t, err)
	require.Equal(t, ErrTypeNotConfigured, typ)
}

func TestAgreementWrite_TypedRevertOutcomes(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{&chain.ErrNotOfficer{Signer: common.HexToAddress("0xaa")}, ErrTypeEmbassyNotOfficer},
		{fmt.Errorf("sim: %w", chain.ErrInvalidSignature), ErrTypeEmbassyOfficerSignature},
		{chain.ErrSignatureExpired, ErrTypeEmbassyOfficerSignature},
		{chain.ErrWrongParty, ErrTypeEmbassyWrongParty},
		{chain.ErrAgreementNotActive, ErrTypeEmbassyAgreementState},
		{chain.ErrReportExists, ErrTypeEmbassyAgreementState},
		{chain.ErrInvalidAuditIndex, ErrTypeEmbassyAgreementState},
		{chain.ErrZeroMaxRuns, ErrTypeEmbassyAgreementBadInput},
		{&chain.ErrNodeInactive{}, ErrTypeEmbassyNodeInactive},
		{chain.ErrPaused, ErrTypeEmbassyPaused},
		{errors.New("send tx: insufficient funds for gas"), ErrTypeInsufficientFunds},
	}
	for _, tc := range cases {
		f := &fakeAgreements{err: tc.err, hash: ""}
		_, err := (&Activities{Agreements: f}).AgreementWrite(context.Background(),
			AgreementWriteInput{Op: AgreementOpConfirmReceipt, AgreementID: h32a, ReportID: h32b})
		typ, _ := appErrType(t, err)
		require.Equal(t, tc.want, typ, "%v", tc.err)
	}
	// An ambiguous mined revert carries the tx hash in Details.
	f := &fakeAgreements{err: fmt.Errorf("mined: %w: %w", chain.ErrTxReverted, chain.ErrReportNotAnchored), hash: "0xdead"}
	_, err := (&Activities{Agreements: f}).AgreementWrite(context.Background(),
		AgreementWriteInput{Op: AgreementOpConfirmReceipt, AgreementID: h32a, ReportID: h32b})
	typ, hash := appErrType(t, err)
	require.Equal(t, ErrTypeEmbassyAgreementState, typ)
	require.Equal(t, "0xdead", hash)
}

func TestAgreementWorkflowID_Deterministic(t *testing.T) {
	a := AgreementWorkflowID(AgreementWriteInput{Op: AgreementOpAnchorReport, AgreementID: "0xAB", ReportID: "0xCD"})
	require.Equal(t, "embassy-agreement-anchorReport-ab-cd", a)
	require.Equal(t, "embassy-agreement-anchorAuditHead-audit-9",
		AgreementWorkflowID(AgreementWriteInput{Op: AgreementOpAnchorAuditHead, AuditIndex: 9}))
	require.NotEqual(t, AgreementWorkflowID(AgreementWriteInput{Op: AgreementOpAccept, AgreementID: "0x1"}),
		AgreementWorkflowID(AgreementWriteInput{Op: AgreementOpReject, AgreementID: "0x1"}))
}

func TestAgreementWorkflow_RunsOneWriteOnChainQueue(t *testing.T) {
	var s testsuite.WorkflowTestSuite
	env := s.NewTestWorkflowEnvironment()
	f := &fakeAgreements{hash: "0xbeef"}
	env.RegisterActivity(&Activities{Agreements: f})
	env.ExecuteWorkflow(AgreementWorkflow, AgreementWriteInput{Op: AgreementOpAccept, AgreementID: h32a, Deadline: "1", Signature: sig})
	require.NoError(t, env.GetWorkflowError())
	var res TxResult
	require.NoError(t, env.GetWorkflowResult(&res))
	require.Equal(t, "0xbeef", res.TxHash)
	require.Equal(t, []string{"accept"}, f.calls)

	env = s.NewTestWorkflowEnvironment()
	f = &fakeAgreements{hash: "0xcafe"}
	env.RegisterActivity(&Activities{Agreements: f})
	env.ExecuteWorkflow(AgreementWorkflow, AgreementWriteInput{Op: AgreementOpAnchorAuditHead, AuditIndex: 3, HeadHash: h32a})
	require.NoError(t, env.GetWorkflowError())
	require.Equal(t, []string{"anchorAuditHead"}, f.calls)
}
