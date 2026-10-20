package mcpbase

import (
	"context"
	"testing"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/testutil"
	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/require"
)

// pendingAttester reports a send that has a hash but no receipt yet.
type pendingAttester struct {
	tx  string
	err error
}

func (p pendingAttester) RegisterAgreement(context.Context, uint, [32]byte, common.Address, common.Address) (string, error) {
	return p.tx, p.err
}

func attestFixture(t *testing.T) (*Service, uint) {
	t.Helper()
	db := testutil.NewTestDB(t)
	svc := NewService(db, &fakeAI{out: `{"Case":1,"result":{}}`}, "test-key")
	seedUser(t, db, 10)
	a := seedBase(t, svc, "A", "http://a.example.com/mcp")
	b := seedBase(t, svc, "B", "http://b.example.com/mcp")
	run, err := svc.RunCase(context.Background(), testWallet, 1, []uint{a.ID, b.ID},
		`{"projects":[{"name":"A","features":[]},{"name":"B","features":[]}]}`)
	require.NoError(t, err)
	return svc, waitRun(t, svc, run.ID).ID
}

// A receipt timeout is not a failed attestation: the hash is kept WITHOUT
// attested_at (pending), so the reconciliation can finish the job later.
func TestAttestRun_ReceiptTimeoutKeepsHashAsPending(t *testing.T) {
	svc, id := attestFixture(t)
	svc.SetOnchain(pendingAttester{tx: "0xfeed", err: chain.ErrReceiptTimeout})

	run, err := svc.AttestRun(context.Background(), id, testWallet)
	require.NoError(t, err)
	require.Equal(t, "0xfeed", run.AttestTx)
	require.NotEmpty(t, run.AttestHash)
	require.Nil(t, run.AttestedAt, "not anchored until the reconciliation sees the tx final")
}

func TestAttestRun_AmbiguousSendKeepsHashAsPending(t *testing.T) {
	svc, id := attestFixture(t)
	tx := common.HexToHash("0xbeef")
	svc.SetOnchain(pendingAttester{tx: tx.Hex(), err: &chain.ErrSendAmbiguous{TxHash: tx, Err: context.DeadlineExceeded}})

	run, err := svc.AttestRun(context.Background(), id, testWallet)
	require.NoError(t, err)
	require.Equal(t, tx.Hex(), run.AttestTx)
	require.Nil(t, run.AttestedAt)
}

// A definitive failure still surfaces and persists nothing.
func TestAttestRun_DefinitiveFailureStillErrors(t *testing.T) {
	svc, id := attestFixture(t)
	svc.SetOnchain(pendingAttester{err: context.Canceled})

	_, err := svc.AttestRun(context.Background(), id, testWallet)
	require.Error(t, err)
	got, gerr := svc.GetCaseRun(context.Background(), id, testWallet)
	require.NoError(t, gerr)
	require.Empty(t, got.AttestTx)
}
