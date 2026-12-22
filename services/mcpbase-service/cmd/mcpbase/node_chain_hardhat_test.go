package main

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/shared/pkg/canon"
	chainpkg "github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"gorm.io/gorm"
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

// Live-chain overrides (dev/embassy/testnet-check.sh). Unset, the tests run
// against a local Hardhat node exactly as before.
//
//	EMBASSY_TEST_CHAIN_ID       chain id (default 31337)
//	EMBASSY_TEST_FUNDER_KEY     key that funds the node wallets (default Hardhat #0)
//	EMBASSY_TEST_FUND_WEI       amount per node wallet (default 1e18)
//	EMBASSY_TEST_TIMEOUT_SCALE  multiplies every wait (default 1)
func testChainID() int64 {
	if id, err := strconv.ParseInt(strings.TrimSpace(os.Getenv("EMBASSY_TEST_CHAIN_ID")), 10, 64); err == nil && id > 0 {
		return id
	}
	return 31337
}

func testFunderKey() string {
	if k := strings.TrimPrefix(strings.TrimSpace(os.Getenv("EMBASSY_TEST_FUNDER_KEY")), "0x"); k != "" {
		return k
	}
	return hardhatFunder
}

func testFundWei() *big.Int {
	if v, ok := new(big.Int).SetString(strings.TrimSpace(os.Getenv("EMBASSY_TEST_FUND_WEI")), 10); ok && v.Sign() > 0 {
		return v
	}
	return new(big.Int).Mul(big.NewInt(1e18), big.NewInt(1))
}

func testTimeout(d time.Duration) time.Duration {
	if s, err := strconv.Atoi(strings.TrimSpace(os.Getenv("EMBASSY_TEST_TIMEOUT_SCALE"))); err == nil && s > 1 {
		return d * time.Duration(s)
	}
	return d
}

func TestHardhat_SetupWizardRegistersWithVaultWallet(t *testing.T) {
	n, owner := hardhatRegisteredNodeOwner(t)
	ctx := context.Background()
	port := &dashboardNodePort{node: n}
	self := common.HexToAddress(n.wizard.Status().OperatorAddr)
	actor := crypto.PubkeyToAddress(owner.PublicKey).Hex()
	const revisedName = "Hardhat updated node"
	if sent, err := port.UpdateNode(ctx, self.Hex(), map[string]any{"displayName": revisedName}); err != nil || sent["status"] != "pending" {
		t.Fatalf("update node: %+v, %v", sent, err)
	}
	waitFor(t, "updated node to finalize", 30*time.Second, func() bool {
		view, err := port.GetNode(ctx)
		return err == nil && view["registered"] == true && view["displayName"] == revisedName
	})
	officerKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	officer := crypto.PubkeyToAddress(officerKey.PublicKey)
	change := map[string]any{"officer": officer.Hex(), "active": true}
	challenge, err := port.UpdateOfficers(ctx, actor, change)
	if err != nil {
		t.Fatal(err)
	}
	signDashboardOwnerDecision(t, owner, challenge, change)
	forged := map[string]any{"officer": officer.Hex(), "active": false, "deadline": change["deadline"], "ownerSig": change["ownerSig"]}
	if sent, err := port.UpdateOfficers(ctx, actor, forged); err == nil {
		t.Fatalf("altered decision was accepted: %+v", sent)
	}
	if sent, err := port.UpdateOfficers(ctx, actor, change); err != nil || sent["status"] != "pending" {
		t.Fatalf("set Officer: %+v, %v", sent, err)
	}
	waitFor(t, "officer grant to finalize", 30*time.Second, func() bool {
		active, err := n.chain.reader.IsOfficerFinalized(ctx, self, officer)
		return err == nil && active
	})
	if _, err := port.UpdateOfficers(ctx, actor, change); err == nil {
		t.Fatal("owner signature was replayed")
	}
	remove := map[string]any{"officer": officer.Hex(), "active": false}
	challenge, err = port.UpdateOfficers(ctx, self.Hex(), remove)
	if err != nil {
		t.Fatal(err)
	}
	signDashboardOwnerDecision(t, owner, challenge, remove)
	if sent, err := port.UpdateOfficers(ctx, actor, remove); err != nil || sent["status"] != "pending" {
		t.Fatalf("remove Officer: %+v, %v", sent, err)
	}
	waitFor(t, "officer removal to finalize", 30*time.Second, func() bool {
		active, err := n.chain.reader.IsOfficerFinalized(ctx, self, officer)
		return err == nil && !active
	})
	freeze := map[string]any{}
	challenge, err = port.FreezeNode(ctx, actor, freeze)
	if err != nil {
		t.Fatal(err)
	}
	signDashboardOwnerDecision(t, owner, challenge, freeze)
	if sent, err := port.FreezeNode(ctx, actor, freeze); err != nil || sent["status"] != "pending" {
		t.Fatalf("freeze node: %+v, %v", sent, err)
	}
	waitFor(t, "node freeze to finalize", 30*time.Second, func() bool {
		view, err := port.GetNode(ctx)
		return err == nil && view["frozen"] == true && view["registered"] == false
	})
}

func signDashboardOwnerDecision(t *testing.T, owner *ecdsa.PrivateKey, challenge, request map[string]any) {
	t.Helper()
	typed := challenge["typed_data"].(map[string]any)
	request["deadline"] = typed["message"].(map[string]any)["deadline"]
	request["ownerSig"] = officerSign(t, owner, typed["digest"].(string))
}

// hardhatRegisteredNode runs the full setup on Hardhat and returns the
// registered node (vault unlocked).
func hardhatRegisteredNode(t *testing.T) *nodeAPI {
	n, _ := hardhatRegisteredNodeOwner(t)
	return n
}

// hardhatRegisteredNodeOwner is hardhatRegisteredNode plus the owner key.
func hardhatRegisteredNodeOwner(t *testing.T) (*nodeAPI, *ecdsa.PrivateKey) {
	t.Helper()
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
	t.Setenv("MONAD_CHAIN_ID", strconv.FormatInt(testChainID(), 10))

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
	deadlineAt := time.Now().Add(testTimeout(30 * time.Second))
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
	return n, owner
}

// F-STO-07/08 on Hardhat: the anchorer writes the audit head with the vault
// wallet, the finalized lastAuditHead matches, and a self-consistent rewrite
// of the local log no longer matches the chain.
func TestHardhat_AuditHeadAnchoredAndCrossChecked(t *testing.T) {
	if os.Getenv("EMBASSY_AGREEMENTS_ADDRESS") == "" {
		t.Skip("EMBASSY_AGREEMENTS_ADDRESS not set")
	}
	n := hardhatRegisteredNode(t)
	ctx := context.Background()
	db := sqliteDB(t)
	if err := n.useAuditDB(ctx, db); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: gateway.AuditEventLogin, Actor: "0xabc"})
	}
	an := &embassydb.AuditAnchorer{Log: n.auditLog, Every: 3, Anchor: func(ctx context.Context, idx uint64, head [32]byte) (string, error) {
		c, _, err := n.agreementsClient()
		if err != nil {
			return "", err
		}
		return c.AnchorAuditHead(ctx, idx, head)
	}}
	rec, err := an.Tick(ctx)
	if err != nil || rec == nil || rec.Idx < 3 {
		t.Fatalf("anchor: %+v %v", rec, err)
	}
	integ := nodeIntegrity{n: n}
	chk, match, ok, err := integ.ChainCheck(ctx)
	if err != nil || !ok || !match {
		t.Fatalf("chain check after anchoring: %+v match=%v ok=%v err=%v", chk, match, ok, err)
	}
	// Rewrite: change entry 1 and recompute every hash after it.
	db.Exec("DROP TRIGGER embassy_audit_entries_no_update")
	db.Exec("DROP TRIGGER embassy_audit_anchors_no_update")
	db.Exec(`UPDATE embassy_audit_entries SET actor = '0xevil' WHERE idx = 1`)
	recomputeChain(t, db)
	db.Exec(`UPDATE embassy_audit_anchors SET head_hash = (SELECT entry_hash FROM embassy_audit_entries WHERE embassy_audit_entries.idx = embassy_audit_anchors.idx)`)
	if res, _ := n.auditLog.Verify(ctx, 0, 0); !res.Valid {
		t.Fatalf("the rewrite should be locally consistent: %+v", res)
	}
	if _, match, _, err := integ.ChainCheck(ctx); err != nil || match {
		t.Fatalf("rewritten log still matches the chain (err %v)", err)
	}
	t.Logf("anchored idx %d tx %s; rewrite caught by the chain head", rec.Idx, rec.TxHash)
}

func fund(t *testing.T, ctx context.Context, rpcURL string, to common.Address) {
	t.Helper()
	ec, err := ethclient.Dial(rpcURL)
	if err != nil {
		t.Fatal(err)
	}
	key, err := crypto.HexToECDSA(testFunderKey())
	if err != nil {
		t.Fatal("funder key: invalid hex")
	}
	from := crypto.PubkeyToAddress(key.PublicKey)
	nonce, err := ec.PendingNonceAt(ctx, from)
	if err != nil {
		t.Fatal(err)
	}
	gp, _ := ec.SuggestGasPrice(ctx)
	tx := types.NewTx(&types.LegacyTx{Nonce: nonce, To: &to, Value: testFundWei(), Gas: 21000, GasPrice: gp})
	signed, err := types.SignTx(tx, types.LatestSignerForChainID(big.NewInt(testChainID())), key)
	if err != nil {
		t.Fatal(err)
	}
	if err := ec.SendTransaction(ctx, signed); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(testTimeout(5 * time.Second))
	for time.Now().Before(deadline) {
		if r, err := ec.TransactionReceipt(ctx, signed.Hash()); err == nil && r != nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("funding tx not mined")
}

// recomputeChain rewrites every stored hash so the log is self-consistent
// again (what an attacker with database access would do).
func recomputeChain(t *testing.T, db *gorm.DB) {
	t.Helper()
	type row struct {
		Idx           int64
		Ts            int64
		EventType     string
		Actor         string
		PayloadRefs   string
		FormatVersion int
	}
	var rows []row
	db.Raw("SELECT idx, ts, event_type, actor, payload_refs, format_version FROM embassy_audit_entries ORDER BY idx").Scan(&rows)
	prev := canon.GenesisPrevHash
	for _, r := range rows {
		refs := map[string]string{}
		_ = json.Unmarshal([]byte(r.PayloadRefs), &refs)
		ph, _ := canon.Hash(refs)
		eh, _ := canon.AuditEntryHash(prev, canon.AuditMeta{Idx: r.Idx, Ts: r.Ts, Type: r.EventType, Actor: r.Actor, FormatVersion: r.FormatVersion}, refs)
		db.Exec("UPDATE embassy_audit_entries SET payload_hash = ?, prev_hash = ?, entry_hash = ? WHERE idx = ?",
			hex.EncodeToString(ph[:]), hex.EncodeToString(prev[:]), hex.EncodeToString(eh[:]), r.Idx)
		prev = eh
	}
}
