package chaintq

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"testing"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassyblob"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/testutil"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
)

type fakeJobs struct {
	err      error
	hash     string
	id       *big.Int
	gotID    *big.Int
	gotRsn   chain.ReasonCode
	link     chain.EmbassyLink
	revokeAt uint32
}

func (f *fakeJobs) CreateJob(_ context.Context, _ common.Address, _ uint32, _, _ [32]byte, _ uint32) (*big.Int, string, error) {
	return f.id, f.hash, f.err
}
func (f *fakeJobs) AcceptJob(_ context.Context, id *big.Int) (string, error) {
	f.gotID = id
	return f.hash, f.err
}
func (f *fakeJobs) RejectJob(_ context.Context, id *big.Int, r chain.ReasonCode) (string, error) {
	f.gotID, f.gotRsn = id, r
	return f.hash, f.err
}
func (f *fakeJobs) CancelJob(_ context.Context, id *big.Int) (string, error) {
	f.gotID = id
	return f.hash, f.err
}
func (f *fakeJobs) CompleteJob(_ context.Context, id *big.Int, _, _ [32]byte, _ uint32, _ bool) (string, error) {
	f.gotID = id
	return f.hash, f.err
}
func (f *fakeJobs) Link(context.Context, common.Address, common.Address) (chain.EmbassyLink, error) {
	return f.link, nil
}
func (f *fakeJobs) RevokedAtVersion(context.Context, common.Address, common.Address) (uint32, error) {
	return f.revokeAt, nil
}

var hex32a = strings.Repeat("ab", 32)

func appErrType(t *testing.T, err error) (string, string) {
	t.Helper()
	var app *temporal.ApplicationError
	require.True(t, errors.As(err, &app), "want ApplicationError, got %v", err)
	require.True(t, app.NonRetryable(), "embassy writes must never be retried")
	var h string
	if app.HasDetails() {
		_ = app.Details(&h)
	}
	return app.Type(), h
}

func TestEmbassyWrites_TypedRevertReasons(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{fmt.Errorf("chain: acceptJob simulation: %w", chain.ErrLinkNotActive), ErrTypeEmbassyLinkNotActive},
		{fmt.Errorf("chain: createJob simulation: %w", &chain.ErrStaleKeyVersion{Provided: 1, Current: 2}), ErrTypeEmbassyStaleKey},
		{fmt.Errorf("x: %w", &chain.ErrNodeInactive{}), ErrTypeEmbassyNodeInactive},
		{fmt.Errorf("chain: acceptJob: %w: %w", chain.ErrTxReverted, chain.ErrJobNotOpen), ErrTypeEmbassyJobNotOpen}, // mined revert, replayed reason
		{fmt.Errorf("x: %w", chain.ErrJobNotAccepted), ErrTypeEmbassyJobNotAccepted},
		{fmt.Errorf("x: %w", chain.ErrNotJobRecipient), ErrTypeEmbassyNotJobParty},
		{fmt.Errorf("x: %w", chain.ErrNotJobSender), ErrTypeEmbassyNotJobParty},
		{fmt.Errorf("x: %w", chain.ErrPaused), ErrTypeEmbassyPaused},
		{errors.New("rpc exploded"), ErrTypeTxFailed},
	}
	for _, c := range cases {
		a := &Activities{EmbassyJobs: &fakeJobs{err: c.err, hash: "0xfeed"}}
		_, err := a.AcceptJob(context.Background(), JobInput{JobID: "7"})
		typ, _ := appErrType(t, err)
		require.Equal(t, c.want, typ, "for %v", c.err)
	}
}

func TestEmbassyWrites_AmbiguousCarriesHashAndTimeoutIsPending(t *testing.T) {
	h := common.HexToHash("0x01")
	a := &Activities{EmbassyJobs: &fakeJobs{err: &chain.ErrSendAmbiguous{TxHash: h, Err: errors.New("eof")}, hash: h.Hex()}}
	_, err := a.CancelJob(context.Background(), JobInput{JobID: "1"})
	typ, hash := appErrType(t, err)
	require.Equal(t, ErrTypeSendAmbiguous, typ)
	require.Equal(t, h.Hex(), hash)

	a = &Activities{EmbassyJobs: &fakeJobs{err: chain.ErrReceiptTimeout, hash: "0xabc"}}
	res, err := a.CompleteJob(context.Background(), CompleteJobInput{JobID: "1", ResultHash: hex32a, ResultBlobID: hex32a})
	require.NoError(t, err)
	require.True(t, res.Pending)
	require.Equal(t, "0xabc", res.TxHash)

	// createJob receipt timeout: no id, Pending → caller resolves from the index.
	a = &Activities{EmbassyJobs: &fakeJobs{err: chain.ErrReceiptTimeout, hash: "0xabc"}}
	cr, err := a.CreateJob(context.Background(), CreateJobInput{To: selfAddr.Hex(), ToKeyVersion: 1, PayloadHash: hex32a, PayloadBlobID: hex32a, PayloadSize: 1024})
	require.NoError(t, err)
	require.True(t, cr.Pending)
	require.Empty(t, cr.JobID)
}

func TestEmbassyWrites_HappyAndInputValidation(t *testing.T) {
	f := &fakeJobs{id: big.NewInt(99), hash: "0xaa"}
	a := &Activities{EmbassyJobs: f}
	cr, err := a.CreateJob(context.Background(), CreateJobInput{To: peerAddr.Hex(), ToKeyVersion: 1, PayloadHash: hex32a, PayloadBlobID: hex32a, PayloadSize: 1024})
	require.NoError(t, err)
	require.Equal(t, "99", cr.JobID)
	require.False(t, cr.Pending)

	_, err = a.RejectJob(context.Background(), RejectJobInput{JobID: "5", Reason: 8})
	require.NoError(t, err)
	require.EqualValues(t, 5, f.gotID.Int64())
	require.Equal(t, chain.ReasonDuplicateBlob, f.gotRsn)

	for _, bad := range []error{
		func() error { _, e := a.AcceptJob(context.Background(), JobInput{JobID: "-1"}); return e }(),
		func() error { _, e := a.AcceptJob(context.Background(), JobInput{JobID: "12abc"}); return e }(),
		func() error {
			_, e := a.CreateJob(context.Background(), CreateJobInput{To: "nope", PayloadHash: hex32a, PayloadBlobID: hex32a})
			return e
		}(),
		func() error {
			_, e := a.CompleteJob(context.Background(), CompleteJobInput{JobID: "1", ResultHash: "zz", ResultBlobID: hex32a})
			return e
		}(),
	} {
		typ, _ := appErrType(t, bad)
		require.Equal(t, ErrTypeTxFailed, typ)
	}

	none := &Activities{}
	_, err = none.AcceptJob(context.Background(), JobInput{JobID: "1"})
	typ, _ := appErrType(t, err)
	require.Equal(t, ErrTypeNotConfigured, typ)
}

func TestEmbassyReads(t *testing.T) {
	var agreed [32]byte
	agreed[0] = 7
	a := &Activities{EmbassyJobs: &fakeJobs{link: chain.EmbassyLink{State: chain.LinkStateActive, Version: 3, AgreedScopeHash: agreed}, revokeAt: 2}}
	li, err := a.EmbassyLink(context.Background(), LinkInput{From: peerAddr.Hex(), To: selfAddr.Hex()})
	require.NoError(t, err)
	require.Equal(t, "active", li.State)
	require.EqualValues(t, 3, li.Version)
	require.EqualValues(t, 2, li.RevokedAtVersion)
	require.True(t, strings.HasPrefix(li.AgreedScopeHash, "07"))

	_, err = (&Activities{}).EmbassyNode(context.Background(), NodeInput{Node: peerAddr.Hex()})
	typ, _ := appErrType(t, err)
	require.Equal(t, ErrTypeNotConfigured, typ)
}

// SignBlobFetch builds the digest itself: the signature recovers to the node
// wallet over exactly the typed BlobFetch, and nothing else can be signed.
func TestSignBlobFetch_SignsOnlyTypedBlobFetch(t *testing.T) {
	key, _ := crypto.GenerateKey()
	dom := embassyblob.Domain{ChainID: big.NewInt(10143), Jobs: jobsAddr}
	a := &Activities{BlobSigner: embassyblob.NewKeySigner(key), BlobDomain: dom}
	res, err := a.SignBlobFetch(context.Background(), SignBlobFetchInput{JobID: "42", BlobID: hex32a, Kind: 2, Ts: 1_700_000_000})
	require.NoError(t, err)
	blob, _ := hex32(hex32a)
	signer, err := embassyblob.RecoverBlobFetchSigner(dom, big.NewInt(42), blob, embassyblob.KindResult, 1_700_000_000, res.Signature)
	require.NoError(t, err)
	require.Equal(t, crypto.PubkeyToAddress(key.PublicKey), signer)
	require.Equal(t, signer.Hex(), res.Signer)

	_, err = a.SignBlobFetch(context.Background(), SignBlobFetchInput{JobID: "42", BlobID: hex32a, Kind: 9, Ts: 1})
	typ, _ := appErrType(t, err)
	require.Equal(t, ErrTypeTxFailed, typ)
}

// ── Dispatcher additions (E9 #17) ─────────────────────────────────────────

func jobAcceptedLog(block uint64, tx byte, id int64, from, to common.Address) types.Log {
	return logAt(block, 0, tx, []common.Hash{chain.TopicJobAccepted, idTopic(id), addrTopic(from), addrTopic(to)}, nil)
}

func jobCancelledLog(block uint64, tx byte, id int64, from, to common.Address) types.Log {
	return logAt(block, 0, tx, []common.Hash{chain.TopicJobCancelled, idTopic(id), addrTopic(from), addrTopic(to)}, nil)
}

func TestDispatch_ReceiverGetsItsOwnFinalizedAccept(t *testing.T) {
	f := &fakeTemporal{}
	require.NoError(t, newDispatcher(f).Handle(t.Context(), jobAcceptedLog(3, 1, 11, peerAddr, selfAddr)))
	require.Len(t, f.signals, 1)
	require.Equal(t, "embassy-job-in-11", f.signals[0].id)
	require.Equal(t, JobEventAccepted, f.signals[0].arg.(JobEvent).Kind)
}

func TestDispatch_SenderGetsCancelled(t *testing.T) {
	f := &fakeTemporal{}
	require.NoError(t, newDispatcher(f).Handle(t.Context(), jobCancelledLog(3, 1, 12, selfAddr, peerAddr)))
	require.Len(t, f.signals, 1)
	require.Equal(t, "embassy-job-out-12", f.signals[0].id)
}

func TestDispatch_CreatedCarriesChainFieldsAndRecordsBothDirections(t *testing.T) {
	f := &fakeTemporal{}
	db := testutil.NewTestDB(t)
	d := newDispatcher(f)
	d.Record = RecordJobEvents(db)

	require.NoError(t, d.Handle(t.Context(), jobCreatedLog(9, 0, 1, 7, peerAddr, selfAddr)))
	ev := f.startArg[0].(JobEvent)
	require.EqualValues(t, 1, ev.LinkVersion)
	require.EqualValues(t, 1, ev.ToKeyVersion)
	require.EqualValues(t, 9, ev.PayloadSize)
	require.Len(t, ev.PayloadHash, 64)
	require.Len(t, ev.PayloadBlobID, 64)

	// Our own outbound createJob: indexed, nothing started or signalled.
	require.NoError(t, d.Handle(t.Context(), jobCreatedLog(10, 0, 2, 8, selfAddr, peerAddr)))
	require.Len(t, f.started, 1)
	require.Empty(t, f.signals)
	// A replayed log is idempotent in the index.
	require.NoError(t, d.Handle(t.Context(), jobCreatedLog(10, 0, 2, 8, selfAddr, peerAddr)))
	var rows []models.EmbassyJobEvent
	require.NoError(t, db.Order("block").Find(&rows).Error)
	require.Len(t, rows, 2)
	require.Equal(t, "8", rows[1].JobID)
	require.Equal(t, selfAddr.Hex(), rows[1].From)
	require.Equal(t, JobEventFromRow(rows[0]).PayloadHash, ev.PayloadHash)

	// Foreign jobs are not indexed.
	require.NoError(t, d.Handle(t.Context(), jobCreatedLog(11, 0, 3, 9, peerAddr, otherAddr)))
	var n int64
	db.Model(&models.EmbassyJobEvent{}).Count(&n)
	require.EqualValues(t, 2, n)
}

func TestDispatch_RecordErrorIsReturnedBeforeSignalling(t *testing.T) {
	f := &fakeTemporal{}
	d := newDispatcher(f)
	d.Record = func(context.Context, JobEvent) error { return errors.New("db down") }
	require.Error(t, d.Handle(t.Context(), jobCompletedLog(9, 0, 1, 42, selfAddr, peerAddr, true)))
	require.Empty(t, f.signals, "no signal for an event that is not indexed")
}
