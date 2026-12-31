package chaintq

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/stretchr/testify/require"
)

type refusingWriter struct{ err error }

func (w refusingWriter) AgreementWrite(context.Context, AgreementWriteInput) (TxResult, error) {
	return TxResult{}, w.err
}

type fixedAnchor chain.OnchainAnchor

func (a fixedAnchor) Anchor(context.Context, [32]byte, [32]byte) (chain.OnchainAnchor, error) {
	return chain.OnchainAnchor(a), nil
}

// NFR-R3: a node that stopped after its transaction was mined, but before it
// saved the task, sends again and is refused. The chain decides the outcome.
func TestAnchorPort_RefusedReplayFollowsTheChain(t *testing.T) {
	hash := func(c string) (out [32]byte) {
		out, err := hex32(strings.Repeat(c, 32))
		require.NoError(t, err)
		return out
	}
	hex := func(c string) string { return "0x" + strings.Repeat(c, 32) }
	for _, tc := range []struct {
		name    string
		receipt bool
		refusal error
		onChain chain.OnchainAnchor
		want    string
	}{
		{"same report", false, chain.ErrReportExists, chain.OnchainAnchor{ContentHash: hash("cc"), State: chain.AnchorAnchored}, "confirmed"},
		{"same report, receipt already in", false, chain.ErrReportExists, chain.OnchainAnchor{ContentHash: hash("cc"), State: chain.AnchorConfirmed}, "confirmed"},
		{"another content", false, chain.ErrReportExists, chain.OnchainAnchor{ContentHash: hash("dd"), State: chain.AnchorAnchored}, "reverted"},
		{"not on the chain", false, chain.ErrWrongParty, chain.OnchainAnchor{}, "reverted"},
		{"same receipt", true, chain.ErrReportNotAnchored, chain.OnchainAnchor{ContentHash: hash("cc"), State: chain.AnchorConfirmed}, "confirmed"},
		{"receipt of a disputed report", true, chain.ErrReportNotAnchored, chain.OnchainAnchor{ContentHash: hash("cc"), State: chain.AnchorDisputed}, "reverted"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for name, db := range projectionDBs(t) {
				t.Run(name, func(t *testing.T) {
					ctx := context.Background()
					port, err := NewAnchorPort(AnchorPortConfig{DB: db, Temporal: refusingWriter{tc.refusal}, Reader: fixedAnchor(tc.onChain)})
					require.NoError(t, err)
					defer port.Close()
					var id string
					if tc.receipt {
						id, err = port.ConfirmReceipt(ctx, hex("aa"), hex("bb"))
					} else {
						id, err = port.AnchorReport(ctx, embassyports.AnchorRequest{AgreementID: hex("aa"), ReportID: hex("bb"), ContentHash: hex("cc"),
							Deadline: time.Now().Add(time.Hour).Unix(), ApprovalSignature: make([]byte, 65)})
					}
					require.NoError(t, err)
					require.Eventually(t, func() bool {
						st, err := port.TaskStatus(ctx, id)
						return err == nil && st.Status == tc.want
					}, 5*time.Second, 10*time.Millisecond)
				})
			}
		})
	}
}
