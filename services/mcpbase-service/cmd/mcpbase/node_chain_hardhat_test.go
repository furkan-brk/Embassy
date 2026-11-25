package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	chainpkg "github.com/agenttale/shared/pkg/chain"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// F-GW-08 end to end on a real Hardhat node: the SetupWizard registers the
// node on EmbassyRegistry v2 with the wallet held in the keyring vault and
// reaches "registered" from the finalized block. Skipped unless
//
//	cd contracts && npx hardhat node &
//	npm run deploy:embassy:local
//	EMBASSY_HARDHAT_RPC=http://127.0.0.1:8545 EMBASSY_REGISTRY_ADDRESS=0x… \
//	  go test ./cmd/mcpbase -run Hardhat -v
//
// Hardhat account #0 (public default key, never funded on a real network)
// only pays the fresh vault wallet's gas.
const hardhatFunder = "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"

func TestHardhat_SetupWizardRegistersWithVaultWallet(t *testing.T) {
	rpcURL, registry := os.Getenv("EMBASSY_HARDHAT_RPC"), os.Getenv("EMBASSY_REGISTRY_ADDRESS")
	if rpcURL == "" || registry == "" {
		t.Skip("EMBASSY_HARDHAT_RPC / EMBASSY_REGISTRY_ADDRESS not set")
	}
	oldPoll := finalizedPoll
	finalizedPoll = 200 * time.Millisecond
	t.Cleanup(func() { finalizedPoll = oldPoll })
	ctx := context.Background()
	clearKeyEnv(t)
	t.Setenv("MONAD_RPC_URL", rpcURL)
	t.Setenv("EMBASSY_REGISTRY_ADDRESS", registry)
	t.Setenv("MONAD_CHAIN_ID", "31337")

	n, err := newNodeAPI()
	if err != nil {
		t.Fatal(err)
	}
	if err := n.openKeys(ctx, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	router, err := n.dashboardRouter(ctx, nil, nil, embassy.Config{})
	if err != nil {
		t.Fatal(err)
	}
	post := func(path string, body any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(string(raw)))
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	if rec := post("/setup/init", map[string]any{"passphrase": devPass}); rec.Code != http.StatusOK {
		t.Fatalf("init: %d %s", rec.Code, rec.Body)
	}
	rec := post("/setup/keys", map[string]any{})
	var keys gateway.StatusResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &keys)
	if rec.Code != http.StatusOK || keys.OperatorAddr == "" {
		t.Fatalf("keys: %d %s", rec.Code, rec.Body)
	}
	node := common.HexToAddress(keys.OperatorAddr)
	fund(t, ctx, rpcURL, node)

	owner, _ := crypto.GenerateKey()
	ownerAddr := crypto.PubkeyToAddress(owner.PublicKey)
	req := httptest.NewRequest(http.MethodGet, "/setup/owner-typed-data?owner="+strings.ToLower(ownerAddr.Hex()), nil)
	tdRec := httptest.NewRecorder()
	router.ServeHTTP(tdRec, req)
	var td struct {
		Digest  string         `json:"digest"`
		Message map[string]any `json:"message"`
	}
	if err := json.Unmarshal(tdRec.Body.Bytes(), &td); err != nil || td.Digest == "" {
		t.Fatalf("typed data: %d %s", tdRec.Code, tdRec.Body)
	}
	reader, _ := chainpkg.NewEmbassyNodeReader(rpcURL, registry)
	digest, _ := hex.DecodeString(strings.TrimPrefix(td.Digest, "0x"))
	sig, err := crypto.Sign(digest, owner)
	if err != nil {
		t.Fatal(err)
	}
	sig[64] += 27
	deadline := uint64(td.Message["deadline"].(float64))
	rec = post("/setup/register", gateway.RegisterSetupRequest{Owner: strings.ToLower(ownerAddr.Hex()),
		DisplayName: "Hardhat vault node", BlobEndpoint: "https://vault-node.invalid/blobs",
		Deadline: deadline, OwnerSig: "0x" + hex.EncodeToString(sig)})
	if rec.Code != http.StatusOK {
		t.Fatalf("register: %d %s", rec.Code, rec.Body)
	}
	deadlineAt := time.Now().Add(30 * time.Second)
	for n.wizard.Status().State != gateway.SetupStateRegistered {
		if time.Now().After(deadlineAt) {
			t.Fatalf("not registered: %+v", n.wizard.Status())
		}
		time.Sleep(200 * time.Millisecond)
	}
	got, err := reader.OwnerOfFinalized(ctx, node)
	if err != nil || got != ownerAddr {
		t.Fatalf("finalized owner %s (%v), want %s", got.Hex(), err, ownerAddr.Hex())
	}
	t.Logf("registered %s, owner %s, tx %s", node.Hex(), ownerAddr.Hex(), n.wizard.Status().TxHash)
}

func fund(t *testing.T, ctx context.Context, rpcURL string, to common.Address) {
	t.Helper()
	ec, err := ethclient.Dial(rpcURL)
	if err != nil {
		t.Fatal(err)
	}
	key, _ := crypto.HexToECDSA(hardhatFunder)
	from := crypto.PubkeyToAddress(key.PublicKey)
	nonce, err := ec.PendingNonceAt(ctx, from)
	if err != nil {
		t.Fatal(err)
	}
	gp, _ := ec.SuggestGasPrice(ctx)
	tx := types.NewTx(&types.LegacyTx{Nonce: nonce, To: &to, Value: new(big.Int).Mul(big.NewInt(1e18), big.NewInt(1)), Gas: 21000, GasPrice: gp})
	signed, err := types.SignTx(tx, types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	if err := ec.SendTransaction(ctx, signed); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 50; i++ {
		if r, err := ec.TransactionReceipt(ctx, signed.Hash()); err == nil && r != nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("funding tx not mined")
}
