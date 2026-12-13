package embassyports

import (
	"reflect"
	"slices"
	"testing"
)

// sddMethods is SDD Section 4 (docs/mimari/embassy/kaynak/SDD_Embassy_v3.pdf,
// Tables 13–35): every interface and exactly its methods. A change here is
// a change to the SDD and needs the README "SDD'den sapmalar" table updated
// in the same PR.
var sddMethods = map[string][]string{
	// 4.1 — HTTP APIs: the endpoints are DashboardEndpoints / PeerEndpoints.
	"IDashboardAPI": {"Handler"},
	"ISSEStream":    {"StreamEvents"},
	// 4.2
	"IMCPAdminService": {"ClassifyTool", "DiscoverServices", "ImportOpenAPISpec", "ListTools", "TestTool"},
	"IMCPToolCaller":   {"CallTool", "ListAllowedTools"},
	// 4.3
	"IAgreement": {"CreateTemplate", "DecideAgreement", "ListAgreements", "ProposeAgreement", "WithdrawOrCancel"},
	"IFederation": {"ConfirmPairing", "DecideToolLink", "DispatchJob", "GrantTools", "ListDirectory",
		"PairPeer", "ProposeToolLink", "RevokeLink", "RevokePeer"},
	"IAgreementState":    {"CheckDeliveryAllowed", "CheckRunAllowed", "GetAgreement"},
	"IToolScopeVerifier": {"IsToolInScope"},
	"IPeerAPI":           {"HandlePeerMessage"},
	// 4.4
	"IRunTrigger":     {"BindAgent", "GetRunStatus", "TriggerAssignment"},
	"IDraftValidator": {"CanonicalHash", "ValidateDraft"},
	"ILoreIngestion":  {"ChunkVerifiedReport", "RemoveReportFromLore"},
	// 4.5
	"IApprovalQueue":   {"EnqueueDraft", "GetPendingDrafts", "SubmitApprovalDecision", "VoidExpired"},
	"IOutboxService":   {"ListEnvelopes", "RetryEnvelope"},
	"IInboundEnvelope": {"HandleInboundEnvelope"},
	// 4.6
	"IChainRegistry": {"GetAgreement", "GetNode", "RegisterNode", "SubmitCancellation", "SubmitDecision",
		"SubmitLinkOrJob", "SubmitProposal", "UpdateNode"},
	"IChainAnchorService": {"AnchorReport", "ConfirmReceipt", "DisputeReport", "GetAnchoredHash", "SubmitAgreement", "TaskStatus"},
	"IChainCheckpoints":   {"Advance", "LastFinalized"},
	"IFinalizedEvents":    {"GetCheckpoint", "Subscribe"},
	// 4.7
	"IAuditLog":     {"AppendAuditEntry", "ExportSigned", "QueryEntries", "Subscribe", "VerifyAuditIntegrity"},
	"IRepository":   {"WithTx"},
	"IKeyringVault": {"RotateKeys", "SharedSecret", "Sign", "SignTransaction", "UnsealNodeKey"},
}

// internal are the subsystem-internal interfaces kept here on purpose (not
// in SDD Section 4).
var internal = []string{"IRepairPrompt", "IFileStore", "IBlobStore"}

var ifaces = map[string]reflect.Type{
	"IDashboardAPI":       reflect.TypeOf((*IDashboardAPI)(nil)).Elem(),
	"ISSEStream":          reflect.TypeOf((*ISSEStream)(nil)).Elem(),
	"IMCPAdminService":    reflect.TypeOf((*IMCPAdminService)(nil)).Elem(),
	"IMCPToolCaller":      reflect.TypeOf((*IMCPToolCaller)(nil)).Elem(),
	"IAgreement":          reflect.TypeOf((*IAgreement)(nil)).Elem(),
	"IFederation":         reflect.TypeOf((*IFederation)(nil)).Elem(),
	"IAgreementState":     reflect.TypeOf((*IAgreementState)(nil)).Elem(),
	"IToolScopeVerifier":  reflect.TypeOf((*IToolScopeVerifier)(nil)).Elem(),
	"IPeerAPI":            reflect.TypeOf((*IPeerAPI)(nil)).Elem(),
	"IRunTrigger":         reflect.TypeOf((*IRunTrigger)(nil)).Elem(),
	"IDraftValidator":     reflect.TypeOf((*IDraftValidator)(nil)).Elem(),
	"ILoreIngestion":      reflect.TypeOf((*ILoreIngestion)(nil)).Elem(),
	"IApprovalQueue":      reflect.TypeOf((*IApprovalQueue)(nil)).Elem(),
	"IOutboxService":      reflect.TypeOf((*IOutboxService)(nil)).Elem(),
	"IInboundEnvelope":    reflect.TypeOf((*IInboundEnvelope)(nil)).Elem(),
	"IChainRegistry":      reflect.TypeOf((*IChainRegistry)(nil)).Elem(),
	"IChainAnchorService": reflect.TypeOf((*IChainAnchorService)(nil)).Elem(),
	"IChainCheckpoints":   reflect.TypeOf((*IChainCheckpoints)(nil)).Elem(),
	"IFinalizedEvents":    reflect.TypeOf((*IFinalizedEvents)(nil)).Elem(),
	"IAuditLog":           reflect.TypeOf((*IAuditLog)(nil)).Elem(),
	"IRepository":         reflect.TypeOf((*IRepository)(nil)).Elem(),
	"IKeyringVault":       reflect.TypeOf((*IKeyringVault)(nil)).Elem(),
}

func TestPortsMatchSDDSection4(t *testing.T) {
	if len(sddMethods) != 22 || len(ifaces) != 22 {
		t.Fatalf("SDD Table 13 has 22 interfaces; sdd=%d ifaces=%d", len(sddMethods), len(ifaces))
	}
	for name, want := range sddMethods {
		typ, ok := ifaces[name]
		if !ok {
			t.Errorf("%s: no Go interface", name)
			continue
		}
		var got []string
		for i := 0; i < typ.NumMethod(); i++ {
			got = append(got, typ.Method(i).Name)
		}
		w := slices.Clone(want)
		slices.Sort(w)
		if !slices.Equal(got, w) {
			t.Errorf("%s methods = %v, SDD = %v", name, got, w)
		}
	}
	for _, n := range internal {
		if _, ok := sddMethods[n]; ok {
			t.Errorf("%s is listed as both SDD and internal", n)
		}
	}
}

func TestHTTPEndpointsMatchSDD(t *testing.T) {
	if len(DashboardEndpoints) != 8 {
		t.Errorf("SDD Table 14 lists 8 dashboard endpoints, got %d", len(DashboardEndpoints))
	}
	if len(PeerEndpoints) != 6 {
		t.Errorf("SDD Table 22 lists 6 peer endpoints, got %d", len(PeerEndpoints))
	}
}
