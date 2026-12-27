// Looks up partner nodes on the Registry, with a cache.

package embassyjobs

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/ethereum/go-ethereum/common"
)

// PeerReader is the one registry read the directory needs
// (*chain.EmbassyNodeReader, or NodeService.Reader).
type PeerReader interface {
	Node(ctx context.Context, node common.Address) (chain.EmbassyNode, error)
}

// PeerInfo is a node as EmbassyRegistry holds it — what a person needs to
// recognise a peer before linking to it. The encryption key is deliberately
// left out: nothing in the UI needs it.
type PeerInfo struct {
	Address        string `json:"address"`
	DisplayName    string `json:"display_name"`
	BlobEndpoint   string `json:"blob_endpoint"`
	KeyVersion     uint32 `json:"key_version"`
	Active         bool   `json:"active"`
	KeyCompromised bool   `json:"key_compromised"`
}

var (
	// ErrPeerNotRegistered: the address has never been registered.
	ErrPeerNotRegistered = errors.New("embassyjobs: peer is not registered")
	// ErrPeerLookupUnavailable: no registry reader, or the RPC read failed.
	ErrPeerLookupUnavailable = errors.New("embassyjobs: registry lookup unavailable")
)

const (
	peerCacheTTL      = 2 * time.Minute  // a registry record changes rarely
	peerFailureTTL    = 30 * time.Second // do not hammer a failing RPC
	peerReadTimeout   = 4 * time.Second
	peerNamesTimeout  = 2 * time.Second // budget for decorating one list
	peerCacheMax      = 1024            // addresses are caller-chosen: bound the map
	peerNamesParallel = 8               // concurrent registry reads per decorated list
)

// PeerDirectory looks peers up in the registry by address, with a short cache.
// It is a lookup, not a listing: the registry has no enumeration and the
// chain's eth_getLogs range cap makes indexing every node a separate piece of
// work. Safe for concurrent use.
type PeerDirectory struct {
	Reader PeerReader // nil = lookups report ErrPeerLookupUnavailable
	Now    func() time.Time

	mu    sync.Mutex
	cache map[common.Address]peerEntry
}

type peerEntry struct {
	info PeerInfo
	err  error // ErrPeerNotRegistered or ErrPeerLookupUnavailable; nil = found
	exp  time.Time
}

func (d *PeerDirectory) now() time.Time {
	if d.Now != nil {
		return d.Now()
	}
	return time.Now()
}

// Lookup returns the registry record of addr. ErrPeerNotRegistered when the
// address never registered; ErrPeerLookupUnavailable when it cannot be read
// (the failure is cached briefly).
func (d *PeerDirectory) Lookup(ctx context.Context, addr string) (PeerInfo, error) {
	if !common.IsHexAddress(addr) {
		return PeerInfo{}, ErrBadRequest
	}
	a := common.HexToAddress(addr)
	if e, ok := d.cached(a); ok {
		return e.info, e.err
	}
	if d == nil || d.Reader == nil {
		return PeerInfo{}, ErrPeerLookupUnavailable
	}
	rctx, cancel := context.WithTimeout(ctx, peerReadTimeout)
	defer cancel()
	n, err := d.Reader.Node(rctx, a)
	e := peerEntry{}
	switch {
	case err != nil:
		e.err, e.exp = ErrPeerLookupUnavailable, d.now().Add(peerFailureTTL)
	case n.UpdatedAt == 0 && !n.Active:
		e.err, e.exp = ErrPeerNotRegistered, d.now().Add(peerCacheTTL)
	default:
		e.info = PeerInfo{
			Address: a.Hex(), DisplayName: n.DisplayName, BlobEndpoint: n.BlobEndpoint,
			KeyVersion: n.KeyVersion, Active: n.Active, KeyCompromised: n.KeyCompromised,
		}
		e.exp = d.now().Add(peerCacheTTL)
	}
	d.store(a, e)
	return e.info, e.err
}

func (d *PeerDirectory) cached(a common.Address) (peerEntry, bool) {
	if d == nil {
		return peerEntry{}, false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	e, ok := d.cache[a]
	if !ok || !d.now().Before(e.exp) {
		return peerEntry{}, false
	}
	return e, true
}

func (d *PeerDirectory) store(a common.Address, e peerEntry) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.cache == nil || len(d.cache) >= peerCacheMax {
		d.cache = make(map[common.Address]peerEntry, 64)
	}
	d.cache[a] = e
}

// Names resolves the display names of addrs for decorating a list. It is
// best-effort and bounded: unknown, unregistered or unreadable peers are
// simply absent from the result, and the whole call gives up after
// peerNamesTimeout so a slow RPC never stalls the list it decorates.
func (d *PeerDirectory) Names(ctx context.Context, addrs []string) map[string]string {
	out := map[string]string{}
	if d == nil || d.Reader == nil || len(addrs) == 0 {
		return out
	}
	seen := map[string]bool{}
	var uniq []string
	for _, a := range addrs {
		k := strings.ToLower(a)
		if common.IsHexAddress(a) && !seen[k] {
			seen[k] = true
			uniq = append(uniq, a)
		}
	}
	ctx, cancel := context.WithTimeout(ctx, peerNamesTimeout)
	defer cancel()
	var (
		mu  sync.Mutex
		wg  sync.WaitGroup
		sem = make(chan struct{}, peerNamesParallel)
	)
	for _, a := range uniq {
		wg.Add(1)
		go func(a string) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}
			if info, err := d.Lookup(ctx, a); err == nil && info.DisplayName != "" {
				mu.Lock()
				out[strings.ToLower(a)] = info.DisplayName
				mu.Unlock()
			}
		}(a)
	}
	wg.Wait()
	return out
}
