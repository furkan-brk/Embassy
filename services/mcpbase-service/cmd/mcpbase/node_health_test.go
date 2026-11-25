package main

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/mcpbase-service/gateway"
	chainpkg "github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/ethereum/go-ethereum/common"
)

// fakeRPC answers eth_blockNumber until down is set.
func fakeRPC(t *testing.T, down *atomic.Bool) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down.Load() {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		res := "0x10"
		if req.Method == "eth_chainId" {
			res = "0x7a69"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": res})
	}))
	t.Cleanup(srv.Close)
	return srv
}

type pushRec struct {
	mu     sync.Mutex
	states []string
}

func (p *pushRec) SendHealthPush(_ context.Context, comp string, _ gateway.HealthStatus, state string) {
	p.mu.Lock()
	p.states = append(p.states, comp+":"+state)
	p.mu.Unlock()
}

// F-GW-06: an RPC outage raises the alarm within 2 minutes (and not
// earlier), the push goes out once, and recovery needs 2 OK probes.
func TestRPCOutageAlarmWithinTwoMinutes(t *testing.T) {
	var down atomic.Bool
	srv := fakeRPC(t, &down)
	reader, err := chainpkg.NewEmbassyNodeReader(srv.URL, "")
	if err != nil {
		t.Fatal(err)
	}
	push := &pushRec{}
	audit := gateway.NewMemoryAuditRecorder()
	disabled := func(context.Context) gateway.HealthStatus { return gateway.HealthStatusDisabled }
	hm := gateway.NewHealthMonitor(gateway.HealthMonitorConfig{
		Probes: gateway.HealthProbes{DB: disabled, RPC: rpcProbe(reader), Peers: disabled, ChainWorker: disabled,
			ListenerLag: disabled, LLMDisabled: true},
		Audit: audit, Push: push,
	})
	now := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	hm.SetClock(func() time.Time { return now })
	ctx := context.Background()
	if rep := hm.ProbeOnce(ctx); len(rep.ActiveAlarms) != 0 {
		t.Fatalf("alarm while up: %+v", rep)
	}
	down.Store(true)
	for _, step := range []time.Duration{0, 30 * time.Second, time.Minute, 29 * time.Second} { // t+0 … t+1m59
		now = now.Add(step)
		if rep := hm.ProbeOnce(ctx); len(rep.ActiveAlarms) != 0 {
			t.Fatalf("alarm before 2 minutes (%s): %+v", now, rep.ActiveAlarms)
		}
	}
	now = now.Add(time.Second) // exactly 2 minutes after the first down probe
	rep := hm.ProbeOnce(ctx)
	if len(rep.ActiveAlarms) != 1 || rep.ActiveAlarms[0] != gateway.ComponentRPC {
		t.Fatalf("no RPC alarm after 2 minutes: %+v", rep)
	}
	if len(push.states) != 1 || push.states[0] != "rpc:firing" {
		t.Fatalf("push: %v", push.states)
	}
	now = now.Add(15 * time.Second)
	hm.ProbeOnce(ctx)
	if len(push.states) != 1 {
		t.Fatalf("alarm pushed twice: %v", push.states)
	}
	down.Store(false)
	for i := 0; i < 2; i++ {
		now = now.Add(15 * time.Second)
		rep = hm.ProbeOnce(ctx)
	}
	if len(rep.ActiveAlarms) != 0 || push.states[len(push.states)-1] != "rpc:resolved" {
		t.Fatalf("recovery: %+v %v", rep.ActiveAlarms, push.states)
	}
}

type fakeProber struct {
	head, bal, price int64
	err              error
}

func (f fakeProber) BlockNumber(context.Context) (uint64, error) { return uint64(f.head), f.err }
func (f fakeProber) Balance(context.Context, common.Address) (*big.Int, error) {
	return big.NewInt(f.bal), f.err
}
func (f fakeProber) GasPrice(context.Context) (*big.Int, error) { return big.NewInt(f.price), f.err }

func TestChainProbeThresholds(t *testing.T) {
	ctx := context.Background()
	w := func() (common.Address, bool) { return common.HexToAddress("0x1"), true }
	for _, c := range []struct {
		bal  int64
		want gateway.HealthStatus
	}{{30 * 300_000, gateway.HealthStatusOK}, {5 * 300_000, gateway.HealthStatusDegraded}, {100, gateway.HealthStatusDown}} {
		if got := walletProbe(fakeProber{bal: c.bal, price: 1}, w)(ctx); got != c.want {
			t.Errorf("wallet balance %d: %s, want %s", c.bal, got, c.want)
		}
	}
	if got := walletProbe(fakeProber{err: errors.New("x")}, w)(ctx); got != gateway.HealthStatusDown {
		t.Errorf("wallet rpc error: %s", got)
	}
	if got := walletProbe(fakeProber{}, func() (common.Address, bool) { return common.Address{}, false })(ctx); got != gateway.HealthStatusDisabled {
		t.Errorf("no wallet yet: %s", got)
	}
	cp := func(n uint64) func(context.Context) (uint64, bool) {
		return func(context.Context) (uint64, bool) { return n, true }
	}
	for _, c := range []struct {
		head int64
		next uint64
		want gateway.HealthStatus
	}{{100, 95, gateway.HealthStatusOK}, {200, 100, gateway.HealthStatusDegraded}, {2000, 100, gateway.HealthStatusDown}} {
		if got := listenerProbe(fakeProber{head: c.head}, cp(c.next))(ctx); got != c.want {
			t.Errorf("lag head %d next %d: %s, want %s", c.head, c.next, got, c.want)
		}
	}
	peers := func(context.Context) ([]embassyfed.PeerLink, error) {
		return []embassyfed.PeerLink{{TrustState: embassyfed.TrustTrusted, Endpoint: "a"}, {TrustState: embassyfed.TrustTrusted, Endpoint: "b"},
			{TrustState: embassyfed.TrustPending, Endpoint: "c"}}, nil
	}
	ping := func(bad ...string) func(context.Context, string) error {
		return func(_ context.Context, e string) error {
			for _, b := range bad {
				if e == b {
					return errors.New("down")
				}
			}
			return nil
		}
	}
	if got := peersProbe(peers, ping())(ctx); got != gateway.HealthStatusOK {
		t.Errorf("peers ok: %s", got)
	}
	if got := peersProbe(peers, ping("a"))(ctx); got != gateway.HealthStatusDegraded {
		t.Errorf("one peer down: %s", got)
	}
	if got := peersProbe(peers, ping("a", "b"))(ctx); got != gateway.HealthStatusDown {
		t.Errorf("all peers down: %s", got)
	}
}

// Live (Hardhat): the probes against a real RPC; the first Hardhat account
// is funded, a fresh address is not.
func TestHardhat_ChainProbes(t *testing.T) {
	rpcURL := os.Getenv("EMBASSY_HARDHAT_RPC")
	if rpcURL == "" {
		t.Skip("EMBASSY_HARDHAT_RPC not set")
	}
	ctx := context.Background()
	r, err := chainpkg.NewEmbassyNodeReader(rpcURL, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := rpcProbe(r)(ctx); got != gateway.HealthStatusOK {
		t.Fatalf("rpc: %s", got)
	}
	funded := func() (common.Address, bool) {
		return common.HexToAddress("0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266"), true
	}
	if got := walletProbe(r, funded)(ctx); got != gateway.HealthStatusOK {
		t.Fatalf("funded wallet: %s", got)
	}
	empty := func() (common.Address, bool) {
		return common.HexToAddress("0x000000000000000000000000000000000000dEaD"), true
	}
	if got := walletProbe(r, empty)(ctx); got != gateway.HealthStatusDown {
		t.Fatalf("empty wallet: %s", got)
	}
	dead, _ := chainpkg.NewEmbassyNodeReader("http://127.0.0.1:1", "")
	if got := rpcProbe(dead)(ctx); got != gateway.HealthStatusDown {
		t.Fatalf("unreachable rpc: %s", got)
	}
}
