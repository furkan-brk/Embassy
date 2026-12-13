package main

import (
	"context"
	"strings"
	"testing"

	"github.com/agenttale/mcpbase-service/gateway"
)

func TestOfficerProposalStoreLifecycleAndPersistence(t *testing.T) {
	dir := t.TempDir()
	const officer = "0x3303Ef23F8b37b187eF69156bDD33F9013C089E6"
	const admin = "0xaaaa000000000000000000000000000000000001"
	const owner = "0xbbbb000000000000000000000000000000000002"

	store := newOfficerProposalStore()
	store.attachDir(dir)

	// 1. Admin proposes adding an Officer -> awaiting_owner_sig persisted to disk.
	store.recordProposed(officer, true, admin)
	list := store.reconcileAndList(map[string]bool{})
	if len(list) != 1 || list[0].Status != officerProposalAwaitingOwnerSig || !list[0].Active || list[0].ProposedBy != admin {
		t.Fatalf("after recordProposed = %+v", list)
	}

	// 2. Restart reloads the pending proposal from STATE_DIR/node/officer_proposals.json.
	reloaded := newOfficerProposalStore()
	reloaded.attachDir(dir)
	list = reloaded.reconcileAndList(map[string]bool{})
	if len(list) != 1 || !strings.EqualFold(list[0].Officer, officer) || list[0].Status != officerProposalAwaitingOwnerSig {
		t.Fatalf("after reload = %+v", list)
	}

	// 3. Owner signs SetOfficer -> transitions to pending_chain with txHash,
	//    and cancel() refuses to delete an already-broadcast transaction.
	reloaded.markSubmitted(officer, true, owner, "0xtxhash1")
	if reloaded.cancel(officer) {
		t.Fatal("cancel() must refuse an already-submitted pending_chain transaction")
	}
	list = reloaded.reconcileAndList(map[string]bool{})
	if len(list) != 1 || list[0].Status != officerProposalPendingChain || list[0].TxHash != "0xtxhash1" {
		t.Fatalf("after markSubmitted = %+v", list)
	}

	// 4. Finalized OfficerSet with active=false does NOT prune an active=true submission.
	list = reloaded.reconcileAndList(map[string]bool{strings.ToLower(officer): false})
	if len(list) != 1 {
		t.Fatalf("mismatched finalized state should keep pending_chain, got %+v", list)
	}

	// 5. Finalized OfficerSet with active=true reconciles and prunes pending_chain.
	list = reloaded.reconcileAndList(map[string]bool{strings.ToLower(officer): true})
	if len(list) != 0 {
		t.Fatalf("finalized active=true should prune pending_chain, got %+v", list)
	}
}

func TestDashboardNodePortCancelOfficerProposalAuditsAndClears(t *testing.T) {
	node, err := newNodeAPI()
	if err != nil {
		t.Fatal(err)
	}
	const officer = "0x3303Ef23F8b37b187eF69156bDD33F9013C089E6"
	const admin = "0xaaaa000000000000000000000000000000000001"
	node.proposals.recordProposed(officer, true, admin)

	port := &dashboardNodePort{node: node}
	res, err := port.UpdateOfficers(context.Background(), admin, map[string]any{
		"officer":        officer,
		"active":         true,
		"cancelProposal": true,
	})
	if err != nil {
		t.Fatalf("cancel proposal error: %v", err)
	}
	if res["status"] != "cancelled" {
		t.Fatalf("cancel response = %+v, want status=cancelled", res)
	}
	if got := node.proposals.reconcileAndList(map[string]bool{}); len(got) != 0 {
		t.Fatalf("pending after cancel = %+v, want empty", got)
	}

	// Audit event OFFICER_PROPOSAL_CANCELLED recorded.
	foundAudit := false
	for _, ev := range node.audit.Events() {
		if ev.EventType == gateway.AuditEventOfficerProposalCancelled &&
			ev.PayloadRefs["officer"] == strings.ToLower(officer) {
			foundAudit = true
			break
		}
	}
	if !foundAudit {
		t.Fatalf("missing %s audit event in %+v", gateway.AuditEventOfficerProposalCancelled, node.audit.Events())
	}

	// Second cancel returns NOT_FOUND.
	if _, err := port.UpdateOfficers(context.Background(), admin, map[string]any{
		"officer":        officer,
		"cancelProposal": true,
	}); err == nil {
		t.Fatal("expected error cancelling non-existent proposal")
	}
}
