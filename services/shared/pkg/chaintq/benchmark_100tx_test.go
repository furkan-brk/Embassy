package chaintq

import (
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/eip712"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/stretchr/testify/require"
)

// latencyStrictRPC models a realistic Monad/EVM RPC under 100-tx load:
//   - PendingNonceAt lags permanently at 0 (forces txSigner bookkeeping)
//   - Duplicate/stale nonces are rejected with "nonce too low"
//   - eth_call and eth_estimateGas are answered realistically
//   - Every submitted tx's gas limit must equal ceil(est * 6 / 5) (+20% margin)
//   - A background block ticker mines pending txs and serves receipts only after inclusion
type latencyStrictRPC struct {
	mu       sync.Mutex
	estGas   uint64
	seen     map[uint64]bool
	nonces   []uint64
	dups     int
	badGas   int
	pending  []common.Hash
	mined    map[common.Hash]uint64
	blockNum uint64
}

func newLatencyStrictRPC(estGas uint64) *latencyStrictRPC {
	return &latencyStrictRPC{
		estGas: estGas,
		seen:   map[uint64]bool{},
		mined:  map[common.Hash]uint64{},
	}
}

func (f *latencyStrictRPC) minePending() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.pending) == 0 {
		return
	}
	f.blockNum++
	for _, h := range f.pending {
		f.mined[h] = f.blockNum
	}
	f.pending = nil
}

func (f *latencyStrictRPC) handler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID     json.RawMessage   `json:"id"`
		Method string            `json:"method"`
		Params []json.RawMessage `json:"params"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	reply := func(res string) { fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"result":%s}`, req.ID, res) }

	switch req.Method {
	case "eth_chainId":
		reply(`"0x279f"`)
	case "eth_getTransactionCount":
		reply(`"0x0"`) // lagging RPC
	case "eth_gasPrice":
		reply(`"0x3b9aca00"`)
	case "eth_call":
		reply(`"0x"`)
	case "eth_estimateGas":
		reply(fmt.Sprintf(`"0x%x"`, f.estGas))
	case "eth_sendRawTransaction":
		var raw string
		_ = json.Unmarshal(req.Params[0], &raw)
		b, _ := hexutil.Decode(raw)
		var tx types.Transaction
		if err := tx.UnmarshalBinary(b); err != nil {
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":-32000,"message":"bad tx"}}`, req.ID)
			return
		}
		wantGas := (f.estGas*6 + 4) / 5
		f.mu.Lock()
		if tx.Gas() != wantGas {
			f.badGas++
		}
		if f.seen[tx.Nonce()] {
			f.dups++
			f.mu.Unlock()
			fmt.Fprintf(w, `{"jsonrpc":"2.0","id":%s,"error":{"code":-32000,"message":"nonce too low"}}`, req.ID)
			return
		}
		f.seen[tx.Nonce()] = true
		f.nonces = append(f.nonces, tx.Nonce())
		f.pending = append(f.pending, tx.Hash())
		f.mu.Unlock()
		reply(`"` + tx.Hash().Hex() + `"`)
	case "eth_getTransactionReceipt":
		var txHashHex string
		_ = json.Unmarshal(req.Params[0], &txHashHex)
		h := common.HexToHash(txHashHex)
		f.mu.Lock()
		blk, ok := f.mined[h]
		f.mu.Unlock()
		if !ok {
			reply(`null`)
			return
		}
		reply(fmt.Sprintf(
			`{"status":"0x1","transactionHash":"%s","blockNumber":"0x%x","blockHash":"0x0000000000000000000000000000000000000000000000000000000000000002","transactionIndex":"0x0","cumulativeGasUsed":"0x5208","gasUsed":"0x5208","logs":[],"logsBloom":"0x%s","type":"0x0","contractAddress":null,"effectiveGasPrice":"0x3b9aca00"}`,
			h.Hex(), blk, strings.Repeat("00", 256),
		))
	default:
		reply(`null`)
	}
}

func percentileSorted(sorted []time.Duration, pct int) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := (pct*len(sorted) + 99) / 100
	if idx > 0 {
		idx--
	}
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

// TestSingleSigner_100Tx_P95Under30s verifies NFR-P3 / F-CHN-02:
// 100 concurrent EmbassyAgreements writes serialized through one txSigner
// achieve 0 errors, 0 nonce collisions, contiguous nonces 0..99, +20% gas margin,
// and nearest-rank p95 < 30s.
func TestSingleSigner_100Tx_P95Under30s(t *testing.T) {
	const estGas = 80_003 // non-multiple of 5 -> ceil(80_003 * 1.20) = 96_004
	rpc := newLatencyStrictRPC(estGas)
	srv := httptest.NewServer(http.HandlerFunc(rpc.handler))
	defer srv.Close()

	blockCadence := 150 * time.Millisecond
	if testing.Short() {
		blockCadence = 50 * time.Millisecond
	}
	done := make(chan struct{})
	var tickerWG sync.WaitGroup
	tickerWG.Add(1)
	go func() {
		defer tickerWG.Done()
		tk := time.NewTicker(blockCadence)
		defer tk.Stop()
		for {
			select {
			case <-done:
				return
			case <-tk.C:
				rpc.minePending()
			}
		}
	}()
	defer func() {
		close(done)
		tickerWG.Wait()
	}()

	k, err := crypto.GenerateKey()
	require.NoError(t, err)
	keyHex := common.Bytes2Hex(crypto.FromECDSA(k))
	const contract = "0x00000000000000000000000000000000000000e3"

	agr, err := chain.NewEmbassyAgreementsClient(srv.URL, contract, keyHex, 10143)
	require.NoError(t, err)
	a := &Activities{Agreements: agr}

	const total = 100
	var wg sync.WaitGroup
	errs := make([]error, total)
	latencies := make([]time.Duration, total)

	for i := 0; i < total; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := crypto.Keccak256Hash([]byte(fmt.Sprintf("bench-agr-%d", i))).Hex()
			rid := crypto.Keccak256Hash([]byte(fmt.Sprintf("bench-rep-%d", i))).Hex()
			var in AgreementWriteInput
			if i%2 == 0 {
				in = AgreementWriteInput{
					Op:           AgreementOpPropose,
					AgreementID:  id,
					Provider:     "0x00000000000000000000000000000000000000bb",
					TemplateHash: h32a,
					TermsHash:    h32b,
					ValidUntil:   1900000000,
					MaxRuns:      5,
					Deadline:     "1800000000",
					Signature:    sig,
				}
			} else {
				in = AgreementWriteInput{
					Op:          AgreementOpConfirmReceipt,
					AgreementID: id,
					ReportID:    rid,
				}
			}
			start := time.Now()
			_, err := a.AgreementWrite(t.Context(), in)
			latencies[i] = time.Since(start)
			errs[i] = err
		}(i)
	}
	wg.Wait()

	for i, err := range errs {
		require.NoError(t, err, "tx %d failed", i)
	}
	rpc.mu.Lock()
	dups := rpc.dups
	badGas := rpc.badGas
	nonces := append([]uint64(nil), rpc.nonces...)
	rpc.mu.Unlock()

	require.Zero(t, dups, "nonce collision occurred")
	require.Zero(t, badGas, "gas limit did not match +20%% margin")
	require.Len(t, nonces, total)
	sort.Slice(nonces, func(i, j int) bool { return nonces[i] < nonces[j] })
	for i, n := range nonces {
		require.Equal(t, uint64(i), n, "nonces must be contiguous 0..99")
	}

	sorted := append([]time.Duration(nil), latencies...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	p50 := percentileSorted(sorted, 50)
	p95 := percentileSorted(sorted, 95)
	p99 := percentileSorted(sorted, 99)
	maxLat := sorted[len(sorted)-1]
	t.Logf("100-tx SingleSignerChainWorker latencies: p50=%s p95=%s p99=%s max=%s", p50, p95, p99, maxLat)
	require.Less(t, p95, 30*time.Second, "NFR-P3 violated: p95=%s >= 30s", p95)
}

// TestHardhat_100Tx_P95Under30s runs 100 real EVM transactions against a live
// Hardhat node through EmbassyAgreementsClient / Activities.AgreementWrite.
func TestHardhat_100Tx_P95Under30s(t *testing.T) {
	rpcURL := os.Getenv("EMBASSY_HARDHAT_RPC")
	regAddr, agrAddr := os.Getenv("EMBASSY_REGISTRY_ADDRESS"), os.Getenv("EMBASSY_AGREEMENTS_ADDRESS")
	if rpcURL == "" || regAddr == "" || agrAddr == "" {
		t.Skip("EMBASSY_HARDHAT_RPC / EMBASSY_REGISTRY_ADDRESS / EMBASSY_AGREEMENTS_ADDRESS not set")
	}

	// Hardhat default accounts #3 (requester) and #4 (provider) to avoid colliding
	// with #1/#2 used by TestHardhat_RegistryV2AndAgreements. On a live chain
	// (dev/embassy/testnet-check.sh) EMBASSY_BENCH_KEYS="req,prov" names two
	// funded throwaway wallets and EMBASSY_BENCH_CHAIN_ID the chain.
	reqKeyHex := "7c852118294e51e653712a81e05800f419141751be58f605c371e15141b007a6"
	provKeyHex := "47e179ec197488593b187f80a00eb0da91f1b9d0b13f8733639f19c30a34926a"
	if keys := strings.Split(strings.TrimSpace(os.Getenv("EMBASSY_BENCH_KEYS")), ","); len(keys) == 2 && keys[0] != "" && keys[1] != "" {
		reqKeyHex, provKeyHex = strings.TrimPrefix(strings.TrimSpace(keys[0]), "0x"), strings.TrimPrefix(strings.TrimSpace(keys[1]), "0x")
	}
	chainID := int64(31337)
	if id, err := strconv.ParseInt(strings.TrimSpace(os.Getenv("EMBASSY_BENCH_CHAIN_ID")), 10, 64); err == nil && id > 0 {
		chainID = id
	}

	ctx := t.Context()
	regReq, err := chain.NewEmbassyRegistryClient(rpcURL, regAddr, reqKeyHex, chainID)
	require.NoError(t, err)
	regProv, err := chain.NewEmbassyRegistryClient(rpcURL, regAddr, provKeyHex, chainID)
	require.NoError(t, err)
	agrReq, err := chain.NewEmbassyAgreementsClient(rpcURL, agrAddr, reqKeyHex, chainID)
	require.NoError(t, err)

	ownerReq, _ := crypto.GenerateKey()
	ownerProv, _ := crypto.GenerateKey()
	offReq, _ := crypto.GenerateKey()
	far := new(big.Int).Lsh(big.NewInt(1), 62)

	signDigest := func(key *ecdsa.PrivateKey, d common.Hash) []byte {
		s, signErr := crypto.Sign(d[:], key)
		require.NoError(t, signErr)
		s[64] += 27
		return s
	}

	if active, err := regReq.IsActive(ctx, regReq.From()); err == nil && active {
		t.Skip("hardhat account #3 already registered — redeploy contracts for clean 100-tx benchmark")
	}
	if active, err := regProv.IsActive(ctx, regProv.From()); err == nil && active {
		t.Skip("hardhat account #4 already registered — redeploy contracts for clean 100-tx benchmark")
	}

	for _, setup := range []struct {
		reg   *chain.EmbassyRegistryClient
		owner *ecdsa.PrivateKey
		tag   string
	}{
		{regReq, ownerReq, "bench-req"},
		{regProv, ownerProv, "bench-prov"},
	} {
		ownerAddr := crypto.PubkeyToAddress(setup.owner.PublicKey)
		enc := crypto.Keccak256Hash([]byte(setup.tag))
		d, err := setup.reg.RegisterDigest(ctx, ownerAddr, enc, far)
		require.NoError(t, err)
		_, err = setup.reg.Register(ctx, enc, "https://"+setup.tag+".invalid/blobs", setup.tag,
			chain.OwnerAuth{Owner: ownerAddr, Deadline: far, Signature: signDigest(setup.owner, d)})
		require.NoError(t, err)
	}
	offAddr := crypto.PubkeyToAddress(offReq.PublicKey)
	d, err := regReq.SetOfficerDigest(ctx, offAddr, true, far)
	require.NoError(t, err)
	_, err = regReq.SetOfficer(ctx, offAddr, true, chain.OwnerAuth{Deadline: far, Signature: signDigest(ownerReq, d)})
	require.NoError(t, err)

	ec, err := ethclient.DialContext(ctx, rpcURL)
	require.NoError(t, err)
	defer ec.Close()
	hdr, err := ec.HeaderByNumber(ctx, nil)
	require.NoError(t, err)

	a := &Activities{Agreements: agrReq}
	const total = 100
	var wg sync.WaitGroup
	errs := make([]error, total)
	hashes := make([]common.Hash, total)
	latencies := make([]time.Duration, total)

	tplHash := crypto.Keccak256Hash([]byte("bench-tpl"))
	termsHash := crypto.Keccak256Hash([]byte("bench-terms"))
	validUntil := hdr.Time + 86_400

	for i := 0; i < total; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			agrID := crypto.Keccak256Hash([]byte(fmt.Sprintf("hardhat-100tx-%d-%d", time.Now().UnixNano(), i)))
			prop := eip712.Proposal{
				AgreementID:  agrID,
				Requester:    agrReq.From(),
				Provider:     regProv.From(),
				TemplateHash: tplHash,
				TermsHash:    termsHash,
				ValidUntil:   validUntil,
				MaxRuns:      1,
				Deadline:     far,
			}
			pd, err := eip712.ProposeAgreementDigest(agrReq.Domain(), prop)
			if err != nil {
				errs[i] = err
				return
			}
			in := AgreementWriteInput{
				Op:           AgreementOpPropose,
				AgreementID:  agrID.Hex(),
				Provider:     regProv.From().Hex(),
				TemplateHash: tplHash.Hex(),
				TermsHash:    termsHash.Hex(),
				ValidUntil:   validUntil,
				MaxRuns:      1,
				Deadline:     far.String(),
				Signature:    "0x" + common.Bytes2Hex(signDigest(offReq, pd)),
			}
			start := time.Now()
			res, err := a.AgreementWrite(ctx, in)
			latencies[i] = time.Since(start)
			errs[i] = err
			if res.TxHash != "" {
				hashes[i] = common.HexToHash(res.TxHash)
			}
		}(i)
	}
	wg.Wait()

	nonces := make([]uint64, 0, total)
	seenNonce := map[uint64]bool{}
	for i, err := range errs {
		require.NoError(t, err, "hardhat tx %d failed", i)
		tx, _, err := ec.TransactionByHash(ctx, hashes[i])
		require.NoError(t, err)
		require.False(t, seenNonce[tx.Nonce()], "duplicate nonce %d", tx.Nonce())
		seenNonce[tx.Nonce()] = true
		nonces = append(nonces, tx.Nonce())
	}
	sort.Slice(nonces, func(i, j int) bool { return nonces[i] < nonces[j] })
	for i := 1; i < len(nonces); i++ {
		require.Equal(t, nonces[i-1]+1, nonces[i], "non-contiguous nonces on Hardhat: %v", nonces)
	}

	sorted := append([]time.Duration(nil), latencies...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	p50 := percentileSorted(sorted, 50)
	p95 := percentileSorted(sorted, 95)
	p99 := percentileSorted(sorted, 99)
	maxLat := sorted[len(sorted)-1]
	t.Logf("Hardhat 100-tx latencies: p50=%s p95=%s p99=%s max=%s (nonces %d..%d)",
		p50, p95, p99, maxLat, nonces[0], nonces[len(nonces)-1])
	require.Less(t, p95, 30*time.Second, "Hardhat 100-tx p95=%s >= 30s", p95)
}
