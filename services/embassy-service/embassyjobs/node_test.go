package embassyjobs

import (
	"bytes"
	"context"
	"errors"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/middleware"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/netguard"
	"github.com/agenttale/shared/testutil"
	"github.com/ethereum/go-ethereum/common"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// fakeNodeChain is both the key-less reader and the chain-tq writer: writes
// mutate the record the way EmbassyRegistry does.
type fakeNodeChain struct {
	node          chain.EmbassyNode
	balance       *big.Int
	price         *big.Int
	writes        []chaintq.RegistryWriteInput
	failNext      error // returned WITHOUT changing the record (nothing landed)
	applyThenFail error // record changes, then this error (the answer was lost)
}

func (f *fakeNodeChain) Node(context.Context, common.Address) (chain.EmbassyNode, error) {
	return f.node, nil
}
func (f *fakeNodeChain) Balance(context.Context, common.Address) (*big.Int, error) {
	if f.balance == nil {
		return nil, errors.New("rpc down")
	}
	return f.balance, nil
}
func (f *fakeNodeChain) GasPrice(context.Context) (*big.Int, error) {
	if f.price == nil {
		return nil, errors.New("rpc down")
	}
	return f.price, nil
}

func (f *fakeNodeChain) RegistryWrite(_ context.Context, in chaintq.RegistryWriteInput) (chaintq.RegistryWriteResult, error) {
	f.writes = append(f.writes, in)
	if err := f.failNext; err != nil {
		f.failNext = nil
		return chaintq.RegistryWriteResult{}, err
	}
	key := func() [32]byte {
		pub, err := embassycrypto.ParsePublicKey(in.EncPubKey)
		if err != nil {
			panic(err)
		}
		return pub
	}
	switch in.Op {
	case chaintq.RegistryOpRegister:
		f.node.Active, f.node.KeyCompromised = true, false
		f.node.KeyVersion++
		f.node.EncPubKey, f.node.BlobEndpoint, f.node.DisplayName = key(), in.BlobEndpoint, in.DisplayName
	case chaintq.RegistryOpRotateKey:
		f.node.KeyVersion++
		f.node.EncPubKey, f.node.KeyCompromised = key(), in.Compromised
	case chaintq.RegistryOpUpdateEndpoint:
		f.node.BlobEndpoint = in.BlobEndpoint
	case chaintq.RegistryOpUpdateDisplayName:
		f.node.DisplayName = in.DisplayName
	case chaintq.RegistryOpDeregister:
		f.node.Active = false
	}
	if err := f.applyThenFail; err != nil {
		f.applyThenFail = nil
		return chaintq.RegistryWriteResult{}, err
	}
	return chaintq.RegistryWriteResult{TxHash: "0xtx", Signer: in.ExpectSigner}, nil
}

var nodeSelf = common.HexToAddress("0x00000000000000000000000000000000000000aa")

func publicGuard() *netguard.Guard {
	return netguard.New(nil).WithLookup(func(string) ([]net.IP, error) { return []net.IP{net.ParseIP("93.184.216.34")}, nil })
}

// testOwnerSig is a well-formed owner authorisation; the fake chain does not
// verify it (the registry contract does — see chain's Hardhat test).
var testOwnerSig = OwnerSignature{Owner: "0x000000000000000000000000000000000000bEEF", Deadline: "1900000000",
	Signature: "0x" + strings.Repeat("11", 64) + "1b"}

func (f *fakeNodeChain) OwnerNonce(context.Context, common.Address) (*big.Int, error) {
	return big.NewInt(3), nil
}
func (f *fakeNodeChain) RegistryAddress() common.Address {
	return common.HexToAddress("0x00000000000000000000000000000000000000e1")
}

func newNodeTest(t *testing.T) (*NodeService, *fakeNodeChain) {
	t.Helper()
	db := testutil.NewTestDB(t)
	f := &fakeNodeChain{balance: new(big.Int).Lsh(big.NewInt(1), 80), price: big.NewInt(50e9)}
	return &NodeService{DB: db, Keys: &KeyringStore{DB: db, KEK: "kek-node"},
		Keyring: embassycrypto.NewKeyring(24*time.Hour, 7*24*time.Hour), Self: nodeSelf,
		Reader: f, Writer: f, Guard: publicGuard()}, f
}

func nodeCode(t *testing.T, err error) string {
	t.Helper()
	var ne *NodeError
	require.True(t, errors.As(err, &ne), "want *NodeError, got %v", err)
	return ne.Code
}

func TestNodeRegister_HappyPath(t *testing.T) {
	s, f := newNodeTest(t)
	res, err := s.Register(context.Background(), "0xop", " Acme Ltd ", "https://node.example.org/", testOwnerSig)
	require.NoError(t, err)
	require.Equal(t, models.EmbassyNodeOpOK, res.Status)
	require.Len(t, f.writes, 1)
	w := f.writes[0]
	require.Equal(t, chaintq.RegistryOpRegister, w.Op)
	require.Equal(t, "https://node.example.org", w.BlobEndpoint, "endpoint normalised to a bare origin")
	require.Equal(t, "Acme Ltd", w.DisplayName)
	require.Equal(t, nodeSelf.Hex(), w.ExpectSigner)
	require.Equal(t, testOwnerSig.Owner, w.Owner)
	require.Equal(t, testOwnerSig.Deadline, w.OwnerDeadline)
	require.Equal(t, testOwnerSig.Signature, w.OwnerSig)
	ver, pub, err := s.Keyring.Current()
	require.NoError(t, err)
	require.Equal(t, uint32(1), ver)
	require.Equal(t, pub.Hex(), w.EncPubKey)

	v := res.Node
	require.True(t, v.Registered)
	require.Equal(t, uint32(1), v.KeyVersion)
	require.Equal(t, uint32(1), v.ChainKeyVersion)
	require.False(t, v.KeyMismatch)
	require.NotEmpty(t, v.PrivacyNotice)
	require.NotNil(t, v.LastOp)
	require.Equal(t, models.EmbassyNodeOpOK, v.LastOp.Status)

	// The keyring was persisted: a reload sees the same current key.
	kr2, err := s.Keys.Load(context.Background(), time.Hour, time.Hour)
	require.NoError(t, err)
	v2, pub2, err := kr2.Current()
	require.NoError(t, err)
	require.Equal(t, ver, v2)
	require.Equal(t, pub, pub2)
}

// Crash after the chain write, before we saw the answer: the re-run reads the
// chain, finds our key active and sends nothing.
func TestNodeRegister_IdempotentAfterLostAnswer(t *testing.T) {
	s, f := newNodeTest(t)
	f.applyThenFail = &chaintq.RegistryError{Msg: "no answer from chain-tq in time"}
	_, err := s.Register(context.Background(), "0xop", "Acme", "https://node.example.org", testOwnerSig)
	require.Equal(t, "chain_timeout", nodeCode(t, err))

	res, err := s.Register(context.Background(), "0xop", "Acme", "https://node.example.org", testOwnerSig)
	require.NoError(t, err)
	require.Equal(t, models.EmbassyNodeOpConverged, res.Status)
	require.Len(t, f.writes, 1, "no second register")
	require.True(t, res.Node.Registered)
	require.False(t, res.Node.KeyMismatch)
}

// Crash after the local key was installed but before the tx landed: the
// re-run reuses that key (same version, same public key) instead of minting
// another, and the interim GET flags rotation_incomplete.
func TestNodeRegister_ReusesLocalKeyAfterFailedWrite(t *testing.T) {
	s, f := newNodeTest(t)
	f.failNext = &chaintq.RegistryError{Type: chaintq.ErrTypeTxFailed, Msg: "rpc said no"}
	_, err := s.Register(context.Background(), "0xop", "Acme", "https://node.example.org", testOwnerSig)
	require.Equal(t, "chain_write_failed", nodeCode(t, err))
	ver, pub, err := s.Keyring.Current()
	require.NoError(t, err)
	require.Equal(t, uint32(1), ver)

	res, err := s.Register(context.Background(), "0xop", "Acme", "https://node.example.org", testOwnerSig)
	require.NoError(t, err)
	require.Len(t, f.writes, 2)
	require.Equal(t, pub.Hex(), f.writes[1].EncPubKey, "same key re-sent")
	ver2, _, _ := s.Keyring.Current()
	require.Equal(t, uint32(1), ver2)
	require.True(t, res.Node.Registered)

	var ops []models.EmbassyNodeOp
	require.NoError(t, s.DB.Order("id").Find(&ops).Error)
	require.Len(t, ops, 2)
	require.Equal(t, models.EmbassyNodeOpFailed, ops[0].Status)
	require.Equal(t, chaintq.ErrTypeTxFailed, ops[0].ErrorType)
}

func TestNodeRegister_AmbiguousSendIsPending(t *testing.T) {
	s, f := newNodeTest(t)
	f.failNext = &chaintq.RegistryError{Type: chaintq.ErrTypeSendAmbiguous, Msg: "eof", TxHash: "0xamb"}
	res, err := s.Register(context.Background(), "0xop", "Acme", "https://node.example.org", testOwnerSig)
	require.NoError(t, err)
	require.Equal(t, models.EmbassyNodeOpPending, res.Status)
	require.Equal(t, "0xamb", res.TxHash)
}

func TestValidateBlobEndpoint(t *testing.T) {
	private := netguard.New(nil).WithLookup(func(string) ([]net.IP, error) { return []net.IP{net.ParseIP("10.1.2.3")}, nil })
	for _, raw := range []string{
		"http://node.example.org", "ftp://node.example.org", "node.example.org", "https://",
		"https://user:pw@node.example.org", "https://node.example.org?x=1", "https://node.example.org#f",
		"https://node.example.org/embassy", "https://node.exam\x01ple.org", "https://" + strings.Repeat("a", 260) + ".org", "",
	} {
		_, err := ValidateBlobEndpoint(publicGuard(), raw)
		require.Equal(t, "invalid_blob_endpoint", nodeCode(t, err), "accepted %q", raw)
	}
	_, err := ValidateBlobEndpoint(private, "https://node.example.org")
	require.Equal(t, "invalid_blob_endpoint", nodeCode(t, err), "private address must be refused")
	_, err = ValidateBlobEndpoint(nil, "https://127.0.0.1")
	require.Error(t, err, "loopback literal must be refused")

	got, err := ValidateBlobEndpoint(publicGuard(), "https://Node.example.org:8443/")
	require.NoError(t, err)
	require.Equal(t, "https://Node.example.org:8443", got)
}

func TestNodeRegister_InvalidInputSendsNothing(t *testing.T) {
	s, f := newNodeTest(t)
	_, err := s.Register(context.Background(), "0xop", "Acme", "http://node.example.org", testOwnerSig)
	require.Equal(t, "invalid_blob_endpoint", nodeCode(t, err))
	_, err = s.Register(context.Background(), "0xop", "bad‮name\x07", "https://node.example.org", testOwnerSig)
	require.Equal(t, "invalid_display_name", nodeCode(t, err))
	_, err = s.Register(context.Background(), "0xop", strings.Repeat("n", 65), "https://node.example.org", testOwnerSig)
	require.Equal(t, "invalid_display_name", nodeCode(t, err))
	require.Empty(t, f.writes)
	_, _, err = s.Keyring.Current()
	require.Error(t, err, "no key generated for a refused request")
}

func sealResultTo(t *testing.T, pub embassycrypto.PublicKey, version uint32) ([]byte, embassycrypto.ResultAAD) {
	t.Helper()
	aad := embassycrypto.ResultAAD{ChainID: big.NewInt(10143), Jobs: common.HexToAddress("0x01"), From: nodeSelf,
		To: common.HexToAddress("0x02"), FromKeyVersion: version, JobID: big.NewInt(7)}
	env, err := embassycrypto.Seal(nil, pub, aad, []byte(`{"ok":true}`))
	require.NoError(t, err)
	return env, aad
}

func openWith(s *NodeService, version uint32, env []byte, aad embassycrypto.ResultAAD) error {
	priv, err := s.Keyring.Key(version, time.Now())
	if err != nil {
		return err
	}
	_, err = embassycrypto.Open(env, priv, aad)
	return err
}

// Normal rotation keeps the old key for the grace window; an emergency one
// destroys it at once. Either way results peers seal to the NEW version (they
// read the registry per job) open with the new key.
func TestNodeRotate_NormalThenCompromised(t *testing.T) {
	s, f := newNodeTest(t)
	ctx := context.Background()
	_, err := s.Register(ctx, "0xop", "Acme", "https://node.example.org", testOwnerSig)
	require.NoError(t, err)
	_, pub1, _ := s.Keyring.Current()
	old, oldAAD := sealResultTo(t, pub1, 1)

	res, err := s.RotateKey(ctx, "0xop", false)
	require.NoError(t, err)
	require.Equal(t, uint32(2), res.Node.ChainKeyVersion)
	require.False(t, res.Node.KeyMismatch)
	require.False(t, f.writes[1].Compromised)
	_, pub2, _ := s.Keyring.Current()
	require.Equal(t, pub2.Hex(), f.writes[1].EncPubKey)
	require.NoError(t, openWith(s, 1, old, oldAAD), "old key retained after a normal rotation")
	env2, aad2 := sealResultTo(t, pub2, 2)
	require.NoError(t, openWith(s, 2, env2, aad2))

	res, err = s.RotateKey(ctx, "0xop", true)
	require.NoError(t, err)
	require.True(t, f.writes[2].Compromised)
	require.True(t, res.Node.Compromised)
	require.ErrorIs(t, openWith(s, 2, env2, aad2), embassycrypto.ErrKeyUnavailable, "compromised key destroyed at once")
	require.True(t, s.Keyring.IsCompromised(2))
	require.NoError(t, openWith(s, 1, old, oldAAD), "earlier normally-retired key keeps its own grace")
	_, pub3, _ := s.Keyring.Current()
	env3, aad3 := sealResultTo(t, pub3, 3)
	require.NoError(t, openWith(s, 3, env3, aad3))

	// The tombstone survives a restart (reject(6) for jobs sealed to v2).
	kr2, err := s.Keys.Load(ctx, 24*time.Hour, time.Hour)
	require.NoError(t, err)
	require.True(t, kr2.IsCompromised(2))
}

// A normal rotation installed locally whose tx never landed, re-run as an
// emergency rotation: the same new key is reused and the key it was retiring
// is destroyed now.
func TestNodeRotate_CompromisedReuseRevokesPrevious(t *testing.T) {
	s, f := newNodeTest(t)
	ctx := context.Background()
	_, err := s.Register(ctx, "0xop", "Acme", "https://node.example.org", testOwnerSig)
	require.NoError(t, err)
	f.failNext = &chaintq.RegistryError{Type: chaintq.ErrTypeTxFailed, Msg: "boom"}
	_, err = s.RotateKey(ctx, "0xop", false)
	require.Error(t, err)
	v := s.Status(ctx)
	require.True(t, v.KeyMismatch)
	require.Equal(t, MismatchRotationIncomplete, v.KeyMismatchReason)

	_, pub2, _ := s.Keyring.Current()
	_, err = s.RotateKey(ctx, "0xop", true)
	require.NoError(t, err)
	require.Equal(t, pub2.Hex(), f.writes[2].EncPubKey)
	_, err = s.Keyring.Key(1, time.Now())
	require.ErrorIs(t, err, embassycrypto.ErrKeyUnavailable)
	require.True(t, s.Keyring.IsCompromised(1))
}

func TestNodeRotate_NotRegistered(t *testing.T) {
	s, f := newNodeTest(t)
	_, err := s.RotateKey(context.Background(), "0xop", false)
	require.Equal(t, "not_registered", nodeCode(t, err))
	require.Empty(t, f.writes)
}

func TestNodeUpdate_SkipsUnchanged(t *testing.T) {
	s, f := newNodeTest(t)
	ctx := context.Background()
	_, err := s.Register(ctx, "0xop", "Acme", "https://node.example.org", testOwnerSig)
	require.NoError(t, err)
	same, newName := "Acme", "Acme Two"
	res, err := s.Update(ctx, "0xop", &same, nil)
	require.NoError(t, err)
	require.Equal(t, models.EmbassyNodeOpConverged, res.Status)
	require.Len(t, f.writes, 1)

	ep := "https://other.example.org"
	res, err = s.Update(ctx, "0xop", &newName, &ep)
	require.NoError(t, err)
	require.Equal(t, 2, res.TxCount)
	require.Equal(t, chaintq.RegistryOpUpdateEndpoint, f.writes[1].Op)
	require.Equal(t, chaintq.RegistryOpUpdateDisplayName, f.writes[2].Op)
	require.Equal(t, "Acme Two", res.Node.DisplayName)

	_, err = s.Update(ctx, "0xop", nil, nil)
	require.Equal(t, "nothing_to_update", nodeCode(t, err))
}

func TestNodeDeregister_RequiresConfirmation(t *testing.T) {
	s, f := newNodeTest(t)
	ctx := context.Background()
	_, err := s.Register(ctx, "0xop", "Acme", "https://node.example.org", testOwnerSig)
	require.NoError(t, err)
	for _, c := range []string{"", "yes", "0x00000000000000000000000000000000000000bb"} {
		_, err = s.Deregister(ctx, "0xop", c)
		require.Equal(t, "confirmation_required", nodeCode(t, err))
	}
	require.Len(t, f.writes, 1)
	res, err := s.Deregister(ctx, "0xop", strings.ToLower(nodeSelf.Hex()))
	require.NoError(t, err)
	require.False(t, res.Node.Registered)
	res, err = s.Deregister(ctx, "0xop", nodeSelf.Hex())
	require.NoError(t, err)
	require.Equal(t, models.EmbassyNodeOpConverged, res.Status)
	require.Len(t, f.writes, 2)
}

func TestClassifyGas_Boundaries(t *testing.T) {
	price := big.NewInt(2)
	crit := new(big.Int).Mul(price, new(big.Int).SetUint64(chain.EmbassyGasLimitRegister))
	low := new(big.Int).Mul(price, new(big.Int).SetUint64(chain.EmbassyGasLimitRegister+gasLowJobBudget*chain.EmbassyGasLimitCreateJob))
	minus1 := func(x *big.Int) *big.Int { return new(big.Int).Sub(x, big.NewInt(1)) }
	cases := []struct {
		bal  *big.Int
		want string
	}{
		{big.NewInt(0), GasCritical}, {minus1(crit), GasCritical}, {crit, GasLow},
		{minus1(low), GasLow}, {low, GasOK}, {nil, GasUnknown},
	}
	for _, c := range cases {
		st := ClassifyGas(c.bal, price, GasThresholds{})
		require.Equal(t, c.want, st.Level, "balance %v", c.bal)
	}
	st := ClassifyGas(low, price, GasThresholds{})
	require.Equal(t, low.String(), st.MinRecommendedWei)
	require.NotNil(t, st.EstimatedActions)
	require.Equal(t, int64(chain.EmbassyGasLimitRegister/chain.EmbassyGasLimitCreateJob+gasLowJobBudget), *st.EstimatedActions)

	// Absolute thresholds win and work without a gas price.
	th, err := ParseGasThresholds("1000", "10")
	require.NoError(t, err)
	require.Equal(t, GasCritical, ClassifyGas(big.NewInt(9), nil, th).Level)
	require.Equal(t, GasLow, ClassifyGas(big.NewInt(10), nil, th).Level)
	require.Equal(t, GasOK, ClassifyGas(big.NewInt(1000), nil, th).Level)
	require.Equal(t, GasUnknown, ClassifyGas(big.NewInt(1000), nil, GasThresholds{}).Level)
	_, err = ParseGasThresholds("-1", "")
	require.Error(t, err)
	_, err = ParseGasThresholds("", "abc")
	require.Error(t, err)
}

func TestNodeGas_InsufficientBeforeAndDuringWrite(t *testing.T) {
	s, f := newNodeTest(t)
	f.price = big.NewInt(100)
	f.balance = big.NewInt(100*chain.EmbassyGasLimitRegister - 1)
	_, err := s.Register(context.Background(), "0xop", "Acme", "https://node.example.org", testOwnerSig)
	require.Equal(t, "insufficient_gas", nodeCode(t, err))
	require.Contains(t, err.Error(), "Fund the wallet")
	require.Empty(t, f.writes, "nothing sent")
	_, _, kerr := s.Keyring.Current()
	require.Error(t, kerr, "no key installed before a write the wallet cannot pay for")
	v := s.Status(context.Background())
	require.Equal(t, GasCritical, v.Gas.Level)
	require.NotEmpty(t, v.Warnings)

	// Balance unreadable → the write is attempted; the RPC's verdict is mapped.
	f.balance = nil
	f.failNext = &chaintq.RegistryError{Type: chaintq.ErrTypeInsufficientFunds, Msg: "insufficient funds for gas * price + value"}
	_, err = s.Register(context.Background(), "0xop", "Acme", "https://node.example.org", testOwnerSig)
	require.Equal(t, "insufficient_gas", nodeCode(t, err))
	var op models.EmbassyNodeOp
	require.NoError(t, s.DB.Order("id DESC").Take(&op).Error)
	require.Equal(t, chaintq.ErrTypeInsufficientFunds, op.ErrorType)
	require.Equal(t, models.EmbassyNodeOpFailed, op.Status)
}

func TestNodeKeyAlarm(t *testing.T) {
	s, f := newNodeTest(t)
	ctx := context.Background()
	reason, err := s.CheckKey(ctx)
	require.NoError(t, err)
	require.Empty(t, reason, "unregistered node: nothing to compare")

	_, err = s.Register(ctx, "0xop", "Acme", "https://node.example.org", testOwnerSig)
	require.NoError(t, err)
	reason, err = s.CheckKey(ctx)
	require.NoError(t, err)
	require.Empty(t, reason)

	// Someone rotated the on-chain key with the wallet: we do not hold it.
	f.node.EncPubKey[0] ^= 0xff
	f.node.KeyVersion = 2
	reason, err = s.CheckKey(ctx)
	require.NoError(t, err)
	require.Equal(t, MismatchKey, reason)
	v := s.Status(ctx)
	require.True(t, v.KeyMismatch)
	require.Equal(t, MismatchKey, v.KeyMismatchReason)
	require.NotNil(t, v.KeyCheckedAt)
	require.Contains(t, strings.Join(v.Warnings, " "), "ALARM")

	// Unreadable chain: GET reports the last alarm verdict.
	s.Reader = nil
	v = s.Status(ctx)
	require.False(t, v.ChainReadable)
	require.True(t, v.KeyMismatch)
}

func TestNodeWrites_RefusedWithoutChain(t *testing.T) {
	s, _ := newNodeTest(t)
	s.Writer = nil
	_, err := s.Register(context.Background(), "0xop", "Acme", "https://node.example.org", testOwnerSig)
	require.Equal(t, "chain_writes_unavailable", nodeCode(t, err))
}

func TestNodeREST_AuthAndOperatorGating(t *testing.T) {
	gin.SetMode(gin.TestMode)
	s, f := newNodeTest(t)
	r := gin.New()
	RegisterNodeRoutes(r.Group("/api/v1"), &NodeHandler{Svc: s, IsAdmin: func(w string) bool { return w == "0xadmin" }}, middleware.InternalAuth())
	do := func(method, path, wallet, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		if wallet != "" {
			req.Header.Set("X-Wallet-Address", wallet)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	reg := `{"displayName":"Acme","blobEndpoint":"https://node.example.org","owner":"` + testOwnerSig.Owner +
		`","ownerDeadline":"` + testOwnerSig.Deadline + `","ownerSig":"` + testOwnerSig.Signature + `"}`

	require.Equal(t, http.StatusUnauthorized, do("GET", "/api/v1/embassy/node", "", "").Code)
	w := do("GET", "/api/v1/embassy/node", "0xuser", "")
	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), `"gas"`)
	require.Contains(t, w.Body.String(), `"keyMismatch":false`)

	for _, c := range []struct{ method, path, body string }{
		{"POST", "/api/v1/embassy/node/register", reg},
		{"PUT", "/api/v1/embassy/node", `{"displayName":"X"}`},
		{"POST", "/api/v1/embassy/node/rotate-key", `{"compromised":true}`},
		{"DELETE", "/api/v1/embassy/node", `{"confirm":"` + nodeSelf.Hex() + `"}`},
	} {
		require.Equal(t, http.StatusForbidden, do(c.method, c.path, "0xuser", c.body).Code, "%s %s", c.method, c.path)
		require.Equal(t, http.StatusUnauthorized, do(c.method, c.path, "", c.body).Code)
	}
	require.Empty(t, f.writes)

	w = do("POST", "/api/v1/embassy/node/register", "0xadmin", reg)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"registered":true`)
	w = do("POST", "/api/v1/embassy/node/register", "0xadmin", `{"displayName":"Acme","blobEndpoint":"http://x.org"}`)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Contains(t, w.Body.String(), `"code":"invalid_blob_endpoint"`)
	w = do("DELETE", "/api/v1/embassy/node", "0xadmin", "")
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Contains(t, w.Body.String(), "confirmation_required")
	w = do("POST", "/api/v1/embassy/node/rotate-key", "0xadmin", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
}

func TestNodeRegister_NeedsOwnerSignature(t *testing.T) {
	s, f := newNodeTest(t)
	for name, o := range map[string]OwnerSignature{
		"empty":       {},
		"is operator": {Owner: nodeSelf.Hex(), Deadline: "1", Signature: testOwnerSig.Signature},
		"deadline":    {Owner: testOwnerSig.Owner, Deadline: "soon", Signature: testOwnerSig.Signature},
		"short sig":   {Owner: testOwnerSig.Owner, Deadline: "1", Signature: "0x1234"},
	} {
		_, err := s.Register(context.Background(), "0xop", "Acme", "https://node.example.org", o)
		require.Error(t, err, name)
		require.Contains(t, []string{"owner_signature_required", "owner_is_operator"}, nodeCode(t, err), name)
	}
	require.Empty(t, f.writes, "nothing is sent without an owner signature")
}

func TestNodePrepareRegister_TypedData(t *testing.T) {
	s, f := newNodeTest(t)
	s.ChainID = big.NewInt(10143)
	s.Now = func() time.Time { return time.Unix(1_800_000_000, 0) }
	td, err := s.PrepareRegister(context.Background(), testOwnerSig.Owner)
	require.NoError(t, err)
	require.Equal(t, "EmbassyRegistry", td.Domain.Name)
	require.Equal(t, "2", td.Domain.Version)
	require.Equal(t, "10143", td.Domain.ChainID)
	require.Equal(t, f.RegistryAddress().Hex(), td.Domain.VerifyingContract)
	require.Equal(t, "RegisterNode", td.PrimaryType)
	require.Len(t, td.Types["RegisterNode"], 5)
	require.Equal(t, nodeSelf.Hex(), td.Message["node"])
	require.Equal(t, "3", td.Message["nonce"])
	require.Equal(t, "1800003600", td.Message["deadline"])
	require.Equal(t, uint32(1), td.KeyVersion)
	ver, pub, err := s.Keyring.Current()
	require.NoError(t, err)
	require.Equal(t, uint32(1), ver)
	require.Equal(t, pub.Hex(), td.Message["encPubKey"], "the prepared key is the one register will send")

	// Register reuses that key instead of generating another.
	_, err = s.Register(context.Background(), "0xop", "Acme", "https://node.example.org", testOwnerSig)
	require.NoError(t, err)
	require.Equal(t, pub.Hex(), f.writes[0].EncPubKey)
	require.Empty(t, f.writes[1:])

	_, err = s.PrepareRegister(context.Background(), nodeSelf.Hex())
	require.Equal(t, "owner_is_operator", nodeCode(t, err))
	_, err = s.PrepareRegister(context.Background(), "nope")
	require.Equal(t, "owner_signature_required", nodeCode(t, err))
}
