package chaintq

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/mocks"
)

type anchorPortFakeRPC struct {
	mu          sync.Mutex
	revertCall  bool
	anchorState uint8
	anchorHash  [32]byte
	anchorTime  uint64
	sent        int
	txs         []common.Hash
}

func (f *anchorPortFakeRPC) handler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID     json.RawMessage   `json:"id"`
		Method string            `json:"method"`
		Params []json.RawMessage `json:"params"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	reply := func(res string) { fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":%s}`, req.ID, res) }

	f.mu.Lock()
	defer f.mu.Unlock()
	switch req.Method {
	case "eth_chainId":
		reply(`"0x279f"`)
	case "eth_getTransactionCount":
		reply(fmt.Sprintf(`"0x%x"`, f.sent))
	case "eth_gasPrice":
		reply(`"0x3b9aca00"`)
	case "eth_estimateGas":
		reply(`"0x2710"`)
	case "eth_call":
		var msg struct {
			Input hexutil.Bytes `json:"input"`
			Data  hexutil.Bytes `json:"data"`
		}
		_ = json.Unmarshal(req.Params[0], &msg)
		in := msg.Input
		if len(in) == 0 {
			in = msg.Data
		}
		anchorsSel := crypto.Keccak256([]byte("anchors(bytes32,bytes32)"))[:4]
		if len(in) >= 4 && bytes.Equal(in[:4], anchorsSel) && f.anchorState != 0 {
			// Pack (bytes32 contentHash, address officer, uint64 anchoredAt, uint8 state)
			var out []byte
			out = append(out, f.anchorHash[:]...)
			out = append(out, make([]byte, 32)...) // officer = 0
			var ts [32]byte
			binaryPutUint64(ts[24:], f.anchorTime)
			out = append(out, ts[:]...)
			var st [32]byte
			st[31] = f.anchorState
			out = append(out, st[:]...)
			reply(`"` + hexutil.Encode(out) + `"`)
			return
		}
		if len(in) >= 4 && bytes.Equal(in[:4], anchorsSel) && f.anchorState == 0 {
			reply(`"` + hexutil.Encode(make([]byte, 128)) + `"`)
			return
		}
		if f.revertCall {
			// InvalidState() selector: 0xbaf3f0f7 -> keccack256("InvalidState()")[:4]
			sel := crypto.Keccak256([]byte("InvalidState()"))[:4]
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":3,"message":"execution reverted","data":"%s"}}`, req.ID, hexutil.Encode(sel))
			return
		}
		reply(`"0x"`)
	case "eth_sendRawTransaction":
		var raw string
		_ = json.Unmarshal(req.Params[0], &raw)
		b, _ := hexutil.Decode(raw)
		var tx types.Transaction
		_ = tx.UnmarshalBinary(b)
		f.sent++
		f.txs = append(f.txs, tx.Hash())
		reply(`"` + tx.Hash().Hex() + `"`)
	case "eth_getTransactionReceipt":
		var txHash string
		_ = json.Unmarshal(req.Params[0], &txHash)
		reply(`{"status":"0x1","transactionHash":"` + txHash + `","blockNumber":"0x1","blockHash":"0x0000000000000000000000000000000000000000000000000000000000000002","transactionIndex":"0x0","cumulativeGasUsed":"0x5208","gasUsed":"0x5208","logs":[],"logsBloom":"0x` + strings.Repeat("00", 256) + `","type":"0x0","contractAddress":null,"effectiveGasPrice":"0x3b9aca00"}`)
	default:
		reply(`null`)
	}
}

func binaryPutUint64(b []byte, v uint64) {
	for i := 7; i >= 0; i-- {
		b[i] = byte(v)
		v >>= 8
	}
}

func TestAnchorPort_DirectModeContract(t *testing.T) {
	for name, db := range projectionDBs(t) {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			f := &anchorPortFakeRPC{}
			srv := httptest.NewServer(http.HandlerFunc(f.handler))
			defer srv.Close()

			k, err := crypto.GenerateKey()
			require.NoError(t, err)
			keyHex := common.Bytes2Hex(crypto.FromECDSA(k))
			agrAddr := "0x00000000000000000000000000000000000000e3"

			reader, err := chain.NewEmbassyAgreementsReader(srv.URL, agrAddr)
			require.NoError(t, err)
			writer, err := chain.NewEmbassyAgreementsClient(srv.URL, agrAddr, keyHex, 10143)
			require.NoError(t, err)

			// Verify reader refuses writes with ErrNoSigner.
			_, err = reader.ConfirmReceipt(ctx, [32]byte{1}, [32]byte{2})
			require.ErrorIs(t, err, chain.ErrNoSigner)

			port, err := NewAnchorPort(AnchorPortConfig{
				DB:     db,
				Reader: reader,
				Direct: func() (*chain.EmbassyAgreementsClient, error) { return writer, nil },
			})
			require.NoError(t, err)
			defer port.Close()

			var svc embassyports.IChainAnchorService = port

			aid := "0x" + strings.Repeat("11", 32)
			rid := "0x" + strings.Repeat("22", 32)
			ch := "0x" + strings.Repeat("33", 32)
			prov := "0x00000000000000000000000000000000000000bb"
			sigBytes := make([]byte, 65)
			sigBytes[64] = 27

			// TaskStatus missing -> ErrNotFound.
			_, err = svc.TaskStatus(ctx, "no-such-task")
			require.ErrorIs(t, err, embassyports.ErrNotFound)

			// GetAnchoredHash when none -> ErrNotAnchored.
			_, err = svc.GetAnchoredHash(ctx, aid, rid)
			require.ErrorIs(t, err, embassyports.ErrNotAnchored)

			// Set on-chain anchor and verify GetAnchoredHash returns ContentHash + BlockTime.
			f.mu.Lock()
			f.anchorState = uint8(chain.AnchorAnchored)
			copy(f.anchorHash[:], common.FromHex(ch))
			f.anchorTime = 1700000123
			f.mu.Unlock()

			rec, err := svc.GetAnchoredHash(ctx, aid, rid)
			require.NoError(t, err)
			require.Equal(t, ch, rec.ContentHash)
			require.Equal(t, uint64(1700000123), rec.BlockTime)

			// SubmitAgreement propose + idempotency.
			payload, _ := json.Marshal(embassyports.AgreementTxPayload{
				Op:           AgreementOpPropose,
				Provider:     prov,
				TemplateHash: ch,
				TermsHash:    ch,
				ValidUntil:   1800000000,
				MaxRuns:      3,
				Deadline:     1799000000,
			})
			t1, err := svc.SubmitAgreement(ctx, embassyports.AgreementTx{
				Kind:        "propose",
				AgreementID: aid,
				Payload:     payload,
				Signature:   sigBytes,
			})
			require.NoError(t, err)
			t1Dup, err := svc.SubmitAgreement(ctx, embassyports.AgreementTx{
				Kind:        "propose",
				AgreementID: aid,
				Payload:     payload,
				Signature:   sigBytes,
			})
			require.NoError(t, err)
			require.Equal(t, t1, t1Dup)

			require.Eventually(t, func() bool {
				st, err := svc.TaskStatus(ctx, t1)
				return err == nil && st.Status == "confirmed" && st.TxHash != ""
			}, 3*time.Second, 20*time.Millisecond)

			// AnchorReport with Deadline.
			t2, err := svc.AnchorReport(ctx, embassyports.AnchorRequest{
				AgreementID:       aid,
				ReportID:          rid,
				ContentHash:       ch,
				Deadline:          1799000000,
				ApprovalSignature: sigBytes,
			})
			require.NoError(t, err)

			// ConfirmReceipt & DisputeReport.
			t3, err := svc.ConfirmReceipt(ctx, aid, rid)
			require.NoError(t, err)
			t4, err := svc.DisputeReport(ctx, aid, rid, ch)
			require.NoError(t, err)

			for _, id := range []string{t2, t3, t4} {
				require.Eventually(t, func() bool {
					st, err := svc.TaskStatus(ctx, id)
					return err == nil && st.Status == "confirmed" && st.TxHash != ""
				}, 3*time.Second, 20*time.Millisecond)
			}

			// Revert transition.
			f.mu.Lock()
			f.revertCall = true
			f.mu.Unlock()
			t5, err := svc.ConfirmReceipt(ctx, "0x"+strings.Repeat("44", 32), rid)
			require.NoError(t, err)
			require.Eventually(t, func() bool {
				st, err := svc.TaskStatus(ctx, t5)
				return err == nil && st.Status == "reverted" && st.Error != ""
			}, 3*time.Second, 20*time.Millisecond)
		})
	}
}

func TestAnchorPort_TemporalModeAndRestartRecoveryUnder60s(t *testing.T) {
	for name, db := range projectionDBs(t) {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()

			// 1. Temporal mode test.
			tc := &mocks.Client{}
			run := &mocks.WorkflowRun{}
			run.On("Get", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
				out := args.Get(1).(*TxResult)
				*out = TxResult{TxHash: "0xtemporal123"}
			}).Return(nil)
			tc.On("ExecuteWorkflow", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(run, nil)

			c := &Client{Temporal: tc, PlatformQueue: "platform-tq", ChainQueue: "chain-tq"}
			port, err := NewAnchorPort(AnchorPortConfig{DB: db, Temporal: c})
			require.NoError(t, err)
			defer port.Close()

			aid := "0x" + strings.Repeat("aa", 32)
			rid := "0x" + strings.Repeat("bb", 32)
			tid, err := port.ConfirmReceipt(ctx, aid, rid)
			require.NoError(t, err)
			require.Eventually(t, func() bool {
				st, err := port.TaskStatus(ctx, tid)
				return err == nil && st.Status == "confirmed" && st.TxHash == "0xtemporal123"
			}, 2*time.Second, 10*time.Millisecond)

			// 2. Restart recovery (< 60s, NFR-R3) with pre-seeded 'queued' and 'sent' tasks.
			store := embassydb.NewChainTaskStore(db)
			queuedPayload, _ := json.Marshal(AgreementWriteInput{
				Op:           AgreementOpDisputeReport,
				AgreementID:  "0x" + strings.Repeat("cc", 32),
				ReportID:     rid,
				ComputedHash: "0x" + strings.Repeat("dd", 32),
			})
			_, created, err := store.CreateOrGet(ctx, embassyports.ChainTask{
				TaskID:    "recover-queued-1",
				Kind:      "dispute_report",
				RefID:     strings.Repeat("cc", 32) + ":" + strings.Repeat("bb", 32),
				Status:    "queued",
				CreatedAt: 100,
				Version:   1,
			}, queuedPayload)
			require.NoError(t, err)
			require.True(t, created)

			sentTxHash := "0x" + strings.Repeat("ee", 32)
			_, created, err = store.CreateOrGet(ctx, embassyports.ChainTask{
				TaskID:    "recover-sent-1",
				Kind:      "confirm_receipt",
				RefID:     strings.Repeat("ee", 32) + ":" + strings.Repeat("bb", 32),
				TxHash:    sentTxHash,
				Status:    "sent",
				CreatedAt: 101,
				Version:   1,
			}, []byte(`{}`))
			require.NoError(t, err)
			require.True(t, created)

			checker := &fakeTxChecker{
				receipt: &types.Receipt{
					Status:      types.ReceiptStatusSuccessful,
					BlockNumber: big.NewInt(5),
				},
				finalized: 10,
			}
			freshPort, err := NewAnchorPort(AnchorPortConfig{
				DB:       db,
				Temporal: c,
				Checker:  checker,
			})
			require.NoError(t, err)
			defer freshPort.Close()

			start := time.Now()
			require.NoError(t, freshPort.RecoverPending(ctx))
			elapsed := time.Since(start)
			require.Less(t, elapsed, 60*time.Second, "restart recovery exceeded 60s budget")

			st1, err := freshPort.TaskStatus(ctx, "recover-queued-1")
			require.NoError(t, err)
			require.Equal(t, "confirmed", st1.Status)
			require.Equal(t, "0xtemporal123", st1.TxHash)

			st2, err := freshPort.TaskStatus(ctx, "recover-sent-1")
			require.NoError(t, err)
			require.Equal(t, "confirmed", st2.Status)
			require.Equal(t, sentTxHash, st2.TxHash)
		})
	}
}

type fakeTxChecker struct {
	receipt   *types.Receipt
	finalized uint64
}

func (f *fakeTxChecker) Receipt(_ context.Context, _ common.Hash) (*types.Receipt, error) {
	return f.receipt, nil
}

func (f *fakeTxChecker) FinalizedBlock(_ context.Context) (uint64, error) {
	return f.finalized, nil
}
