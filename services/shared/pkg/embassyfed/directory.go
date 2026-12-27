// The list of registered nodes, read from the local copy of the Registry.

package embassyfed

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyports"
)

// Node directory (F-FED-11, FR-F1, UC-18). EmbassyRegistry has no listing
// call, so the directory is the finalized projection of its events
// (embassy_chain_nodes, chaintq Projector). It is as fresh as the chain
// listener: when the listener's checkpoint is older than DirectoryStale the
// list is still shown, marked stale with its age (UC-18 E1), and new remote
// jobs are refused until it catches up.

// DefaultDirectoryStale is how old the listener checkpoint may be before the
// directory counts as stale.
const DefaultDirectoryStale = 5 * time.Minute

// ErrDirectoryStale: the directory is older than the stale limit, so no new
// remote job is started (UC-18 E1).
var ErrDirectoryStale = fmt.Errorf("%w: node directory is stale (chain listener behind)", embassyports.ErrRPCUnavailable)

// DirectoryEntry is one active registry node as this node sees it.
type DirectoryEntry struct {
	embassyports.NodeDirectoryEntry
	KeyVersion  int  `json:"key_version"`
	Compromised bool `json:"compromised,omitempty"`
	// OutgoingLink: an active tool link from this node to that one (we may
	// call its tools); IncomingLink: the other direction. LinkActive is
	// OutgoingLink, the direction of use (FR-F1).
	OutgoingLink bool   `json:"outgoing_link"`
	IncomingLink bool   `json:"incoming_link"`
	TrustState   string `json:"trust_state,omitempty"` // pairing state, "" = never paired
	Self         bool   `json:"self,omitempty"`
}

// Directory is the listing with its freshness.
type Directory struct {
	Marketplace *DirectoryMarket `json:"marketplace,omitempty"`
	Nodes       []DirectoryEntry `json:"nodes"`
	Stale       bool             `json:"stale"`
	AgeSeconds  int64            `json:"age_seconds"` // since the listener last advanced; -1 = never
}

type chainNodeRow struct {
	NodeAddr     string `gorm:"column:node_addr"`
	EncPubKey    string `gorm:"column:enc_pub_key"`
	KeyVersion   int    `gorm:"column:key_version"`
	Compromised  bool   `gorm:"column:compromised"`
	BlobEndpoint string `gorm:"column:blob_endpoint"`
	DisplayName  string `gorm:"column:display_name"`
	Owner        string `gorm:"column:owner_addr"`
	Frozen       bool   `gorm:"column:frozen"`
}

func (s *Service) staleLimit() time.Duration {
	if s.cfg.DirectoryStale > 0 {
		return s.cfg.DirectoryStale
	}
	return DefaultDirectoryStale
}

// directoryAge is the time since the chain listener last advanced (-1 when
// it never has).
func (s *Service) directoryAge(ctx context.Context) time.Duration {
	var updated int64
	s.cfg.DB.WithContext(ctx).Raw(`SELECT COALESCE(MAX(updated_at), 0) FROM embassy_chain_checkpoint`).Scan(&updated)
	if updated <= 0 {
		return -1
	}
	return s.now().Sub(time.UnixMilli(updated))
}

// DirectoryFresh is nil when the directory may be used to start remote
// work, ErrDirectoryStale otherwise.
func (s *Service) DirectoryFresh(ctx context.Context) error {
	if age := s.directoryAge(ctx); age < 0 || age > s.staleLimit() {
		return ErrDirectoryStale
	}
	return nil
}

// ListDirectory returns the active, unfrozen registry nodes with the link
// and pairing marks, plus the directory's freshness.
func (s *Service) ListDirectory(ctx context.Context) (Directory, error) {
	d, err := s.nodeDirectory(ctx)
	if err == nil && s.cfg.Network != nil {
		view := s.cfg.Network.index(d, s.self(), s.now()).view
		d.Marketplace = &view
	}
	return d, err
}

func (s *Service) nodeDirectory(ctx context.Context) (Directory, error) {
	var rows []chainNodeRow
	err := s.cfg.DB.WithContext(ctx).Raw(`SELECT n.node_addr, n.enc_pub_key, n.key_version, n.compromised, n.blob_endpoint,
		n.display_name, COALESCE(o.owner_addr, '') AS owner_addr, COALESCE(o.frozen, FALSE) AS frozen
		FROM embassy_chain_nodes n LEFT JOIN embassy_chain_node_owners o ON o.node_addr = n.node_addr
		WHERE n.active = ? ORDER BY n.display_name, n.node_addr`, true).Scan(&rows).Error
	if err != nil {
		return Directory{}, err
	}
	self := s.self()
	out, in := map[string]bool{}, map[string]bool{}
	links, err := embassydb.NewLinks(s.cfg.DB).ActiveInvolving(ctx, self)
	if err != nil {
		return Directory{}, err
	}
	for _, l := range links {
		if addr(l.FromNode) == self {
			out[addr(l.ToNode)] = true
		} else {
			in[addr(l.FromNode)] = true
		}
	}
	peers, err := ListPeers(ctx, s.cfg.DB)
	if err != nil {
		return Directory{}, err
	}
	trust := map[string]string{}
	for _, p := range peers {
		trust[addr(p.PeerWallet)] = p.TrustState
	}
	d := Directory{Nodes: make([]DirectoryEntry, 0, len(rows))}
	for _, r := range rows {
		if r.Frozen || r.KeyVersion == 0 {
			continue
		}
		a := addr(r.NodeAddr)
		e := DirectoryEntry{NodeDirectoryEntry: embassyports.NodeDirectoryEntry{
			Node: embassyports.NodeRecord{Node: a, Owner: r.Owner, EncPubKey: r.EncPubKey, BlobEndpoint: r.BlobEndpoint,
				DisplayName: r.DisplayName},
			LinkActive: out[a], Paired: trust[a] == TrustTrusted},
			KeyVersion: r.KeyVersion, Compromised: r.Compromised, OutgoingLink: out[a], IncomingLink: in[a],
			TrustState: trust[a], Self: a == self}
		d.Nodes = append(d.Nodes, e)
	}
	age := s.directoryAge(ctx)
	if age < 0 {
		d.AgeSeconds, d.Stale = -1, true
	} else {
		d.AgeSeconds, d.Stale = int64(age/time.Second), age > s.staleLimit()
	}
	return d, nil
}

// DirectoryNode returns one active directory entry (ErrNotRegistered when
// the node is not an active, unfrozen registry node).
func (s *Service) DirectoryNode(ctx context.Context, wallet string) (DirectoryEntry, error) {
	d, err := s.ListDirectory(ctx)
	if err != nil {
		return DirectoryEntry{}, err
	}
	for _, e := range d.Nodes {
		if strings.EqualFold(e.Node.Node, wallet) {
			return e, nil
		}
	}
	return DirectoryEntry{}, ErrNotRegistered
}
