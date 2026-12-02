package embassyfed

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
)

func seedNode(t *testing.T, n *node, wallet, name string, keyVersion int, active bool) {
	t.Helper()
	if err := n.db.Exec(`INSERT INTO embassy_chain_nodes (node_addr, enc_pub_key, key_version, blob_endpoint, display_name, active,
		block_number, log_index) VALUES (?, 'aa', ?, 'https://blob.example', ?, ?, 1, 0)`,
		addr(wallet), keyVersion, name, active).Error; err != nil {
		t.Fatal(err)
	}
}

func TestDirectory_MarksStaleAndBlocksJobs(t *testing.T) {
	ctx := context.Background()
	a, b, _, clk := newPair(t)
	seedNode(t, a, a.key.addr.Hex(), "A", 1, true)
	seedNode(t, a, b.key.addr.Hex(), "B", 1, true)
	seedNode(t, a, "0x00000000000000000000000000000000000000c1", "Gone", 1, false)

	// The listener has never advanced: stale, and remote jobs are refused.
	d, err := a.svc.ListDirectory(ctx)
	if err != nil || !d.Stale || d.AgeSeconds != -1 || len(d.Nodes) != 2 {
		t.Fatalf("before any checkpoint: %+v %v", d, err)
	}
	if err := a.svc.DirectoryFresh(ctx); !errors.Is(err, embassyports.ErrRPCUnavailable) {
		t.Fatalf("fresh with no checkpoint: %v", err)
	}
	// Advanced a minute ago: fresh.
	if err := a.db.Exec(`INSERT INTO embassy_chain_checkpoint (chain_id, last_finalized_block, updated_at) VALUES (1, 10, ?)`,
		clk.now().Add(-time.Minute).UnixMilli()).Error; err != nil {
		t.Fatal(err)
	}
	if d, _ = a.svc.ListDirectory(ctx); d.Stale || d.AgeSeconds != 60 {
		t.Fatalf("fresh directory: stale=%v age=%d", d.Stale, d.AgeSeconds)
	}
	if err := a.svc.DirectoryFresh(ctx); err != nil {
		t.Fatal(err)
	}
	// The listener stops: after the limit the same list is shown as stale.
	clk.add(DefaultDirectoryStale)
	if d, _ = a.svc.ListDirectory(ctx); !d.Stale || len(d.Nodes) != 2 {
		t.Fatalf("stale directory: %+v", d)
	}
	if err := a.svc.DirectoryFresh(ctx); !errors.Is(err, ErrDirectoryStale) {
		t.Fatalf("stale directory allowed jobs: %v", err)
	}
}

func TestDirectory_MarksLinkDirectionAndPairing(t *testing.T) {
	ctx := context.Background()
	a, b, _, _ := newPair(t)
	pairNodes(t, a, b)
	c := "0x00000000000000000000000000000000000000c2"
	frozen := "0x00000000000000000000000000000000000000c3"
	for _, w := range []string{a.key.addr.Hex(), b.key.addr.Hex(), c, frozen} {
		seedNode(t, a, w, w[:6], 1, true)
	}
	if err := a.db.Exec(`INSERT INTO embassy_chain_node_owners (node_addr, owner_addr, frozen, block_number, log_index)
		VALUES (?, '0x0', TRUE, 1, 0)`, addr(frozen)).Error; err != nil {
		t.Fatal(err)
	}
	self := addr(a.key.addr.Hex())
	for _, l := range [][2]string{{self, addr(b.key.addr.Hex())}, {addr(c), self}} {
		if err := a.db.Exec(`INSERT INTO embassy_links (from_node, to_node, state, pending, version) VALUES (?, ?, 'active', '', 1)`,
			l[0], l[1]).Error; err != nil {
			t.Fatal(err)
		}
	}
	d, err := a.svc.ListDirectory(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]DirectoryEntry{}
	for _, e := range d.Nodes {
		got[e.Node.Node] = e
	}
	if _, ok := got[addr(frozen)]; ok || len(d.Nodes) != 3 {
		t.Fatalf("frozen node listed: %+v", d.Nodes)
	}
	be := got[addr(b.key.addr.Hex())]
	if !be.OutgoingLink || be.IncomingLink || !be.LinkActive || !be.Paired || be.TrustState != TrustTrusted {
		t.Fatalf("B entry: %+v", be)
	}
	if ce := got[addr(c)]; ce.OutgoingLink || !ce.IncomingLink || ce.LinkActive || ce.Paired {
		t.Fatalf("C entry: %+v", ce)
	}
	if !got[self].Self {
		t.Fatalf("self not marked: %+v", got[self])
	}
}
