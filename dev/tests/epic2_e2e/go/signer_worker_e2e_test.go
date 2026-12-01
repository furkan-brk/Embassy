package epic2_e2e_test

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/eip712"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
)

func TestT1_CHN02_01_ConcurrentWritesSequentialNonces(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	node := setupRegisteredNode(t, cfg, "chn02-01")

	const n = 10
	var wg sync.WaitGroup
	errs := make(chan error, n)
	hashes := make(chan string, n)
	for i := 1; i <= n; i++ {
		wg.Add(1)
		go func(idx uint64) {
			defer wg.Done()
			txh, err := node.Agr.AnchorAuditHead(ctx, idx, chain.Keccak256Hash([]byte(fmt.Sprintf("head-%d", idx))))
			errs <- err
			hashes <- txh
		}(uint64(i))
	}
	wg.Wait()
	close(errs)
	close(hashes)

	for err := range errs {
		require.NoError(t, err)
	}
	var nonces []uint64
	src, err := chain.NewRPCLogSource(cfg.RPCURL)
	require.NoError(t, err)
	for txh := range hashes {
		require.NotEmpty(t, txh)
		r, err := src.Receipt(ctx, common.HexToHash(txh))
		require.NoError(t, err)
		require.NotNil(t, r)
		require.Equal(t, types.ReceiptStatusSuccessful, r.Status)

		raw := rawRPC(t, cfg.RPCURL, "eth_getTransactionByHash", []string{txh})
		var txObj struct {
			Nonce hexutil.Uint64 `json:"nonce"`
		}
		require.NoError(t, json.Unmarshal(raw, &txObj))
		nonces = append(nonces, uint64(txObj.Nonce))
	}
	sort.Slice(nonces, func(i, j int) bool { return nonces[i] < nonces[j] })
	require.Len(t, nonces, n)
	for i := 1; i < len(nonces); i++ {
		require.Equal(t, nonces[i-1]+1, nonces[i], "nonces must be strictly sequential without collisions: %v", nonces)
	}
}

func TestT1_CHN02_02_GasMarginPlus20AndSimulationBeforeSend(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	node := setupRegisteredNode(t, cfg, "chn02-02")

	var estimatedGas uint64
	var callBeforeSend atomic.Bool
	var sawCall atomic.Bool
	proxy := newRPCFaultProxy(t, cfg.RPCURL)
	proxy.onRequest = func(method string, id json.RawMessage, params []json.RawMessage, w http.ResponseWriter, r *http.Request) bool {
		if method == "eth_call" {
			sawCall.Store(true)
			return false
		}
		if method == "eth_sendRawTransaction" {
			callBeforeSend.Store(sawCall.Load())
			return false
		}
		return false
	}

	// Measure eth_estimateGas from live node via proxy separately, and use proxy for client
	agrProxy, err := chain.NewEmbassyAgreementsClient(proxy.URL(), cfg.Agreements, node.OpHex, e2eChainID)
	require.NoError(t, err)

	head := chain.Keccak256Hash([]byte("gas-margin-head"))
	txh, err := agrProxy.AnchorAuditHead(ctx, 1, head)
	require.NoError(t, err)
	require.True(t, callBeforeSend.Load(), "eth_call simulation must precede eth_sendRawTransaction")

	txs := proxy.SentTxs()
	require.Len(t, txs, 1)
	txGas := txs[0].Gas()

	// Verify against eth_estimateGas on the same calldata (from=node.OpAddr, at block before or current)
	rawEst := rawRPC(t, cfg.RPCURL, "eth_estimateGas", []any{map[string]string{
		"from": node.OpAddr.Hex(),
		"to":   cfg.Agreements,
		"data": hexutil.Encode(txs[0].Data()),
	}})
	var estHex hexutil.Uint64
	require.NoError(t, json.Unmarshal(rawEst, &estHex))
	estimatedGas = uint64(estHex)
	// Note: 2nd anchorAuditHead has slightly lower SSTORE gas than first (0->non-zero vs non-zero->non-zero),
	// so verify txGas matches ceil(G * 6 / 5) within exact formula bounds (> estimatedGas and <= ceil(first*1.2)).
	// Better: replay eth_estimateGas at blockNumber - 1 to get exact pre-tx estimate G!
	rawTx, _ := json.Marshal(rawRPC(t, cfg.RPCURL, "eth_getTransactionByHash", []string{txh}))
	var txMeta struct {
		BlockNumber hexutil.Uint64 `json:"blockNumber"`
	}
	_ = json.Unmarshal(rawTx, &txMeta)
	if txMeta.BlockNumber > 0 {
		prevBlk := fmt.Sprintf("0x%x", uint64(txMeta.BlockNumber)-1)
		rawEstPrev := rawRPC(t, cfg.RPCURL, "eth_estimateGas", []any{map[string]string{
			"from": node.OpAddr.Hex(),
			"to":   cfg.Agreements,
			"data": hexutil.Encode(txs[0].Data()),
		}, prevBlk})
		var estPrev hexutil.Uint64
		require.NoError(t, json.Unmarshal(rawEstPrev, &estPrev))
		expectedGas := (uint64(estPrev)*6 + 4) / 5
		require.Equal(t, expectedGas, txGas, "mined gas limit must equal ceil(estimate * 6 / 5)")
	} else {
		require.Greater(t, txGas, estimatedGas)
	}
}

func TestT1_CHN02_03_Retries3OnTransientRPCErrorsThenSucceeds(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	node := setupRegisteredNode(t, cfg, "chn02-03")

	var sendAttempts atomic.Int32
	proxy := newRPCFaultProxy(t, cfg.RPCURL)
	proxy.onRequest = func(method string, id json.RawMessage, _ []json.RawMessage, w http.ResponseWriter, _ *http.Request) bool {
		if method == "eth_sendRawTransaction" {
			n := sendAttempts.Add(1)
			if n <= 2 {
				w.Header().Set("Content-Type", "application/json")
				_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":-32000,"message":"replacement transaction underpriced"}}`, id)
				return true
			}
		}
		return false
	}

	agrProxy, err := chain.NewEmbassyAgreementsClient(proxy.URL(), cfg.Agreements, node.OpHex, e2eChainID)
	require.NoError(t, err)

	act := &chaintq.Activities{Agreements: agrProxy}
	res, err := act.AuditHeadWrite(ctx, chaintq.AgreementWriteInput{
		Op:         chaintq.AgreementOpAnchorAuditHead,
		AuditIndex: 1,
		HeadHash:   common.Hash(chain.Keccak256Hash([]byte("retry-ok"))).Hex(),
	})
	require.NoError(t, err)
	require.NotEmpty(t, res.TxHash)
	require.EqualValues(t, 3, sendAttempts.Load(), "must fail twice and succeed on 3rd attempt")
}

func TestT1_CHN02_04_CommaSeparatedRPCFailover(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	node := setupRegisteredNode(t, cfg, "chn02-04")

	dead := newRPCFaultProxy(t, cfg.RPCURL)
	dead.onRequest = func(_ string, _ json.RawMessage, _ []json.RawMessage, w http.ResponseWriter, _ *http.Request) bool {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return true
	}

	multiURL := dead.URL() + "," + cfg.RPCURL
	reader, err := chain.NewEmbassyNodeReader(multiURL, cfg.Registry)
	require.NoError(t, err)
	blk, err := reader.BlockNumber(ctx)
	require.NoError(t, err)
	require.Positive(t, blk)

	agr, err := chain.NewEmbassyAgreementsClient(multiURL, cfg.Agreements, node.OpHex, e2eChainID)
	require.NoError(t, err)
	txh, err := agr.AnchorAuditHead(ctx, 1, uniqueHash("failover-write"))
	require.NoError(t, err)
	require.NotEmpty(t, txh)
}

func TestT1_CHN02_05_GasFallbackConstantsAndChainTasksIdempotency(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	node := setupRegisteredNode(t, cfg, "chn02-05")

	// Read measured gas from contracts/test/vectors/embassy-gas.json
	rawGas, err := os.ReadFile(filepath.Join(repoRoot(t), "contracts", "test", "vectors", "embassy-gas.json"))
	require.NoError(t, err)
	var measured map[string]uint64
	require.NoError(t, json.Unmarshal(rawGas, &measured))
	ceil125 := func(v uint64) uint64 { return uint64(math.Ceil(float64(v) * 1.25)) }

	// Proxy that fails eth_estimateGas so client uses fallback gas constant
	proxy := newRPCFaultProxy(t, cfg.RPCURL)
	proxy.onRequest = func(method string, id json.RawMessage, _ []json.RawMessage, w http.ResponseWriter, _ *http.Request) bool {
		if method == "eth_estimateGas" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":-32000,"message":"estimate unavailable"}}`, id)
			return true
		}
		return false
	}

	// Verify AnchorAuditHead, SetOfficer, Register fallback constants via real signed txs
	agrP, err := chain.NewEmbassyAgreementsClient(proxy.URL(), cfg.Agreements, node.OpHex, e2eChainID)
	require.NoError(t, err)
	_, err = agrP.AnchorAuditHead(ctx, 1, uniqueHash("fallback-audit"))
	require.NoError(t, err)

	regP, err := chain.NewEmbassyRegistryClient(proxy.URL(), cfg.Registry, node.OpHex, e2eChainID)
	require.NoError(t, err)
	off2 := common.HexToAddress("0x00000000000000000000000000000000000000f2")
	dOff, err := regP.SetOfficerDigest(ctx, off2, true, far)
	require.NoError(t, err)
	_, err = regP.SetOfficer(ctx, off2, true, chain.OwnerAuth{Deadline: far, Signature: signDigest(t, node.Owner, dOff)})
	require.NoError(t, err)

	// Fresh node Register through proxy
	_, regAddr, regHex := freshKey(t)
	fundAccount(t, cfg.RPCURL, regAddr, 2)
	owner2, _, _ := freshKey(t)
	regP2, err := chain.NewEmbassyRegistryClient(proxy.URL(), cfg.Registry, regHex, e2eChainID)
	require.NoError(t, err)
	enc2 := uniqueHash("enc-fallback")
	dReg2, err := regP2.RegisterDigest(ctx, crypto.PubkeyToAddress(owner2.PublicKey), enc2, far)
	require.NoError(t, err)
	_, err = regP2.Register(ctx, enc2, "https://fb.invalid/blobs", "FB", chain.OwnerAuth{
		Owner: crypto.PubkeyToAddress(owner2.PublicKey), Deadline: far, Signature: signDigest(t, owner2, dReg2),
	})
	require.NoError(t, err)

	sent := proxy.SentTxs()
	require.Len(t, sent, 3)
	require.Equal(t, ceil125(measured["EmbassyAgreements.anchorAuditHead"]), sent[0].Gas())
	require.Equal(t, ceil125(measured["EmbassyRegistry.setOfficer"]), sent[1].Gas())
	require.Equal(t, ceil125(measured["EmbassyRegistry.register"]), sent[2].Gas())

	// Verify embassy_chain_tasks UNIQUE(kind, ref_id) + Temporal AgreementWorkflow execution
	db := newEmbassyDB(t)
	require.NoError(t, db.Exec(`INSERT INTO embassy_chain_tasks (task_id, kind, ref_id, status, created_at) VALUES ('t1', 'anchor_audit', 'idx-1', 'done', 1)`).Error)
	err = db.Exec(`INSERT INTO embassy_chain_tasks (task_id, kind, ref_id, status, created_at) VALUES ('t2', 'anchor_audit', 'idx-1', 'done', 2)`).Error
	require.Error(t, err, "UNIQUE(kind, ref_id) must reject duplicate task")

	var suite testsuite.WorkflowTestSuite
	env := suite.NewTestWorkflowEnvironment()
	env.RegisterActivity(&chaintq.Activities{Agreements: agrP})
	env.ExecuteWorkflow(chaintq.AgreementWorkflow, chaintq.AgreementWriteInput{
		Op:         chaintq.AgreementOpAnchorAuditHead,
		AuditIndex: 2,
		HeadHash:   common.Hash(uniqueHash("wf-audit")).Hex(),
	})
	require.NoError(t, env.GetWorkflowError())
	var wfRes chaintq.TxResult
	require.NoError(t, env.GetWorkflowResult(&wfRes))
	require.NotEmpty(t, wfRes.TxHash)
}

func TestT1_CHN02_06_100TxBenchmarkP95Under30Seconds(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	node := setupRegisteredNode(t, cfg, "chn02-06-bench")

	const total = 100
	latencies := make([]time.Duration, 0, total)
	for i := 1; i <= total; i++ {
		start := time.Now()
		_, err := node.Agr.AnchorAuditHead(ctx, uint64(i), chain.Keccak256Hash([]byte(fmt.Sprintf("bench-%d", i))))
		require.NoError(t, err, "tx %d failed", i)
		latencies = append(latencies, time.Since(start))
	}

	lastIdx, err := node.Agr.LastAuditIndex(ctx, node.OpAddr)
	require.NoError(t, err)
	require.EqualValues(t, total, lastIdx)

	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	p95Idx := int(math.Ceil(0.95*float64(total))) - 1
	p95 := latencies[p95Idx]
	t.Logf("100 tx benchmark: p50=%s p95=%s max=%s", latencies[49], p95, latencies[total-1])
	require.Less(t, p95, 30*time.Second, "p95 confirmation latency must be < 30s (NFR-P3)")
}

func TestT2_CHN02_01_Failover429_503_NoFailoverOnJSONRPC_URLRedacted(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()

	var step atomic.Int32
	primary := newRPCFaultProxy(t, cfg.RPCURL)
	primary.onRequest = func(method string, id json.RawMessage, _ []json.RawMessage, w http.ResponseWriter, _ *http.Request) bool {
		switch step.Add(1) {
		case 1:
			w.WriteHeader(http.StatusTooManyRequests)
			return true
		case 2:
			w.WriteHeader(http.StatusServiceUnavailable)
			return true
		case 3:
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":-32000,"message":"execution reverted"}}`, id)
			return true
		}
		return false
	}

	secretURL := primary.URL() + "/secret-api-key?token=xyz"
	multi := secretURL + "," + cfg.RPCURL
	reader, err := chain.NewEmbassyNodeReader(multi, cfg.Registry)
	require.NoError(t, err)

	// Attempt 1 -> 429 on primary -> fails over to Hardhat -> succeeds
	_, err = reader.BlockNumber(ctx)
	require.NoError(t, err)
	// Attempt 2 -> 503 on primary -> fails over to Hardhat -> succeeds
	_, err = reader.BlockNumber(ctx)
	require.NoError(t, err)
	// Attempt 3 -> JSON-RPC error on primary -> does NOT fail over to Hardhat
	_, err = reader.BlockNumber(ctx)
	require.Error(t, err)
	require.Contains(t, err.Error(), "execution reverted")

	// Also verify transport error redacts secret path/query
	deadSecret := "http://127.0.0.1:1/secret-api-key?token=xyz"
	deadReader, err := chain.NewEmbassyNodeReader(deadSecret, cfg.Registry)
	require.NoError(t, err)
	_, err = deadReader.BlockNumber(ctx)
	require.Error(t, err)
	require.NotContains(t, err.Error(), "secret-api-key")
	require.NotContains(t, err.Error(), "token=xyz")
	require.Contains(t, err.Error(), "<redacted>")
}

func TestT2_CHN02_02_AmbiguousSendNoRetryNonceAdvances(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	node := setupRegisteredNode(t, cfg, "chn02-02-amb")

	var dropNext atomic.Bool
	dropNext.Store(true)
	var sendCalls atomic.Int32
	proxy := newRPCFaultProxy(t, cfg.RPCURL)
	proxy.onRequest = func(method string, _ json.RawMessage, params []json.RawMessage, w http.ResponseWriter, r *http.Request) bool {
		if method == "eth_sendRawTransaction" {
			sendCalls.Add(1)
			if dropNext.Swap(false) {
				// Forward to Hardhat so tx actually mines, then drop TCP connection before responding!
				body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
				resp, err := http.Post(cfg.RPCURL, "application/json", strings.NewReader(string(body)))
				if err == nil {
					_ = resp.Body.Close()
				}
				if hj, ok := w.(http.Hijacker); ok {
					if conn, _, err := hj.Hijack(); err == nil {
						_ = conn.Close()
					}
				}
				return true
			}
		}
		return false
	}

	agrP, err := chain.NewEmbassyAgreementsClient(proxy.URL(), cfg.Agreements, node.OpHex, e2eChainID)
	require.NoError(t, err)

	txh, err := agrP.AnchorAuditHead(ctx, 1, uniqueHash("amb-1"))
	var amb *chain.ErrSendAmbiguous
	require.ErrorAs(t, err, &amb)
	require.NotEqual(t, common.Hash{}, amb.TxHash)
	require.Equal(t, amb.TxHash.Hex(), txh)
	require.EqualValues(t, 1, sendCalls.Load(), "ErrSendAmbiguous must NOT retry")

	// Subsequent write advances nonce cleanly
	txh2, err := agrP.AnchorAuditHead(ctx, 2, uniqueHash("amb-2"))
	require.NoError(t, err)
	require.NotEmpty(t, txh2)

	// Verify chaintq activity maps ErrSendAmbiguous to non-retryable ErrTypeSendAmbiguous with TxHash detail
	dropNext.Store(true)
	act := &chaintq.Activities{Agreements: agrP}
	_, actErr := act.AuditHeadWrite(ctx, chaintq.AgreementWriteInput{
		Op:         chaintq.AgreementOpAnchorAuditHead,
		AuditIndex: 3,
		HeadHash:   common.Hash(uniqueHash("amb-3")).Hex(),
	})
	var appErr *temporal.ApplicationError
	require.ErrorAs(t, actErr, &appErr)
	require.True(t, appErr.NonRetryable())
	require.Equal(t, chaintq.ErrTypeSendAmbiguous, appErr.Type())
	var detailHash string
	require.NoError(t, appErr.Details(&detailHash))
	require.True(t, strings.HasPrefix(detailHash, "0x"))
}

func TestT2_CHN02_03_InsufficientFundsZeroRetries(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	node := setupRegisteredNode(t, cfg, "chn02-03-insuf")

	var sendCalls atomic.Int32
	proxy := newRPCFaultProxy(t, cfg.RPCURL)
	proxy.onRequest = func(method string, id json.RawMessage, _ []json.RawMessage, w http.ResponseWriter, _ *http.Request) bool {
		if method == "eth_sendRawTransaction" {
			sendCalls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":-32000,"message":"insufficient funds for gas * price + value"}}`, id)
			return true
		}
		return false
	}

	agrP, err := chain.NewEmbassyAgreementsClient(proxy.URL(), cfg.Agreements, node.OpHex, e2eChainID)
	require.NoError(t, err)

	_, err = agrP.AnchorAuditHead(ctx, 1, uniqueHash("insuf"))
	require.Error(t, err)
	require.True(t, chain.IsInsufficientFunds(err))
	require.EqualValues(t, 1, sendCalls.Load(), "insufficient funds must attempt zero retries")

	act := &chaintq.Activities{Agreements: agrP}
	_, actErr := act.AuditHeadWrite(ctx, chaintq.AgreementWriteInput{
		Op:         chaintq.AgreementOpAnchorAuditHead,
		AuditIndex: 1,
		HeadHash:   common.Hash(uniqueHash("insuf-act")).Hex(),
	})
	var appErr *temporal.ApplicationError
	require.ErrorAs(t, actErr, &appErr)
	require.Equal(t, chaintq.ErrTypeInsufficientFunds, appErr.Type())
	require.True(t, appErr.NonRetryable())
}

func TestT2_CHN02_04_PersistentSendRejectionTries4TimesAndContextCancelAborts(t *testing.T) {
	cfg := loadEnvConfig(t)
	node := setupRegisteredNode(t, cfg, "chn02-04-pers")

	var sendCalls atomic.Int32
	proxy := newRPCFaultProxy(t, cfg.RPCURL)
	proxy.onRequest = func(method string, id json.RawMessage, _ []json.RawMessage, w http.ResponseWriter, _ *http.Request) bool {
		if method == "eth_sendRawTransaction" {
			sendCalls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":-32000,"message":"nonce too low"}}`, id)
			return true
		}
		return false
	}

	agrP, err := chain.NewEmbassyAgreementsClient(proxy.URL(), cfg.Agreements, node.OpHex, e2eChainID)
	require.NoError(t, err)

	_, err = agrP.AnchorAuditHead(context.Background(), 1, uniqueHash("persist-fail"))
	require.Error(t, err)
	require.EqualValues(t, int32(1+chain.SendRetries), sendCalls.Load(), "must attempt 1 + SendRetries = 4 times")

	// Cancel ctx during attempt 1 backoff -> aborts immediately without completing remaining retries
	sendCalls.Store(0)
	cctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, err = agrP.AnchorAuditHead(cctx, 1, uniqueHash("cancel-backoff"))
	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.EqualValues(t, 1, sendCalls.Load(), "cancelled ctx must abort before attempt 2")
}

func TestT2_CHN02_05_EstimateGasZeroOrErrorUsesFallbackConstant(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	nodeA := setupRegisteredNode(t, cfg, "chn02-05-a")
	nodeB := setupRegisteredNode(t, cfg, "chn02-05-b")

	proxy := newRPCFaultProxy(t, cfg.RPCURL)
	proxy.onRequest = func(method string, id json.RawMessage, _ []json.RawMessage, w http.ResponseWriter, _ *http.Request) bool {
		if method == "eth_estimateGas" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":"0x0"}`, id)
			return true
		}
		return false
	}

	agrP, err := chain.NewEmbassyAgreementsClient(proxy.URL(), cfg.Agreements, nodeA.OpHex, e2eChainID)
	require.NoError(t, err)

	validUntil := latestBlockTimestamp(t, cfg.RPCURL) + 86400
	p := eip712.Proposal{
		AgreementID:  uniqueHash("fb-ag"),
		Requester:    nodeA.OpAddr,
		Provider:     nodeB.OpAddr,
		TemplateHash: uniqueHash("fb-tpl"),
		TermsHash:    uniqueHash("fb-terms"),
		ValidUntil:   validUntil,
		MaxRuns:      1,
		Deadline:     far,
	}
	auth := signProposal(t, agrP, nodeA.OffKey, p)
	_, err = agrP.Propose(ctx, p, auth)
	require.NoError(t, err)

	// Also fresh Register with estimateGas error
	_, rAddr, rHex := freshKey(t)
	fundAccount(t, cfg.RPCURL, rAddr, 2)
	owner, _, _ := freshKey(t)
	regP, err := chain.NewEmbassyRegistryClient(proxy.URL(), cfg.Registry, rHex, e2eChainID)
	require.NoError(t, err)
	enc := uniqueHash("fb-reg-enc")
	dReg, err := regP.RegisterDigest(ctx, crypto.PubkeyToAddress(owner.PublicKey), enc, far)
	require.NoError(t, err)
	_, err = regP.Register(ctx, enc, "https://fb2.invalid/blobs", "FB2", chain.OwnerAuth{
		Owner: crypto.PubkeyToAddress(owner.PublicKey), Deadline: far, Signature: signDigest(t, owner, dReg),
	})
	require.NoError(t, err)

	txs := proxy.SentTxs()
	require.Len(t, txs, 2)
	require.EqualValues(t, 172133, txs[0].Gas(), "proposeAgreement fallback gas limit")
	require.EqualValues(t, 587064, txs[1].Gas(), "register fallback gas limit")
}

func TestT2_CHN02_06_StaleLocalNonceReconcilesAfter30s(t *testing.T) {
	cfg := loadEnvConfig(t)
	ctx := context.Background()
	node := setupRegisteredNode(t, cfg, "chn02-06-rec")

	// Intercept 1st send and drop TCP WITHOUT forwarding to Hardhat:
	// txSigner advances local next = pending + 1, while Hardhat pending stays at old nonce.
	var dropFirst atomic.Bool
	dropFirst.Store(true)
	proxy := newRPCFaultProxy(t, cfg.RPCURL)
	proxy.onRequest = func(method string, _ json.RawMessage, _ []json.RawMessage, w http.ResponseWriter, _ *http.Request) bool {
		if method == "eth_sendRawTransaction" && dropFirst.Swap(false) {
			if hj, ok := w.(http.Hijacker); ok {
				if conn, _, err := hj.Hijack(); err == nil {
					_ = conn.Close()
				}
			}
			return true
		}
		return false
	}

	agrP, err := chain.NewEmbassyAgreementsClient(proxy.URL(), cfg.Agreements, node.OpHex, e2eChainID)
	require.NoError(t, err)

	_, err = agrP.AnchorAuditHead(ctx, 1, uniqueHash("dropped-mempool"))
	var amb *chain.ErrSendAmbiguous
	require.ErrorAs(t, err, &amb)

	// Wait past signerReconcileAfter (30s) so txSigner reconciles stale local nonce back to PendingNonceAt.
	t.Log("waiting 31s for signerReconcileAfter (30s) to elapse...")
	time.Sleep(31 * time.Second)

	txh, err := agrP.AnchorAuditHead(ctx, 1, uniqueHash("reconciled-send"))
	require.NoError(t, err)
	require.NotEmpty(t, txh)

	idx, err := agrP.LastAuditIndex(ctx, node.OpAddr)
	require.NoError(t, err)
	require.EqualValues(t, 1, idx)
}
