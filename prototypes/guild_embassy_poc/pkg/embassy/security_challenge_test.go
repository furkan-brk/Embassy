package embassy_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/embassy"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/guild"
	"github.com/agenttale/prototypes/guild_embassy_poc/pkg/models"
)

// mockTrackingTool records execution details and counts.
type mockTrackingTool struct {
	name        string
	execCount   int64
	lastCaller  string
	lastPayload map[string]any
	output      map[string]any
	mu          sync.Mutex
}

func newMockTrackingTool(name string, output map[string]any) *mockTrackingTool {
	return &mockTrackingTool{
		name:   name,
		output: output,
	}
}

func (m *mockTrackingTool) Name() string        { return m.name }
func (m *mockTrackingTool) Description() string { return "Tracking mock tool for security challenges" }
func (m *mockTrackingTool) Execute(ctx context.Context, callerID string, input map[string]any) (map[string]any, error) {
	atomic.AddInt64(&m.execCount, 1)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastCaller = callerID
	m.lastPayload = input
	return m.output, nil
}

func (m *mockTrackingTool) GetCount() int64 {
	return atomic.LoadInt64(&m.execCount)
}

// ----------------------------------------------------------------------------
// CHALLENGE SUITE 1: DataSanitizer DLP Robustness
// ----------------------------------------------------------------------------

func TestChallenge1_DataSanitizer_DeeplyNestedSecrets(t *testing.T) {
	sanitizer := embassy.NewDefaultDataSanitizer()

	rawSecretVal := "SUPER_SECRET_TOKEN_VALUE_999"
	rawTaxID := "TAX-ID-PRIVATE-888"
	rawBudget := 125000000

	// Construct 10 levels of nesting
	payload := map[string]any{
		"lvl1": map[string]any{
			"lvl2": map[string]any{
				"lvl3": map[string]any{
					"lvl4": map[string]any{
						"lvl5": map[string]any{
							"lvl6": map[string]any{
								"lvl7": map[string]any{
									"lvl8": map[string]any{
										"lvl9": map[string]any{
											"lvl10": map[string]any{
												"Auth_Token":             rawSecretVal,
												"Internal_Secret":        "classified_formula_x",
												"company_private_tax_id": rawTaxID,
												"internal_budget_limit":  rawBudget,
												"private_key_pem":        "-----BEGIN RSA PRIVATE KEY-----",
											},
											"public_field": "safe_data",
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	sanitized := sanitizer.SanitizeOutbound(payload)

	// String representation must not contain any sensitive values
	serialized := fmt.Sprintf("%v", sanitized)
	for _, forbidden := range []string{rawSecretVal, rawTaxID, "classified_formula_x", "-----BEGIN RSA PRIVATE KEY-----"} {
		if strings.Contains(serialized, forbidden) {
			t.Fatalf("LEAK DETECTED: Serialized payload contains forbidden secret %q: %s", forbidden, serialized)
		}
	}

	// Verify deep keys are [REDACTED]
	cur := sanitized
	for i := 1; i <= 9; i++ {
		lvlKey := fmt.Sprintf("lvl%d", i)
		next, ok := cur[lvlKey].(map[string]any)
		if !ok {
			t.Fatalf("Failed navigating to %s, got type %T", lvlKey, cur[lvlKey])
		}
		cur = next
	}

	lvl10, ok := cur["lvl10"].(map[string]any)
	if !ok {
		t.Fatalf("Failed navigating to lvl10, got type %T", cur["lvl10"])
	}

	if lvl10["Auth_Token"] != embassy.DefaultRedactionMask {
		t.Errorf("Expected Auth_Token to be redacted, got %v", lvl10["Auth_Token"])
	}
	if lvl10["Internal_Secret"] != embassy.DefaultRedactionMask {
		t.Errorf("Expected Internal_Secret to be redacted, got %v", lvl10["Internal_Secret"])
	}
	if lvl10["company_private_tax_id"] != embassy.DefaultRedactionMask {
		t.Errorf("Expected company_private_tax_id to be redacted, got %v", lvl10["company_private_tax_id"])
	}
	if lvl10["internal_budget_limit"] != embassy.DefaultRedactionMask {
		t.Errorf("Expected internal_budget_limit to be redacted, got %v", lvl10["internal_budget_limit"])
	}
	if lvl10["private_key_pem"] != embassy.DefaultRedactionMask {
		t.Errorf("Expected private_key_pem to be redacted, got %v", lvl10["private_key_pem"])
	}
	if cur["public_field"] != "safe_data" {
		t.Errorf("Expected public_field to remain untouched, got %v", cur["public_field"])
	}
}

func TestChallenge1_DataSanitizer_MixedCaseAndWhitespaceKeys(t *testing.T) {
	sanitizer := embassy.NewDefaultDataSanitizer()

	testKeys := []struct {
		key   string
		value any
	}{
		{"Auth_Token", "secret-token-1"},
		{"  Auth_Token  ", "secret-token-2"},
		{"aUtH_tOkEn", "secret-token-3"},
		{"AUTH_TOKEN", "secret-token-4"},
		{"\tInternal_Secret\n", "secret-internal-1"},
		{"iNtErNaL_sEcReT", "secret-internal-2"},
		{"INTERNAL_SECRET", "secret-internal-3"},
		{"Company_Private_Tax_Id", "tax-111"},
		{"COMPANY_PRIVATE_TAX_ID", "tax-222"},
		{"Internal_Budget_Limit", 500000},
		{"INTERNAL_BUDGET_LIMIT", 999999},
		{"  pRiVaTe_KeY  ", "privkey-123"},
		{"PRIVATE_DOCUMENT", "classified-doc"},
		{"SECRET_BACKDOOR", "backdoor-key"},
		{"API_KEY", "ak_live_mixed_case"},
		{"passWORD", "p@ssw0rd123"},
		{"tckn", "12345678901"},
		{"SSN", "000-11-2222"},
		{"Credit_Card", "4111-2222-3333-4444"},
	}

	for _, tc := range testKeys {
		t.Run("Key_"+strings.TrimSpace(tc.key), func(t *testing.T) {
			if !sanitizer.IsSensitiveKey(tc.key) {
				t.Fatalf("IsSensitiveKey failed to identify sensitive key: %q", tc.key)
			}

			payload := map[string]any{
				tc.key: tc.value,
			}
			sanitized := sanitizer.SanitizeOutbound(payload)

			if sanitized[tc.key] != embassy.DefaultRedactionMask {
				t.Fatalf("Expected key %q to be redacted to %s, got %v", tc.key, embassy.DefaultRedactionMask, sanitized[tc.key])
			}
			if strings.Contains(fmt.Sprintf("%v", sanitized), fmt.Sprintf("%v", tc.value)) {
				t.Fatalf("LEAK: Plaintext value of %q leaked into sanitized payload: %v", tc.key, sanitized)
			}
		})
	}
}

func TestChallenge1_DataSanitizer_ArraysAndSlicesOfSensitiveTokens(t *testing.T) {
	sanitizer := embassy.NewDefaultDataSanitizer()

	// 1. Slice of map[string]any
	sliceOfMaps := []any{
		map[string]any{"Auth_Token": "tok-1", "user": "alice"},
		map[string]any{"Internal_Secret": "sec-2", "user": "bob"},
		map[string]any{"safe": "value", "private_note": "priv-3"},
	}

	// 2. Slices within slices
	nestedSlices := []any{
		[]any{
			[]any{
				map[string]any{
					"Auth_Token":      "tok-deep",
					"Internal_Secret": "sec-deep",
				},
			},
		},
	}

	// 3. Sensitive key whose value is a slice of strings
	arrayUnderSensitiveKey := []string{"token_alpha", "token_beta", "token_gamma"}

	payload := map[string]any{
		"agent_list":     sliceOfMaps,
		"deep_hierarchy": nestedSlices,
		"auth_tokens":    arrayUnderSensitiveKey,
		"secret_keys":    []string{"k1", "k2"},
	}

	sanitized := sanitizer.SanitizeOutbound(payload)
	serialized := fmt.Sprintf("%v", sanitized)

	forbiddenTokens := []string{
		"tok-1", "sec-2", "priv-3", "tok-deep", "sec-deep",
		"token_alpha", "token_beta", "token_gamma", "k1", "k2",
	}

	for _, tok := range forbiddenTokens {
		if strings.Contains(serialized, tok) {
			t.Fatalf("LEAK IN SLICE: Found token %q in sanitized output: %s", tok, serialized)
		}
	}

	// Verify auth_tokens and secret_keys keys themselves are redacted
	if sanitized["auth_tokens"] != embassy.DefaultRedactionMask {
		t.Errorf("Expected auth_tokens array key to be redacted, got %v", sanitized["auth_tokens"])
	}
	if sanitized["secret_keys"] != embassy.DefaultRedactionMask {
		t.Errorf("Expected secret_keys array key to be redacted, got %v", sanitized["secret_keys"])
	}
}

func TestChallenge1_DataSanitizer_StripModeAdversarial(t *testing.T) {
	sanitizer := embassy.NewDataSanitizer(embassy.WithStripMode(true))

	payload := map[string]any{
		"Auth_Token":      "strip-tok",
		"Internal_Secret": "strip-sec",
		"public_identity": "pk-123",
		"nested": map[string]any{
			"company_private_tax_id": "strip-tax",
			"valid_data":             "keep-me",
		},
	}

	stripped := sanitizer.SanitizeOutbound(payload)

	if _, exists := stripped["Auth_Token"]; exists {
		t.Errorf("Expected Auth_Token to be completely stripped, but key still exists")
	}
	if _, exists := stripped["Internal_Secret"]; exists {
		t.Errorf("Expected Internal_Secret to be completely stripped, but key still exists")
	}
	if stripped["public_identity"] != "pk-123" {
		t.Errorf("Expected public_identity to be preserved, got %v", stripped["public_identity"])
	}

	nested, ok := stripped["nested"].(map[string]any)
	if !ok {
		t.Fatalf("nested is not a map: %T", stripped["nested"])
	}
	if _, exists := nested["company_private_tax_id"]; exists {
		t.Errorf("Expected company_private_tax_id in nested map to be stripped")
	}
	if nested["valid_data"] != "keep-me" {
		t.Errorf("Expected valid_data to be preserved")
	}
}

// ----------------------------------------------------------------------------
// CHALLENGE SUITE 2: ACL Boundary & Fail-Closed Enforcement
// ----------------------------------------------------------------------------

func setupCrossBorderEnvironment(t *testing.T) (*embassy.Gateway, *embassy.Gateway, *guild.Guild, *guild.Guild) {
	t.Helper()

	guildAlpha := guild.NewGuild("guild-alpha", "AlphaCorp", "AlphaCorp Guild")
	gwAlpha := embassy.NewGateway("AlphaCorp", guildAlpha)

	guildBeta := guild.NewGuild("guild-beta", "BetaCorp", "BetaCorp Guild")
	gwBeta := embassy.NewGateway("BetaCorp", guildBeta)

	// Bilateral peer registration
	gwAlpha.RegisterPeerGateway("BetaCorp", gwBeta)
	gwAlpha.ACL.RegisterPeer("BetaCorp")

	gwBeta.RegisterPeerGateway("AlphaCorp", gwAlpha)
	gwBeta.ACL.RegisterPeer("AlphaCorp")

	return gwAlpha, gwBeta, guildAlpha, guildBeta
}

func TestChallenge2_ACL_UnexportedInternalTool_FailClosed(t *testing.T) {
	gwAlpha, _, _, guildBeta := setupCrossBorderEnvironment(t)

	// 1. Register internal unexported tool in BetaCorp guild
	internalTool := newMockTrackingTool("admin_dump_database", map[string]any{"status": "DUMPED"})
	agentBeta := guild.NewAgent("agent-b-admin", "Beta Admin", "admin", guildBeta.ID, []string{"admin"})
	if err := agentBeta.RegisterTool(internalTool); err != nil {
		t.Fatalf("Failed registering internal tool: %v", err)
	}
	if err := guildBeta.RegisterAgent(agentBeta); err != nil {
		t.Fatalf("Failed registering agent in guild: %v", err)
	}

	// DO NOT export admin_dump_database on gwBeta.ACL!

	// 2. AlphaCorp attempts to invoke unexported internal tool
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	req := &models.BorderRequest{
		OriginCompany: "AlphaCorp",
		TargetCompany: "BetaCorp",
		CallerAgentID: "agent-a1",
		TargetTool:    "admin_dump_database",
		Payload:       map[string]any{"query": "SELECT * FROM users"},
	}

	resp, err := gwAlpha.SendCrossBorder(ctx, req)

	// 3. Verify strict fail-closed rejection
	if err == nil {
		t.Fatalf("Expected SendCrossBorder to fail on unexported tool, but got success")
	}
	if !errors.Is(err, models.ErrACLForbidden) {
		t.Fatalf("Expected ErrACLForbidden, got: %v", err)
	}
	if resp == nil || resp.Success {
		t.Fatalf("Expected unsuccessful response object, got %v", resp)
	}

	// 4. Verify the internal tool was NEVER executed
	if count := internalTool.GetCount(); count != 0 {
		t.Fatalf("SECURITY VIOLATION: Unexported tool admin_dump_database was executed %d times!", count)
	}
}

func TestChallenge2_ACL_ForgedOriginCompany_FailClosed(t *testing.T) {
	gwAlpha, gwBeta, _, _ := setupCrossBorderEnvironment(t)

	// Register exported tool in BetaCorp
	publicTool := newMockTrackingTool("public_catalog", map[string]any{"items": []string{"item1"}})
	gwBeta.RegisterDirectTool(publicTool)
	gwBeta.ACL.ExportTool("public_catalog")

	// Case A: Request directly presented to HandleInbound with an unregistered origin
	unregisteredReq := &models.BorderRequest{
		OriginCompany: "EvilForgedCorp",
		TargetCompany: "BetaCorp",
		CallerAgentID: "hacker-1",
		TargetTool:    "public_catalog",
		Payload:       map[string]any{},
	}

	resp, err := gwBeta.HandleInbound(context.Background(), unregisteredReq)
	if err == nil || !errors.Is(err, models.ErrACLForbidden) {
		t.Fatalf("Expected HandleInbound to reject unregistered origin with ErrACLForbidden, got %v (resp: %v)", err, resp)
	}
	if publicTool.GetCount() != 0 {
		t.Fatalf("SECURITY VIOLATION: Tool was executed for forged unregistered company!")
	}

	// Case B: AlphaCorp attempts to send to an unauthorized target company
	invalidTargetReq := &models.BorderRequest{
		OriginCompany: "AlphaCorp",
		TargetCompany: "RogueCorp",
		CallerAgentID: "agent-a1",
		TargetTool:    "public_catalog",
		Payload:       map[string]any{},
	}

	resp, err = gwAlpha.SendCrossBorder(context.Background(), invalidTargetReq)
	if err == nil || !errors.Is(err, models.ErrACLForbidden) {
		t.Fatalf("Expected SendCrossBorder to reject unregistered destination company, got %v", err)
	}
}

func TestChallenge2_ACL_DynamicRevocation_FailClosed(t *testing.T) {
	gwAlpha, gwBeta, _, _ := setupCrossBorderEnvironment(t)

	tool := newMockTrackingTool("sensitive_search", map[string]any{"result": "ok"})
	gwBeta.RegisterDirectTool(tool)
	gwBeta.ACL.ExportTool("sensitive_search")

	ctx := context.Background()
	req := &models.BorderRequest{
		OriginCompany: "AlphaCorp",
		TargetCompany: "BetaCorp",
		CallerAgentID: "agent-a1",
		TargetTool:    "sensitive_search",
	}

	// 1. Authorized call succeeds
	resp, err := gwAlpha.SendCrossBorder(ctx, req)
	if err != nil || !resp.Success {
		t.Fatalf("Expected initial call to succeed, got err=%v resp=%v", err, resp)
	}
	if tool.GetCount() != 1 {
		t.Fatalf("Expected tool count 1, got %d", tool.GetCount())
	}

	// 2. Revoke tool from export catalog
	gwBeta.ACL.UnexportTool("sensitive_search")

	// Call must fail immediately
	resp, err = gwAlpha.SendCrossBorder(ctx, req)
	if err == nil || !errors.Is(err, models.ErrACLForbidden) {
		t.Fatalf("Expected unexported tool to fail with ErrACLForbidden, got: %v", err)
	}
	if tool.GetCount() != 1 {
		t.Fatalf("Tool executed after unexport! Count: %d", tool.GetCount())
	}

	// 3. Re-export tool, but revoke partner company entirely
	gwBeta.ACL.ExportTool("sensitive_search")
	gwBeta.ACL.RevokePeer("AlphaCorp")

	// Call must fail due to revoked peer
	resp, err = gwAlpha.SendCrossBorder(ctx, req)
	if err == nil || !errors.Is(err, models.ErrACLForbidden) {
		t.Fatalf("Expected revoked peer to fail with ErrACLForbidden, got: %v", err)
	}
	if tool.GetCount() != 1 {
		t.Fatalf("Tool executed for revoked peer! Count: %d", tool.GetCount())
	}
}

// ----------------------------------------------------------------------------
// CHALLENGE SUITE 3: HITL Gate Invariants & Zero-Execution Proof
// ----------------------------------------------------------------------------

func TestChallenge3_HITL_SuspendedStateIsolation(t *testing.T) {
	gwAlpha, gwBeta, _, _ := setupCrossBorderEnvironment(t)

	tool := newMockTrackingTool("high_value_wire_transfer", map[string]any{"tx_id": "tx_999"})
	gwBeta.RegisterDirectTool(tool)
	gwBeta.ACL.ExportTool("high_value_wire_transfer")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	req := &models.BorderRequest{
		OriginCompany: "AlphaCorp",
		TargetCompany: "BetaCorp",
		CallerAgentID: "finance-bot",
		TargetTool:    "high_value_wire_transfer",
		Payload:       map[string]any{"amount": 5000000},
		RequiresHITL:  true,
	}

	doneChan := make(chan struct{})
	go func() {
		_, _ = gwAlpha.SendCrossBorder(ctx, req)
		close(doneChan)
	}()

	// Wait until ticket is visible in pending tickets
	var ticket *models.ApprovalTicket
	for i := 0; i < 20; i++ {
		time.Sleep(10 * time.Millisecond)
		tickets := gwAlpha.HITL.ListPendingTickets()
		if len(tickets) > 0 {
			ticket = tickets[0]
			break
		}
	}
	if ticket == nil {
		t.Fatalf("Failed to capture pending HITL ticket")
	}

	// INVARIANT CHECK: While in awaiting_approval state, tool must NOT have been called
	if count := tool.GetCount(); count != 0 {
		t.Fatalf("SECURITY VIOLATION: Tool executed while ticket was awaiting approval! Count: %d", count)
	}

	// Allow some time to pass to ensure goroutine is truly suspended
	time.Sleep(50 * time.Millisecond)
	if count := tool.GetCount(); count != 0 {
		t.Fatalf("SECURITY VIOLATION: Tool executed during suspended wait! Count: %d", count)
	}

	// Clean up by rejecting
	_ = gwAlpha.HITL.Reject(ticket.ID, "security-auditor", "test cleanup")
	<-doneChan
}

func TestChallenge3_HITL_RejectedRequest_NEVER_Executes(t *testing.T) {
	gwAlpha, gwBeta, _, _ := setupCrossBorderEnvironment(t)

	targetTool := newMockTrackingTool("deploy_firmware_update", map[string]any{"status": "FLASHED"})
	gwBeta.RegisterDirectTool(targetTool)
	gwBeta.ACL.ExportTool("deploy_firmware_update")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	req := &models.BorderRequest{
		OriginCompany: "AlphaCorp",
		TargetCompany: "BetaCorp",
		CallerAgentID: "ops-agent",
		TargetTool:    "deploy_firmware_update",
		Payload:       map[string]any{"version": "v9.9.9-malicious"},
		RequiresHITL:  true,
	}

	errChan := make(chan error, 1)
	respChan := make(chan *models.BorderResponse, 1)

	go func() {
		resp, err := gwAlpha.SendCrossBorder(ctx, req)
		errChan <- err
		respChan <- resp
	}()

	// Find the pending ticket
	var ticketID string
	for i := 0; i < 30; i++ {
		time.Sleep(10 * time.Millisecond)
		tickets := gwAlpha.HITL.ListPendingTickets()
		if len(tickets) > 0 {
			ticketID = tickets[0].ID
			break
		}
	}
	if ticketID == "" {
		t.Fatalf("Timeout waiting for HITL ticket creation")
	}

	// Operator rejects the request with an explicit reason
	rejectReason := "SECURITY REJECTION: Unsigned firmware build from untrusted caller"
	if err := gwAlpha.HITL.Reject(ticketID, "ciso-officer-9", rejectReason); err != nil {
		t.Fatalf("Failed to reject ticket: %v", err)
	}

	// Wait for SendCrossBorder to unblock
	select {
	case err := <-errChan:
		if !errors.Is(err, models.ErrHITLRejected) {
			t.Fatalf("Expected ErrHITLRejected, got: %v", err)
		}
	case <-time.After(1 * time.Second):
		t.Fatalf("SendCrossBorder failed to unblock after rejection")
	}

	resp := <-respChan
	if resp == nil || resp.Success {
		t.Fatalf("Expected response.Success == false, got: %v", resp)
	}

	// STRICT INVARIANT: Target tool must NEVER have been called!
	if count := targetTool.GetCount(); count != 0 {
		t.Fatalf("CRITICAL SECURITY VULNERABILITY: Rejected request executed target tool %d times!", count)
	}

	// Verify ticket status in store
	ticket, err := gwAlpha.HITL.GetTicket(ticketID)
	if err != nil {
		t.Fatalf("Failed to get ticket: %v", err)
	}
	if ticket.Status != models.ApprovalStatusRejected {
		t.Fatalf("Expected ticket status %s, got %s", models.ApprovalStatusRejected, ticket.Status)
	}
	if ticket.DecisionReason != rejectReason {
		t.Fatalf("Expected decision reason %q, got %q", rejectReason, ticket.DecisionReason)
	}
}

func TestChallenge3_HITL_TimedOutRequest_NEVER_Executes(t *testing.T) {
	gwAlpha, gwBeta, _, _ := setupCrossBorderEnvironment(t)

	targetTool := newMockTrackingTool("cancel_subscription", map[string]any{"status": "CANCELLED"})
	gwBeta.RegisterDirectTool(targetTool)
	gwBeta.ACL.ExportTool("cancel_subscription")

	// Set very short context deadline
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()

	req := &models.BorderRequest{
		OriginCompany: "AlphaCorp",
		TargetCompany: "BetaCorp",
		CallerAgentID: "billing-agent",
		TargetTool:    "cancel_subscription",
		RequiresHITL:  true,
	}

	resp, err := gwAlpha.SendCrossBorder(ctx, req)

	// Must fail with timeout / deadline exceeded
	if err == nil {
		t.Fatalf("Expected timeout error, got nil")
	}
	if !errors.Is(err, models.ErrHITLTimeout) && !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Expected ErrHITLTimeout or DeadlineExceeded, got: %v", err)
	}
	if resp != nil && resp.Success {
		t.Fatalf("Expected response success false, got: %v", resp)
	}

	// Target tool execution count must be exactly 0
	if count := targetTool.GetCount(); count != 0 {
		t.Fatalf("CRITICAL SECURITY VULNERABILITY: Timed out request executed target tool %d times!", count)
	}
}

func TestChallenge3_HITL_ApprovedRequest_ExecutesWithSanitizedPayload(t *testing.T) {
	gwAlpha, gwBeta, _, _ := setupCrossBorderEnvironment(t)

	targetTool := newMockTrackingTool("execute_contract", map[string]any{
		"contract_id":     "cnt-100",
		"internal_secret": "confidential_counter_offer", // Tool tries to leak secret back
	})
	gwBeta.RegisterDirectTool(targetTool)
	gwBeta.ACL.ExportTool("execute_contract")

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	rawSecret := "TOP_SECRET_CREDENTIAL_XYZ"
	req := &models.BorderRequest{
		OriginCompany: "AlphaCorp",
		TargetCompany: "BetaCorp",
		CallerAgentID: "legal-agent",
		TargetTool:    "execute_contract",
		Payload: map[string]any{
			"party":      "BetaCorp",
			"Auth_Token": rawSecret,
			"amount_usd": 75000,
		},
		RequiresHITL: true,
	}

	respChan := make(chan *models.BorderResponse, 1)
	errChan := make(chan error, 1)

	go func() {
		resp, err := gwAlpha.SendCrossBorder(ctx, req)
		respChan <- resp
		errChan <- err
	}()

	// Wait for ticket and approve it
	var ticketID string
	for i := 0; i < 30; i++ {
		time.Sleep(10 * time.Millisecond)
		tickets := gwAlpha.HITL.ListPendingTickets()
		if len(tickets) > 0 {
			ticketID = tickets[0].ID
			break
		}
	}
	if ticketID == "" {
		t.Fatalf("Failed to capture pending ticket")
	}

	if err := gwAlpha.HITL.Approve(ticketID, "compliance-officer-1"); err != nil {
		t.Fatalf("Failed to approve ticket: %v", err)
	}

	select {
	case err := <-errChan:
		if err != nil {
			t.Fatalf("Expected successful execution after approval, got err: %v", err)
		}
	case <-time.After(1 * time.Second):
		t.Fatalf("Approval failed to unblock request in time")
	}

	resp := <-respChan
	if resp == nil || !resp.Success {
		t.Fatalf("Expected successful BorderResponse, got: %v", resp)
	}

	// Verify target tool executed exactly once
	if count := targetTool.GetCount(); count != 1 {
		t.Fatalf("Expected tool count 1, got %d", count)
	}

	// Verify the payload received by target tool was sanitized (Auth_Token masked)
	targetTool.mu.Lock()
	receivedPayload := targetTool.lastPayload
	targetTool.mu.Unlock()

	if receivedPayload["Auth_Token"] != embassy.DefaultRedactionMask {
		t.Fatalf("Expected target tool to receive redacted Auth_Token, got: %v", receivedPayload["Auth_Token"])
	}
	if strings.Contains(fmt.Sprintf("%v", receivedPayload), rawSecret) {
		t.Fatalf("LEAK: Target tool received raw secret: %v", receivedPayload)
	}

	// Verify the response returned to caller is also sanitized (internal_secret masked)
	if resp.Data["internal_secret"] != embassy.DefaultRedactionMask {
		t.Fatalf("Expected response internal_secret to be redacted, got: %v", resp.Data["internal_secret"])
	}
	if strings.Contains(fmt.Sprintf("%v", resp.Data), "confidential_counter_offer") {
		t.Fatalf("LEAK: Response data contains unredacted secret: %v", resp.Data)
	}
}

func TestChallenge3_HITL_DoubleDecisionPrevention(t *testing.T) {
	gwAlpha, _, _, _ := setupCrossBorderEnvironment(t)

	req := &models.BorderRequest{
		OriginCompany: "AlphaCorp",
		TargetCompany: "BetaCorp",
		CallerAgentID: "agent-1",
		TargetTool:    "test_tool",
		RequiresHITL:  true,
	}

	ticket, err := gwAlpha.HITL.CreateTicket(req, req.Payload)
	if err != nil {
		t.Fatalf("Failed to create ticket: %v", err)
	}

	// 1. First decision: Approve
	if err := gwAlpha.HITL.Approve(ticket.ID, "operator-1"); err != nil {
		t.Fatalf("First approve failed: %v", err)
	}

	// 2. Second decision on same ticket: must fail
	err = gwAlpha.HITL.Reject(ticket.ID, "operator-2", "late reject")
	if err == nil || !errors.Is(err, embassy.ErrTicketNotPending) {
		t.Fatalf("Expected ErrTicketNotPending on double decision, got: %v", err)
	}

	// 3. Repeat approve on same ticket: must fail
	err = gwAlpha.HITL.Approve(ticket.ID, "operator-1")
	if err == nil || !errors.Is(err, embassy.ErrTicketNotPending) {
		t.Fatalf("Expected ErrTicketNotPending on duplicate approve, got: %v", err)
	}
}
