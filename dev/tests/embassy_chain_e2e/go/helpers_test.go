package embassy_chain_e2e_test

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/eip712"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	hardhatFunderHex = "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"
	e2eChainID       = int64(31337)
)

var (
	fundMu sync.Mutex
	far    = new(big.Int).Lsh(big.NewInt(1), 62)
)

type envConfig struct {
	RPCURL     string
	Registry   string
	Jobs       string
	Agreements string
}

func loadEnvConfig(t *testing.T) envConfig {
	t.Helper()
	rpcURL := os.Getenv("E2E_RPC_URL")
	if rpcURL == "" {
		rpcURL = os.Getenv("EMBASSY_HARDHAT_RPC")
	}
	reg := os.Getenv("EMBASSY_REGISTRY_ADDRESS")
	jobs := os.Getenv("EMBASSY_JOBS_ADDRESS")
	agr := os.Getenv("EMBASSY_AGREEMENTS_ADDRESS")
	if rpcURL == "" || reg == "" || jobs == "" || agr == "" {
		t.Fatalf("E2E_RPC_URL/EMBASSY_HARDHAT_RPC and EMBASSY_{REGISTRY,JOBS,AGREEMENTS}_ADDRESS must be set (run via run_e2e.ps1)")
	}
	return envConfig{
		RPCURL:     rpcURL,
		Registry:   reg,
		Jobs:       jobs,
		Agreements: agr,
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	require.NoError(t, err)
	for i := 0; i < 8; i++ {
		if _, err := os.Stat(filepath.Join(dir, "contracts", "test", "vectors", "eip712.json")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	t.Fatal("unable to locate repo root from working directory")
	return ""
}

func freshKey(t *testing.T) (*ecdsa.PrivateKey, common.Address, string) {
	t.Helper()
	k, err := crypto.GenerateKey()
	require.NoError(t, err)
	return k, crypto.PubkeyToAddress(k.PublicKey), common.Bytes2Hex(crypto.FromECDSA(k))
}

func fundAccount(t *testing.T, rpcURL string, to common.Address, ethCount int64) {
	t.Helper()
	fundMu.Lock()
	defer fundMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	ec, err := ethclient.DialContext(ctx, rpcURL)
	require.NoError(t, err)
	defer ec.Close()

	key, err := crypto.HexToECDSA(hardhatFunderHex)
	require.NoError(t, err)
	from := crypto.PubkeyToAddress(key.PublicKey)

	nonce, err := ec.PendingNonceAt(ctx, from)
	require.NoError(t, err)
	gp, err := ec.SuggestGasPrice(ctx)
	require.NoError(t, err)

	val := new(big.Int).Mul(big.NewInt(1e18), big.NewInt(ethCount))
	tx := types.NewTx(&types.LegacyTx{
		Nonce:    nonce,
		To:       &to,
		Value:    val,
		Gas:      21000,
		GasPrice: gp,
	})
	signed, err := types.SignTx(tx, types.LatestSignerForChainID(big.NewInt(e2eChainID)), key)
	require.NoError(t, err)
	require.NoError(t, ec.SendTransaction(ctx, signed))

	for i := 0; i < 100; i++ {
		r, err := ec.TransactionReceipt(ctx, signed.Hash())
		if err == nil && r != nil {
			require.Equal(t, types.ReceiptStatusSuccessful, r.Status)
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("funding tx %s to %s was not mined", signed.Hash().Hex(), to.Hex())
}

func signDigest(t *testing.T, key *ecdsa.PrivateKey, digest common.Hash) []byte {
	t.Helper()
	sig, err := crypto.Sign(digest[:], key)
	require.NoError(t, err)
	sig[64] += 27
	return sig
}

func newEmbassyDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?_pragma=foreign_keys(1)"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })

	require.NoError(t, db.AutoMigrate(&models.ChainCheckpoint{}, &models.ChainEventSeen{}, &models.OutboxEvent{}))
	_, err = embassydb.Migrate(context.Background(), db)
	require.NoError(t, err)
	return db
}

type registeredNode struct {
	OpKey   *ecdsa.PrivateKey
	OpAddr  common.Address
	OpHex   string
	Owner   *ecdsa.PrivateKey
	OffKey  *ecdsa.PrivateKey
	OffAddr common.Address
	Reg     *chain.EmbassyRegistryClient
	Jobs    *chain.EmbassyJobsClient
	Agr     *chain.EmbassyAgreementsClient
}

func setupRegisteredNode(t *testing.T, cfg envConfig, tag string) registeredNode {
	t.Helper()
	ctx := context.Background()
	opKey, opAddr, opHex := freshKey(t)
	fundAccount(t, cfg.RPCURL, opAddr, 5)
	owner, _, _ := freshKey(t)
	offKey, offAddr, _ := freshKey(t)

	reg, err := chain.NewEmbassyRegistryClient(cfg.RPCURL, cfg.Registry, opHex, e2eChainID)
	require.NoError(t, err)
	jobs, err := chain.NewEmbassyJobsClient(cfg.RPCURL, cfg.Jobs, opHex, e2eChainID)
	require.NoError(t, err)
	agr, err := chain.NewEmbassyAgreementsClient(cfg.RPCURL, cfg.Agreements, opHex, e2eChainID)
	require.NoError(t, err)

	encKey := chain.Keccak256Hash([]byte("e2e-enc-" + tag + "-" + opAddr.Hex()))
	dReg, err := reg.RegisterDigest(ctx, crypto.PubkeyToAddress(owner.PublicKey), encKey, far)
	require.NoError(t, err)
	_, err = reg.Register(ctx, encKey, "https://"+tag+".example.invalid/blobs", "E2E "+tag, chain.OwnerAuth{
		Owner:     crypto.PubkeyToAddress(owner.PublicKey),
		Deadline:  far,
		Signature: signDigest(t, owner, dReg),
	})
	require.NoError(t, err)

	dOff, err := reg.SetOfficerDigest(ctx, offAddr, true, far)
	require.NoError(t, err)
	_, err = reg.SetOfficer(ctx, offAddr, true, chain.OwnerAuth{
		Deadline:  far,
		Signature: signDigest(t, owner, dOff),
	})
	require.NoError(t, err)

	return registeredNode{
		OpKey:   opKey,
		OpAddr:  opAddr,
		OpHex:   opHex,
		Owner:   owner,
		OffKey:  offKey,
		OffAddr: offAddr,
		Reg:     reg,
		Jobs:    jobs,
		Agr:     agr,
	}
}

func mineBlocks(t *testing.T, rpcURL string, count int) {
	t.Helper()
	for i := 0; i < count; i++ {
		rawRPC(t, rpcURL, "evm_mine", []any{})
	}
}

func latestBlockTimestamp(t *testing.T, rpcURL string) uint64 {
	t.Helper()
	ec, err := ethclient.Dial(rpcURL)
	require.NoError(t, err)
	defer ec.Close()
	h, err := ec.HeaderByNumber(context.Background(), nil)
	require.NoError(t, err)
	return h.Time
}

func rawRPC(t *testing.T, rpcURL, method string, params any) json.RawMessage {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  method,
		"params":  params,
	})
	require.NoError(t, err)
	resp, err := http.Post(rpcURL, "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	var out struct {
		Result json.RawMessage `json:"result"`
		Error  any             `json:"error"`
	}
	require.NoError(t, json.Unmarshal(raw, &out))
	require.Nil(t, out.Error, "RPC %s failed: %s", method, string(raw))
	return out.Result
}

// rpcFaultProxy forwards JSON-RPC requests to targetURL while allowing
// opaque-box fault injection and raw transaction inspection.
type rpcFaultProxy struct {
	targetURL string
	srv       *httptest.Server

	mu        sync.Mutex
	calls     []string
	sentTxs   []*types.Transaction
	onRequest func(method string, id json.RawMessage, params []json.RawMessage, w http.ResponseWriter, r *http.Request) (handled bool)
}

func newRPCFaultProxy(t *testing.T, targetURL string) *rpcFaultProxy {
	t.Helper()
	p := &rpcFaultProxy{targetURL: targetURL}
	p.srv = httptest.NewServer(http.HandlerFunc(p.handle))
	t.Cleanup(p.srv.Close)
	return p
}

func (p *rpcFaultProxy) URL() string { return p.srv.URL }

func (p *rpcFaultProxy) SentTxs() []*types.Transaction {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]*types.Transaction(nil), p.sentTxs...)
}

func (p *rpcFaultProxy) Calls() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.calls...)
}

func (p *rpcFaultProxy) handle(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var req struct {
		ID     json.RawMessage   `json:"id"`
		Method string            `json:"method"`
		Params []json.RawMessage `json:"params"`
	}
	_ = json.Unmarshal(raw, &req)

	p.mu.Lock()
	p.calls = append(p.calls, req.Method)
	if req.Method == "eth_sendRawTransaction" && len(req.Params) > 0 {
		var hexTx string
		if json.Unmarshal(req.Params[0], &hexTx) == nil {
			if b, err := hexutil.Decode(hexTx); err == nil {
				var tx types.Transaction
				if tx.UnmarshalBinary(b) == nil {
					p.sentTxs = append(p.sentTxs, &tx)
				}
			}
		}
	}
	hook := p.onRequest
	p.mu.Unlock()

	if hook != nil && hook(req.Method, req.ID, req.Params, w, r) {
		return
	}

	resp, err := http.Post(p.targetURL, "application/json", bytes.NewReader(raw))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	for k, vals := range resp.Header {
		for _, v := range vals {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

func drainListener(t *testing.T, l *chaintq.Listener) int {
	t.Helper()
	ctx := context.Background()
	steps := 0
	for i := 0; i < 10_000; i++ {
		moved, err := l.Step(ctx)
		require.NoError(t, err)
		if !moved {
			return steps
		}
		steps++
	}
	t.Fatal("listener never caught up")
	return steps
}

func signProposal(t *testing.T, agr *chain.EmbassyAgreementsClient, offKey *ecdsa.PrivateKey, p eip712.Proposal) chain.OfficerAuth {
	t.Helper()
	d, err := eip712.ProposeAgreementDigest(agr.Domain(), p)
	require.NoError(t, err)
	return chain.OfficerAuth{Deadline: p.Deadline, Signature: signDigest(t, offKey, d)}
}

func signAgreementDecision(t *testing.T, agr *chain.EmbassyAgreementsClient, offKey *ecdsa.PrivateKey, agID, termsHash [32]byte, dec eip712.Decision) chain.OfficerAuth {
	t.Helper()
	d, err := eip712.AgreementDecisionDigest(agr.Domain(), agID, termsHash, dec, far)
	require.NoError(t, err)
	return chain.OfficerAuth{Deadline: far, Signature: signDigest(t, offKey, d)}
}

func signReportApproval(t *testing.T, agr *chain.EmbassyAgreementsClient, offKey *ecdsa.PrivateKey, agID, repID, contentHash [32]byte) chain.OfficerAuth {
	t.Helper()
	d, err := eip712.ReportApprovalDigest(agr.Domain(), agID, repID, contentHash, far)
	require.NoError(t, err)
	return chain.OfficerAuth{Deadline: far, Signature: signDigest(t, offKey, d)}
}

func hexNo0x32(b [32]byte) string {
	return strings.TrimPrefix(strings.ToLower(common.Hash(b).Hex()), "0x")
}

func addrLower(a common.Address) string {
	return strings.ToLower(a.Hex())
}

func uniqueHash(tag string) [32]byte {
	return chain.Keccak256Hash([]byte(fmt.Sprintf("%s-%d", tag, time.Now().UnixNano())))
}
