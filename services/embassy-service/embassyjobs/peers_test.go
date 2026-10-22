package embassyjobs

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/middleware"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// fakePeerRegistry answers Node() from a map and counts reads.
type fakePeerRegistry struct {
	mu    sync.Mutex
	nodes map[common.Address]chain.EmbassyNode
	fail  bool
	delay time.Duration
	reads int
}

func (f *fakePeerRegistry) Node(ctx context.Context, a common.Address) (chain.EmbassyNode, error) {
	f.mu.Lock()
	f.reads++
	nodes, fail, delay := f.nodes, f.fail, f.delay
	f.mu.Unlock()
	if delay > 0 {
		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return chain.EmbassyNode{}, ctx.Err()
		}
	}
	if fail {
		return chain.EmbassyNode{}, errors.New("rpc down")
	}
	return nodes[a], nil
}

func (f *fakePeerRegistry) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.reads
}

func registered(name string) chain.EmbassyNode {
	return chain.EmbassyNode{Active: true, UpdatedAt: 1, KeyVersion: 3, DisplayName: name, BlobEndpoint: "https://" + name + ".example"}
}

func TestPeerDirectory_LookupCachesAndClassifies(t *testing.T) {
	reg := &fakePeerRegistry{nodes: map[common.Address]chain.EmbassyNode{peerB: registered("acme")}}
	now := time.Unix(1_000, 0)
	d := &PeerDirectory{Reader: reg, Now: func() time.Time { return now }}

	info, err := d.Lookup(context.Background(), peerB.Hex())
	require.NoError(t, err)
	require.Equal(t, "acme", info.DisplayName)
	require.Equal(t, uint32(3), info.KeyVersion)
	require.Equal(t, peerB.Hex(), info.Address)

	_, err = d.Lookup(context.Background(), strings.ToLower(peerB.Hex()))
	require.NoError(t, err)
	require.Equal(t, 1, reg.count(), "second lookup (any case) is served from the cache")

	now = now.Add(peerCacheTTL + time.Second)
	_, err = d.Lookup(context.Background(), peerB.Hex())
	require.NoError(t, err)
	require.Equal(t, 2, reg.count(), "expired entries are read again")

	_, err = d.Lookup(context.Background(), selfA.Hex())
	require.ErrorIs(t, err, ErrPeerNotRegistered, "a zero record is 'never registered'")

	_, err = d.Lookup(context.Background(), "not-an-address")
	require.ErrorIs(t, err, ErrBadRequest)
}

func TestPeerDirectory_FailuresAreCachedBrieflyAndRetried(t *testing.T) {
	reg := &fakePeerRegistry{fail: true}
	now := time.Unix(1_000, 0)
	d := &PeerDirectory{Reader: reg, Now: func() time.Time { return now }}

	_, err := d.Lookup(context.Background(), peerB.Hex())
	require.ErrorIs(t, err, ErrPeerLookupUnavailable)
	_, err = d.Lookup(context.Background(), peerB.Hex())
	require.ErrorIs(t, err, ErrPeerLookupUnavailable)
	require.Equal(t, 1, reg.count(), "a failing RPC is not hammered")

	reg.mu.Lock()
	reg.fail, reg.nodes = false, map[common.Address]chain.EmbassyNode{peerB: registered("acme")}
	reg.mu.Unlock()
	now = now.Add(peerFailureTTL + time.Second)
	info, err := d.Lookup(context.Background(), peerB.Hex())
	require.NoError(t, err, "recovers once the short failure window passes")
	require.Equal(t, "acme", info.DisplayName)
}

func TestPeerDirectory_NilAndUnconfiguredAreSafe(t *testing.T) {
	var nilDir *PeerDirectory
	require.Empty(t, nilDir.Names(context.Background(), []string{peerB.Hex()}))

	d := &PeerDirectory{} // no reader (MONAD_RPC_URL unset)
	_, err := d.Lookup(context.Background(), peerB.Hex())
	require.ErrorIs(t, err, ErrPeerLookupUnavailable)
	require.Empty(t, d.Names(context.Background(), []string{peerB.Hex()}))
}

func TestPeerDirectory_NamesIsBestEffortAndBounded(t *testing.T) {
	reg := &fakePeerRegistry{nodes: map[common.Address]chain.EmbassyNode{peerB: registered("acme")}}
	d := &PeerDirectory{Reader: reg}

	names := d.Names(context.Background(), []string{peerB.Hex(), strings.ToLower(peerB.Hex()), selfA.Hex(), "junk"})
	require.Equal(t, map[string]string{strings.ToLower(peerB.Hex()): "acme"}, names,
		"registered peers are named, unregistered and junk are simply absent")
	require.Equal(t, 2, reg.count(), "duplicates collapse to one read; junk is never read")

	slow := &PeerDirectory{Reader: &fakePeerRegistry{
		nodes: map[common.Address]chain.EmbassyNode{peerB: registered("acme")}, delay: 10 * time.Second}}
	start := time.Now()
	require.Empty(t, slow.Names(context.Background(), []string{peerB.Hex()}))
	require.Less(t, time.Since(start), peerNamesTimeout+time.Second, "a slow RPC cannot stall the list it decorates")
}

func TestHTTP_PeerLookupIsOperatorOnlyAndMapsErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	reg := &fakePeerRegistry{nodes: map[common.Address]chain.EmbassyNode{peerB: registered("acme")}}
	svc, _, _ := newSvc(t)
	r := gin.New()
	RegisterRoutes(r.Group("/api/v1"), &Handler{Svc: svc, IsAdmin: func(w string) bool { return w == "0xadmin" },
		Peers: &PeerDirectory{Reader: reg}}, middleware.InternalAuth())

	get := func(wallet, addr string) (int, map[string]any) {
		w := do(r, http.MethodGet, "/api/v1/embassy/peers/"+addr, wallet, "")
		var body map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		return w.Code, body
	}

	code, _ := get(alice, peerB.Hex())
	require.Equal(t, http.StatusForbidden, code, "an ordinary wallet cannot make the node read the chain")
	require.Zero(t, reg.count())

	code, body := get("0xadmin", peerB.Hex())
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "acme", body["display_name"])
	require.Equal(t, "https://acme.example", body["blob_endpoint"])
	require.NotContains(t, body, "enc_pub_key", "the encryption key is not exposed")

	code, body = get("0xadmin", selfA.Hex())
	require.Equal(t, http.StatusNotFound, code)
	require.Equal(t, "peer_not_registered", body["code"])

	code, body = get("0xadmin", "0xnope")
	require.Equal(t, http.StatusBadRequest, code)
	require.Equal(t, "bad_request", body["code"])

	reg.mu.Lock()
	reg.fail = true
	reg.mu.Unlock()
	code, body = get("0xadmin", common.HexToAddress("0x00000000000000000000000000000000000000c3").Hex())
	require.Equal(t, http.StatusServiceUnavailable, code)
	require.Equal(t, "registry_unavailable", body["code"])
}

func TestJobsList_NamesThePeerWhenTheRegistryKnowsIt(t *testing.T) {
	svc, db, _ := newSvc(t)
	svc.Peers = &PeerDirectory{Reader: &fakePeerRegistry{nodes: map[common.Address]chain.EmbassyNode{peerB: registered("acme")}}}
	require.NoError(t, db.Create(&models.EmbassyJob{Direction: models.EmbassyJobOut, Peer: peerB.Hex(),
		State: models.EmbassyJobOpen, RequesterWallet: alice}).Error)

	page, err := svc.ListViewsPage(context.Background(), alice, "out", "", false, 0, 10)
	require.NoError(t, err)
	require.Len(t, page.Jobs, 1)
	require.Equal(t, "acme", page.Jobs[0].PeerName)

	v, err := svc.Get(context.Background(), alice, page.Jobs[0].ID, false)
	require.NoError(t, err)
	require.Equal(t, "acme", v.PeerName)

	// No directory (or an unreadable registry) leaves the name out; the
	// address is still there.
	svc.Peers = nil
	page, err = svc.ListViewsPage(context.Background(), alice, "out", "", false, 0, 10)
	require.NoError(t, err)
	require.Empty(t, page.Jobs[0].PeerName)
	require.Equal(t, peerB.Hex(), page.Jobs[0].Peer)
}
