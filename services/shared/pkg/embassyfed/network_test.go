package embassyfed

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
)

func TestNetworkSignedScopeAndExpiry(t *testing.T) {
	ctx := context.Background()
	a, b, _, clock := newPair(t)
	pairNodes(t, a, b)
	reqAddr, proAddr := addr(a.key.addr.Hex()), addr(b.key.addr.Hex())
	second := "0x00000000000000000000000000000000000000f3"
	for _, n := range []*node{a, b} {
		for _, wallet := range []string{reqAddr, proAddr, second} {
			seedNode(t, n, wallet, wallet, 1, true)
			if err := n.db.Exec(`INSERT INTO embassy_chain_node_owners (node_addr,owner_addr,frozen,block_number,log_index) VALUES (?,?,FALSE,1,0)`, wallet, wallet).Error; err != nil {
				t.Fatal(err)
			}
		}
		if err := n.db.Exec(`INSERT INTO embassy_chain_checkpoint (chain_id,last_finalized_block,updated_at) VALUES (1,11,?)`, clock.now().UnixMilli()).Error; err != nil {
			t.Fatal(err)
		}
	}
	def, example := wmsTemplate()
	tpl, err := a.svc.CreateTemplate(ctx, "officer", def, example)
	if err != nil {
		t.Fatal(err)
	}
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "signed.json")
	from := clock.now().Unix()
	catalog := NetworkCatalog{Version: 1, Domain: "test-registry", IssuedAt: from, ExpiresAt: from + 300,
		Organizations: []NetworkOrganization{
			{ID: "buyer", Name: "Buyer", ExpiresAt: from + 120, Nodes: []NetworkNode{{Address: reqAddr, Owner: reqAddr, Workspaces: []string{"w1"}}}},
			{ID: "provider", Name: "Logistics", ExpiresAt: from + 60, Nodes: []NetworkNode{
				{Address: proAddr, Owner: proAddr, Workspaces: []string{"w2"}, Listings: []NetworkListing{{ID: "shipment", Name: "Shipping", Workspace: "w2", TemplateHash: tpl.TemplateHash}}},
				{Address: second, Owner: second, Workspaces: []string{"w3"}, Listings: []NetworkListing{{ID: "capacity", Name: "Capacity", Workspace: "w3", TemplateHash: tpl.TemplateHash}}},
			}},
		}}
	save := func(data SignedNetworkCatalog) {
		raw, err := json.Marshal(data)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	signed, err := SignNetworkCatalog(catalog, priv)
	if err != nil {
		t.Fatal(err)
	}
	save(signed)
	for n, ws := range map[*node]string{a: "w1", b: "w2"} {
		n.svc.cfg.Network, err = NewNetworkPolicy(base64.StdEncoding.EncodeToString(pub), path, "test-registry", ws)
		if err != nil {
			t.Fatal(err)
		}
	}
	view := func() *DirectoryMarket {
		d, err := a.svc.ListDirectory(ctx)
		if err != nil || d.Marketplace == nil {
			t.Fatalf("directory %v %v", d, err)
		}
		return d.Marketplace
	}
	if v := view(); len(v.Profiles) != 1 || len(v.Profiles[0].Services) != 2 {
		t.Fatalf("multiple nodes must share a profile: %+v", v)
	}
	ref := NetworkBinding{Mode: "marketplace", RequesterOrg: "buyer", ProviderOrg: "provider", RequesterWorkspace: "w1", ProviderWorkspace: "w2", ListingID: "shipment"}
	req := DraftRequest{Provider: proAddr, TemplateHash: tpl.TemplateHash, ValidUntil: from + 1000, MaxRuns: 3, Conditions: Conditions{Network: &ref, HumanApproval: true, NoPII: true, LocalLLMOnly: true, MaxBytes: 4096}}
	deny := func() {
		if _, err := a.svc.DraftAgreement(ctx, req); !errors.Is(err, ErrBadState) {
			t.Fatalf("invalid draft accepted or wrong error: %v", err)
		}
	}
	// Browsing requires an active Node, not a certificate. An unverified buyer
	// cannot sign a marketplace transaction.
	noBuyer := catalog
	noBuyer.Organizations = noBuyer.Organizations[1:]
	limited, err := SignNetworkCatalog(noBuyer, priv)
	if err != nil {
		t.Fatal(err)
	}
	save(limited)
	if len(view().Profiles) != 1 {
		t.Fatal("active buyer could not browse")
	}
	deny()
	save(signed)
	ref.ListingID = "capacity"
	deny()
	ref.ListingID = "shipment"
	ref.RequesterWorkspace = "other"
	deny()
	ref.RequesterWorkspace = "w1"
	req.Conditions.Network = nil
	deny()
	req.Conditions.Network = &ref
	draft, err := a.svc.DraftAgreement(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	req.AgreementID, req.Deadline = draft.AgreementID, draft.Deadline
	if _, err := a.svc.Propose(ctx, "off-a", req, a.signDigestHex(t, draft.Digest)); err != nil {
		t.Fatal(err)
	}
	pump(t, a, b)
	if err := b.svc.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	digest, deadline, err := b.svc.DecisionDigest(ctx, draft.AgreementID, "accept", draft.Deadline)
	if err != nil {
		t.Fatal(err)
	}
	decision := DecisionRequest{Decision: "accept", Deadline: deadline, OfficerSig: b.signDigestHex(t, digest)}
	b.svc.cfg.Network.Workspace = "w3"
	if _, err := b.svc.Decide(ctx, "off-b", draft.AgreementID, decision); !errors.Is(err, ErrBadState) {
		t.Fatalf("wrong workspace: %v", err)
	}
	b.svc.cfg.Network.Workspace = "w2"
	if _, err := b.svc.Decide(ctx, "off-b", draft.AgreementID, decision); err != nil {
		t.Fatal(err)
	}
	for _, n := range []*node{a, b} {
		if err := n.svc.Reconcile(ctx); err != nil {
			t.Fatal(err)
		}
		if err := n.svc.CheckRunAllowed(ctx, draft.AgreementID, clock.now()); err != nil {
			t.Fatal(err)
		}
	}
	// A modified local catalogue cannot authorize a new execution.
	signed.Signature[0] ^= 1
	save(signed)
	if v := view(); v.Status != "unavailable" || len(v.Profiles) != 0 {
		t.Fatal("tamper accepted")
	}
	if err := a.svc.CheckRunAllowed(ctx, draft.AgreementID, clock.now()); !errors.Is(err, embassyports.ErrAgreementNotActive) {
		t.Fatalf("tamper: %v", err)
	}
	signed.Signature[0] ^= 1
	save(signed)
	clock.add(time.Minute)
	if len(view().Profiles) != 0 {
		t.Fatal("expired listings visible")
	}
	for _, n := range []*node{a, b} {
		if err := n.svc.CheckRunAllowed(ctx, draft.AgreementID, clock.now()); !errors.Is(err, embassyports.ErrAgreementNotActive) {
			t.Fatalf("expired issuer grant: %v", err)
		}
		if err := n.svc.CheckDeliveryAllowed(ctx, draft.AgreementID, clock.now()); err != nil {
			t.Fatalf("settlement blocked: %v", err)
		}
	}
	req.AgreementID = ""
	ref.Mode = "private"
	deny()
	ref = NetworkBinding{Mode: "private", RequesterWorkspace: "w1", ProviderWorkspace: "w2", Invitation: "explicit-invite"}
	private, err := a.svc.DraftAgreement(ctx, req)
	if err != nil || private.TermsHash == draft.TermsHash {
		t.Fatalf("separate private agreement: %v", err)
	}
	if err := a.db.Exec("UPDATE embassy_chain_nodes SET compromised = TRUE WHERE node_addr = ?", proAddr).Error; err != nil {
		t.Fatal(err)
	}
	deny()
}

func TestNetworkPolicyPartialConfiguration(t *testing.T) {
	if p, err := NewNetworkPolicy("", "", "domain", ""); err != nil || p != nil {
		t.Fatal("unexpected legacy change")
	}
	if _, err := NewNetworkPolicy("", "catalog", "domain", "local"); err == nil {
		t.Fatal("partial configuration accepted")
	}
}
