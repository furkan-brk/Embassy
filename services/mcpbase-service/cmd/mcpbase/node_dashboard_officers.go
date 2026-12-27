// Officer changes an Admin proposed and the Owner has not signed yet.

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Officer proposal lifecycle statuses (F-UI-20, ADR-K02):
// Admin proposes -> awaiting_owner_sig -> Owner signs SetOfficer ->
// pending_chain -> finalized OfficerSet clears pending entry.
const (
	officerProposalAwaitingOwnerSig = "awaiting_owner_sig"
	officerProposalPendingChain     = "pending_chain"
)

type officerProposal struct {
	Officer    string `json:"officer"`
	Active     bool   `json:"active"`
	Status     string `json:"status"`
	ProposedBy string `json:"proposedBy,omitempty"`
	ProposedAt int64  `json:"proposedAt"`
	TxHash     string `json:"txHash,omitempty"`
}

// officerProposalStore tracks Admin-proposed and Owner-signed Officer changes
// until the finalized OfficerSet block catches up (F-UI-20).
type officerProposalStore struct {
	mu       sync.Mutex
	filePath string
	items    map[string]officerProposal // lowercase officer address -> latest pending change
}

func newOfficerProposalStore() *officerProposalStore {
	return &officerProposalStore{
		items: make(map[string]officerProposal),
	}
}

// attachDir binds the store to <stateDir>/node/officer_proposals.json and loads
// any previously saved pending proposals.
func (s *officerProposalStore) attachDir(stateDir string) {
	if s == nil || strings.TrimSpace(stateDir) == "" {
		return
	}
	path := filepath.Join(stateDir, "node", "officer_proposals.json")
	s.mu.Lock()
	defer s.mu.Unlock()
	s.filePath = path
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var list []officerProposal
	if err := json.Unmarshal(raw, &list); err != nil {
		return
	}
	for _, p := range list {
		key := strings.ToLower(strings.TrimSpace(p.Officer))
		if key == "" {
			continue
		}
		if p.Status != officerProposalAwaitingOwnerSig && p.Status != officerProposalPendingChain {
			continue
		}
		s.items[key] = p
	}
}

func (s *officerProposalStore) recordProposed(officer string, active bool, actor string) {
	if s == nil {
		return
	}
	key := strings.ToLower(strings.TrimSpace(officer))
	if key == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if cur, ok := s.items[key]; ok && cur.Status == officerProposalPendingChain && cur.Active == active {
		return
	}
	s.items[key] = officerProposal{
		Officer:    officer,
		Active:     active,
		Status:     officerProposalAwaitingOwnerSig,
		ProposedBy: actor,
		ProposedAt: time.Now().UTC().UnixMilli(),
	}
	s.persistLocked()
}

func (s *officerProposalStore) markSubmitted(officer string, active bool, actor, txHash string) {
	if s == nil {
		return
	}
	key := strings.ToLower(strings.TrimSpace(officer))
	if key == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	prev := s.items[key]
	proposedBy := prev.ProposedBy
	if proposedBy == "" {
		proposedBy = actor
	}
	proposedAt := prev.ProposedAt
	if proposedAt == 0 {
		proposedAt = time.Now().UTC().UnixMilli()
	}
	s.items[key] = officerProposal{
		Officer:    officer,
		Active:     active,
		Status:     officerProposalPendingChain,
		ProposedBy: proposedBy,
		ProposedAt: proposedAt,
		TxHash:     txHash,
	}
	s.persistLocked()
}

// cancel removes an unsigned awaiting_owner_sig proposal. Already-submitted
// on-chain transactions cannot be cancelled here and return false.
func (s *officerProposalStore) cancel(officer string) bool {
	if s == nil {
		return false
	}
	key := strings.ToLower(strings.TrimSpace(officer))
	s.mu.Lock()
	defer s.mu.Unlock()
	cur, ok := s.items[key]
	if !ok || cur.Status != officerProposalAwaitingOwnerSig {
		return false
	}
	delete(s.items, key)
	s.persistLocked()
	return true
}

// reconcileAndList prunes any pending_chain entry whose target active state is
// already reflected in the finalized OfficerSet table, then returns the
// remaining pending entries in deterministic order.
func (s *officerProposalStore) reconcileAndList(finalized map[string]bool) []officerProposal {
	if s == nil {
		return []officerProposal{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	changed := false
	for k, p := range s.items {
		if p.Status == officerProposalPendingChain {
			if finActive, exists := finalized[k]; exists && finActive == p.Active {
				delete(s.items, k)
				changed = true
			}
		}
	}
	if changed {
		s.persistLocked()
	}
	out := make([]officerProposal, 0, len(s.items))
	for _, p := range s.items {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ProposedAt != out[j].ProposedAt {
			return out[i].ProposedAt > out[j].ProposedAt
		}
		return strings.ToLower(out[i].Officer) < strings.ToLower(out[j].Officer)
	})
	return out
}

func (s *officerProposalStore) persistLocked() {
	if s.filePath == "" {
		return
	}
	list := make([]officerProposal, 0, len(s.items))
	for _, p := range s.items {
		list = append(list, p)
	}
	sort.Slice(list, func(i, j int) bool {
		return strings.ToLower(list[i].Officer) < strings.ToLower(list[j].Officer)
	})
	raw, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(s.filePath), 0o700); err != nil {
		return
	}
	tmp := s.filePath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return
	}
	_ = os.Rename(tmp, s.filePath)
}
