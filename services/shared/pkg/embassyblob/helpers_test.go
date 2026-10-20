package embassyblob

import (
	"context"
	"crypto/ecdsa"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/netguard"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

var (
	testChainID = big.NewInt(10143)
	testJobs    = common.HexToAddress("0x9bB3a9D4b4E0AF3dCdC5a2a0e7b1Dd29C0DE1b05")
	testDomain  = Domain{ChainID: testChainID, Jobs: testJobs}
)

// testNode is one federation node: wallet, X25519 key, blob store, server.
type testNode struct {
	wallet  *ecdsa.PrivateKey
	addr    common.Address
	encPriv embassycrypto.PrivateKey
	encPub  embassycrypto.PublicKey
	keyVer  uint32
	obj     *MemObjectStore
	store   *Store
	jobs    *fakeJobs
	server  *httptest.Server
	hits    atomic.Int64
	handler *Handler
}

func newNode(t *testing.T) *testNode {
	t.Helper()
	w, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	ep, _ := embassycrypto.GenerateKey(nil)
	pub, _ := ep.Public()
	n := &testNode{wallet: w, addr: crypto.PubkeyToAddress(w.PublicKey), encPriv: ep, encPub: pub, keyVer: 1,
		obj: NewMemObjectStore(), jobs: newFakeJobs()}
	n.store, err = New(n.obj, NewMemCatalog(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	n.handler, err = NewHandler(HandlerConfig{Store: n.store, Jobs: n.jobs, Domain: testDomain, Self: n.addr})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/embassy/v1/blobs/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.hits.Add(1)
		n.handler.ServeHTTP(w, r)
	}))
	n.server = httptest.NewTLSServer(mux)
	t.Cleanup(n.server.Close)
	return n
}

func (n *testNode) endpoint() string { return n.server.URL + "/embassy" }

// fetcher returns a Fetcher signing as n, trusting the test TLS cert and
// allow-listing loopback (netguard blocks it by default).
func (n *testNode) fetcher(server *httptest.Server) *Fetcher {
	return &Fetcher{
		Guard:  netguard.New([]string{"127.0.0.0/8", "::1/128"}),
		Client: server.Client(),
		Signer: NewKeySigner(n.wallet),
		Domain: testDomain,
	}
}

type fakeJobs struct {
	mu   sync.Mutex
	jobs map[string]JobInfo
}

func newFakeJobs() *fakeJobs { return &fakeJobs{jobs: map[string]JobInfo{}} }

func (f *fakeJobs) set(id *big.Int, j JobInfo) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.jobs[id.String()] = j
}

func (f *fakeJobs) update(id *big.Int, fn func(*JobInfo)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	j := f.jobs[id.String()]
	fn(&j)
	f.jobs[id.String()] = j
}

func (f *fakeJobs) LookupJob(_ context.Context, id *big.Int) (JobInfo, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	j, ok := f.jobs[id.String()]
	return j, ok, nil
}

// sentJob has a seals a payload to b and registers the resulting job (as the
// listener would after a finalized JobCreated).
type sentJob struct {
	id    *big.Int
	ref   OnChainRef
	event *chain.JobCreatedEvent
}

func sendPayload(t *testing.T, a, b *testNode, nonce uint64, plaintext []byte) sentJob {
	t.Helper()
	ref, err := a.store.SealPayload(context.Background(), PayloadParams{
		ChainID: testChainID, Jobs: testJobs, From: a.addr, To: b.addr, RecipientPub: b.encPub, ToKeyVersion: b.keyVer,
	}, plaintext)
	if err != nil {
		t.Fatal(err)
	}
	id := chain.ComputeJobID(testChainID, testJobs, a.addr, nonce)
	if err := a.store.BindJob(context.Background(), ref.BlobID, id); err != nil {
		t.Fatal(err)
	}
	info := JobInfo{From: a.addr, To: b.addr, State: chain.JobStateOpen, PayloadBlobID: ref.BlobID}
	a.jobs.set(id, info)
	b.jobs.set(id, info)
	ev := &chain.JobCreatedEvent{JobID: id, From: a.addr, To: b.addr, LinkVersion: 1, ToKeyVersion: b.keyVer,
		PayloadHash: ref.Hash, PayloadBlobID: ref.BlobID, PayloadSize: ref.Size}
	return sentJob{id: id, ref: ref, event: ev}
}

func signedRequest(t *testing.T, endpoint string, signer *ecdsa.PrivateKey, jobID *big.Int, blobID [32]byte, kind Kind, ts int64) *http.Request {
	t.Helper()
	u, err := BlobURL(endpoint, blobID, jobID)
	if err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest(http.MethodGet, u, nil)
	sig, err := SignBlobFetch(context.Background(), NewKeySigner(signer), testDomain, jobID, blobID, kind, uint64(ts))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set(HeaderTs, strconv.FormatInt(ts, 10))
	req.Header.Set(HeaderSig, sig)
	return req
}

func now() int64 { return time.Now().Unix() }
