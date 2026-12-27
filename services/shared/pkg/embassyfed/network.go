// Signed offline catalogue that limits which organisations, nodes and
// workspaces this node works with.

package embassyfed

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/ethereum/go-ethereum/common"
)

// NetworkPolicy is pinned by the Node operator. The issuer signs a public
// catalogue offline. The issuer and the private signing key are never called
// on the path of a request. Replacing the local file revokes removed grants.
type NetworkPolicy struct {
	PublicKey   ed25519.PublicKey
	CatalogPath string
	Domain      string
	Workspace   string
}

// NetworkCatalog lists the organisations of a private network.
type NetworkCatalog struct {
	Version       int                   `json:"version"`
	Domain        string                `json:"domain"`
	IssuedAt      int64                 `json:"issued_at"`
	ExpiresAt     int64                 `json:"expires_at"`
	Organizations []NetworkOrganization `json:"organizations"`
}

// SignedNetworkCatalog is a catalogue with its issuer's signature.
type SignedNetworkCatalog struct {
	Catalog   NetworkCatalog `json:"catalog"`
	Signature []byte         `json:"signature"`
}

// NetworkOrganization is one organisation and its nodes.
type NetworkOrganization struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	ExpiresAt int64         `json:"expires_at"`
	Nodes     []NetworkNode `json:"nodes"`
}

// NetworkNode is one node, its owner and its workspaces.
type NetworkNode struct {
	Address    string           `json:"address"`
	Owner      string           `json:"owner"`
	Workspaces []string         `json:"workspaces"`
	Listings   []NetworkListing `json:"listings"`
}

// NetworkListing is a service an organisation offers to the network.
type NetworkListing struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Workspace    string `json:"workspace"`
	TemplateHash string `json:"template_hash"`
}

// NetworkBinding is inside the signed agreement terms. A private invitation
// cannot be substituted for a listing on an existing agreement.
type NetworkBinding struct {
	Mode               string `json:"mode"`
	RequesterWorkspace string `json:"requester_workspace"`
	ProviderWorkspace  string `json:"provider_workspace"`
	RequesterOrg       string `json:"requester_org,omitempty"`
	ProviderOrg        string `json:"provider_org,omitempty"`
	ListingID          string `json:"listing_id,omitempty"`
	Invitation         string `json:"invitation,omitempty"`
}

// DirectoryMarket omits the other organization's workspace membership list.
// Only the opaque reference of a published service is public.
type DirectoryMarket struct {
	Status   string          `json:"status"`
	Profiles []MarketProfile `json:"profiles"`
}

// MarketProfile is an organisation as other members see it.
type MarketProfile struct {
	Organization string          `json:"organization"`
	Name         string          `json:"name"`
	Services     []MarketService `json:"services"`
}

// MarketService is an offered service and the node behind it.
type MarketService struct {
	Node string `json:"node"`
	NetworkListing
}

var (
	networkRef = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,95}$`)
	errCatalog = errors.New("invalid network catalogue")
)

// NewNetworkPolicy returns the policy, or nil when no network is configured.
func NewNetworkPolicy(pub, file, domain, workspace string) (*NetworkPolicy, error) {
	if pub == "" && file == "" && workspace == "" {
		return nil, nil
	}
	key, err := base64.StdEncoding.DecodeString(pub)
	if err != nil || len(key) != ed25519.PublicKeySize || file == "" || domain == "" || !networkRef.MatchString(workspace) {
		return nil, errors.New("network requires a pinned public key, catalogue path, registry domain and workspace")
	}
	return &NetworkPolicy{PublicKey: key, CatalogPath: file, Domain: domain, Workspace: workspace}, nil
}

func catalogDigest(c NetworkCatalog) ([32]byte, error) {
	return canon.Hash(map[string]any{"purpose": "agent-tale.network-catalog.v1", "catalog": c})
}

// SignNetworkCatalog is for the offline issuer. Node configuration requires
// only the public key. Timestamps are Unix seconds with an exclusive end.
func SignNetworkCatalog(c NetworkCatalog, key ed25519.PrivateKey) (SignedNetworkCatalog, error) {
	if len(key) != ed25519.PrivateKeySize || !c.valid() {
		return SignedNetworkCatalog{}, errCatalog
	}
	h, err := catalogDigest(c)
	if err != nil {
		return SignedNetworkCatalog{}, err
	}
	return SignedNetworkCatalog{Catalog: c, Signature: ed25519.Sign(key, h[:])}, nil
}

func (c NetworkCatalog) valid() bool {
	if c.Version != 1 || c.Domain == "" || c.IssuedAt <= 0 || c.ExpiresAt <= c.IssuedAt {
		return false
	}
	orgs, nodes, listings := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, o := range c.Organizations {
		if !networkRef.MatchString(o.ID) || orgs[o.ID] || strings.TrimSpace(o.Name) == "" || o.ExpiresAt <= 0 {
			return false
		}
		orgs[o.ID] = true
		for _, n := range o.Nodes {
			if !common.IsHexAddress(n.Address) || !common.IsHexAddress(n.Owner) || common.HexToAddress(n.Address) == (common.Address{}) || common.HexToAddress(n.Owner) == (common.Address{}) || nodes[addr(n.Address)] {
				return false
			}
			nodes[addr(n.Address)] = true
			scopes := map[string]bool{}
			for _, w := range n.Workspaces {
				if !networkRef.MatchString(w) || scopes[w] {
					return false
				}
				scopes[w] = true
			}
			for _, l := range n.Listings {
				if !scopes[l.Workspace] || !networkRef.MatchString(l.ID) || listings[l.ID] || strings.TrimSpace(l.Name) == "" {
					return false
				}
				if _, err := h32(l.TemplateHash); err != nil {
					return false
				}
				listings[l.ID] = true
			}
		}
	}
	return true
}

func (p *NetworkPolicy) load(now time.Time) (NetworkCatalog, error) {
	var empty NetworkCatalog
	file, err := os.Open(p.CatalogPath)
	if err != nil {
		return empty, errCatalog
	}
	defer file.Close()
	const limit = 4 << 20
	b, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || len(b) > limit {
		return empty, errCatalog
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	var signed SignedNetworkCatalog
	if d.Decode(&signed) != nil || d.Decode(&struct{}{}) != io.EOF {
		return empty, errCatalog
	}
	c := signed.Catalog
	h, err := catalogDigest(c)
	if err != nil || len(p.PublicKey) != ed25519.PublicKeySize || !ed25519.Verify(p.PublicKey, h[:], signed.Signature) || !c.valid() || c.Domain != p.Domain || c.IssuedAt > now.Unix() || c.ExpiresAt <= now.Unix() {
		return empty, errCatalog
	}
	return c, nil
}

type marketIndex struct {
	active   map[string]DirectoryEntry
	verified map[string]NetworkNode
	org      map[string]string
	view     DirectoryMarket
}

func (p *NetworkPolicy) index(d Directory, self string, now time.Time) marketIndex {
	idx := marketIndex{active: map[string]DirectoryEntry{}, verified: map[string]NetworkNode{}, org: map[string]string{}, view: DirectoryMarket{Status: "unavailable", Profiles: []MarketProfile{}}}
	if d.Stale {
		return idx
	}
	for _, e := range d.Nodes {
		if !e.Compromised && e.KeyVersion > 0 {
			idx.active[addr(e.Node.Node)] = e
		}
	}
	if _, ok := idx.active[self]; !ok {
		return idx
	}
	cat, err := p.load(now)
	if err != nil {
		return idx
	}
	idx.view.Status = "available"
	for _, o := range cat.Organizations {
		if o.ExpiresAt <= now.Unix() {
			continue
		}
		profile := MarketProfile{Organization: o.ID, Name: o.Name, Services: []MarketService{}}
		for _, n := range o.Nodes {
			a := addr(n.Address)
			e, ok := idx.active[a]
			if !ok || !strings.EqualFold(e.Node.Owner, n.Owner) {
				continue
			}
			idx.verified[a] = n
			idx.org[a] = o.ID
			for _, l := range n.Listings {
				if a == self && l.Workspace != p.Workspace {
					continue
				}
				profile.Services = append(profile.Services, MarketService{Node: a, NetworkListing: l})
			}
		}
		if len(profile.Services) > 0 {
			idx.view.Profiles = append(idx.view.Profiles, profile)
		}
	}
	return idx
}

func (s *Service) checkNetwork(ctx context.Context, t canon.Terms, now time.Time) error {
	raw, has := t.Conditions["network"]
	if !has && s.cfg.Network == nil {
		return nil
	} // deployments predating Network Marketplace
	fail := func() error {
		return fmt.Errorf("%w: network participation or service binding unavailable", ErrBadState)
	}
	if !has || s.cfg.Network == nil {
		return fail()
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return fail()
	}
	var ref NetworkBinding
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if dec.Decode(&ref) != nil || !networkRef.MatchString(ref.RequesterWorkspace) || !networkRef.MatchString(ref.ProviderWorkspace) {
		return fail()
	}
	req, pro := addr(t.RequesterNode), addr(t.ProviderNode)
	self, p := s.self(), s.cfg.Network
	if req == pro || !((self == req && p.Workspace == ref.RequesterWorkspace) || (self == pro && p.Workspace == ref.ProviderWorkspace)) {
		return fail()
	}
	d, err := s.nodeDirectory(ctx)
	if err != nil {
		return err
	}
	if d.Stale {
		return ErrDirectoryStale
	}
	idx := p.index(d, self, now)
	if _, ok := idx.active[req]; !ok {
		return fail()
	}
	if _, ok := idx.active[pro]; !ok {
		return fail()
	}
	peer := req
	if peer == self {
		peer = pro
	}
	if !idx.active[peer].Paired {
		return ErrPeerUntrusted
	}
	switch ref.Mode {
	case "private":
		if !networkRef.MatchString(ref.Invitation) || ref.ListingID != "" || ref.RequesterOrg != "" || ref.ProviderOrg != "" {
			return fail()
		}
		return nil
	case "marketplace":
		if ref.Invitation != "" || ref.RequesterOrg == "" || ref.ProviderOrg == "" || idx.org[req] != ref.RequesterOrg || idx.org[pro] != ref.ProviderOrg {
			return fail()
		}
		allowed := false
		for _, ws := range idx.verified[req].Workspaces {
			if ws == ref.RequesterWorkspace {
				allowed = true
			}
		}
		if !allowed {
			return fail()
		}
		for _, l := range idx.verified[pro].Listings {
			if l.ID == ref.ListingID && l.Workspace == ref.ProviderWorkspace && strings.EqualFold(strings.TrimPrefix(l.TemplateHash, "0x"), strings.TrimPrefix(t.TemplateHash, "0x")) {
				return nil
			}
		}
	}
	return fail()
}

func (s *Service) checkRowNetwork(ctx context.Context, r *agreementRow, now time.Time) error {
	var t canon.Terms
	if json.Unmarshal([]byte(r.Terms), &t) != nil {
		return ErrBadState
	}
	if _, ok := t.Conditions["network"]; !ok && s.cfg.Network == nil {
		return nil
	}
	h, err := canon.TermsHash(t)
	if err != nil || hexNo0x(h) != r.TermsHash || addr(t.RequesterNode) != addr(r.RequesterWallet) || addr(t.ProviderNode) != addr(r.ProviderWallet) || strings.TrimPrefix(t.TemplateHash, "0x") != r.TemplateHash || strings.TrimPrefix(t.AgreementID, "0x") != r.AgreementID {
		return ErrBadState
	}
	return s.checkNetwork(ctx, t, now)
}
