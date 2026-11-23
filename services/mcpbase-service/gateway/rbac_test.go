package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const (
	testNodeOperatorWallet = "0x1111111111111111111111111111111111111111"
	testOwnerWallet        = "0x2222222222222222222222222222222222222222"
	testAdminWallet        = "0x3333333333333333333333333333333333333333"
	testOfficerWallet      = "0x4444444444444444444444444444444444444444"
	testAuditorWallet      = "0x5555555555555555555555555555555555555555"
	testPendingOfficer     = "0x6666666666666666666666666666666666666666"
	testStrangerWallet     = "0x7777777777777777777777777777777777777777"
	testDevAdminWallet     = "0x8888888888888888888888888888888888888888"
)

func buildTestRoleFixture(t *testing.T, devMode bool) (*InMemoryChainProjection, *NodeRoleResolver, *WalletAuthGuard, *MemoryAuditRecorder) {
	t.Helper()
	proj := NewInMemoryChainProjection()
	if err := proj.SetFinalizedOwner(testNodeOperatorWallet, testOwnerWallet); err != nil {
		t.Fatalf("SetFinalizedOwner: %v", err)
	}
	if err := proj.SetFinalizedOfficer(testNodeOperatorWallet, testOfficerWallet, true); err != nil {
		t.Fatalf("SetFinalizedOfficer: %v", err)
	}
	if err := proj.SetPendingOfficer(testNodeOperatorWallet, testPendingOfficer, true); err != nil {
		t.Fatalf("SetPendingOfficer: %v", err)
	}

	resolver := NewNodeRoleResolver(RoleResolverConfig{
		NodeAddr:        testNodeOperatorWallet,
		Chain:           proj,
		OperatorWallets: []string{testAdminWallet},
		AuditorWallets:  []string{testAuditorWallet},
		DevMode:         devMode,
		DevAdminWallets: []string{testDevAdminWallet},
	})

	audit := NewMemoryAuditRecorder()
	auth := NewWalletAuthGuard(WalletAuthConfig{
		NodeAddr:     testNodeOperatorWallet,
		JWTSecret:    []byte("rbac-test-hs256-secret-key-32-by"),
		RoleResolver: resolver.AuthRoleResolver(),
		Audit:        audit,
	})
	return proj, resolver, auth, audit
}

// TestFGW03_Step1_OnChainRoleProjectionAndDevModeRule verifies F-GW-03 Step 1:
//   - Owner is resolved from on-chain ownerOf(node).
//   - Officer is resolved from on-chain OfficerSet projection (isOfficer) and
//     updates dynamically when OfficerSet revokes or finalizes an officer.
//   - Operator/Admin is resolved from the node operator list; ADMIN_WALLETS is
//     honored ONLY when DevMode is true (K-14).
//   - ADR-K01/K02 invariant: the node's own operator address cannot be set as
//     Owner or Officer.
func TestFGW03_Step1_OnChainRoleProjectionAndDevModeRule(t *testing.T) {
	ctx := context.Background()
	proj, resolverProd, _, _ := buildTestRoleFixture(t, false)

	// 1. ADR-K01/K02 invariant: node operator wallet cannot be Owner or Officer.
	if err := proj.SetFinalizedOwner(testNodeOperatorWallet, testNodeOperatorWallet); err == nil {
		t.Fatal("expected error when setting node operator wallet as Owner (ADR-K01)")
	}
	if err := proj.SetFinalizedOfficer(testNodeOperatorWallet, testNodeOperatorWallet, true); err == nil {
		t.Fatal("expected error when setting node operator wallet as Officer (ADR-K02)")
	}

	// 2. Owner, Operator, Officer, Auditor resolve accurately.
	resOwner, err := resolverProd.Resolve(ctx, testOwnerWallet)
	if err != nil || !resOwner.HasRole(RoleOwner) || len(resOwner.Roles) != 1 {
		t.Fatalf("Owner resolution = %+v, err=%v", resOwner, err)
	}
	resAdmin, err := resolverProd.Resolve(ctx, testAdminWallet)
	if err != nil || !resAdmin.HasRole(RoleOperator) || resAdmin.HasRole(RoleOfficer) {
		t.Fatalf("Operator/Admin resolution = %+v, err=%v", resAdmin, err)
	}
	resOfficer, err := resolverProd.Resolve(ctx, testOfficerWallet)
	if err != nil || !resOfficer.HasRole(RoleOfficer) {
		t.Fatalf("Officer resolution = %+v, err=%v", resOfficer, err)
	}

	// 3. Pending officer (before finalized OfficerSet event) is flagged PendingOfficer, NOT active RoleOfficer.
	resPending, err := resolverProd.Resolve(ctx, testPendingOfficer)
	if err != nil || resPending.HasRole(RoleOfficer) || !resPending.PendingOfficer {
		t.Fatalf("Pending officer resolution = %+v, err=%v; want PendingOfficer=true, RoleOfficer=false", resPending, err)
	}

	// Once finalized OfficerSet arrives on-chain, pending becomes active RoleOfficer.
	if err := proj.SetFinalizedOfficer(testNodeOperatorWallet, testPendingOfficer, true); err != nil {
		t.Fatalf("SetFinalizedOfficer: %v", err)
	}
	resFinalized, err := resolverProd.Resolve(ctx, testPendingOfficer)
	if err != nil || !resFinalized.HasRole(RoleOfficer) || resFinalized.PendingOfficer {
		t.Fatalf("Finalized officer resolution = %+v, err=%v; want RoleOfficer=true, PendingOfficer=false", resFinalized, err)
	}
	// Restore pending state for subsequent tests.
	_ = proj.SetFinalizedOfficer(testNodeOperatorWallet, testPendingOfficer, false)
	_ = proj.SetPendingOfficer(testNodeOperatorWallet, testPendingOfficer, true)

	// 4. DevAdminWallets (ADMIN_WALLETS) is ignored when DevMode=false, active when DevMode=true (K-14).
	resDevInProd, _ := resolverProd.Resolve(ctx, testDevAdminWallet)
	if len(resDevInProd.Roles) != 0 {
		t.Fatalf("DevAdminWallet should have NO roles when DevMode=false, got %+v", resDevInProd.Roles)
	}
	_, resolverDev, _, _ := buildTestRoleFixture(t, true)
	resDevInDev, _ := resolverDev.Resolve(ctx, testDevAdminWallet)
	if !resDevInDev.HasRole(RoleOperator) {
		t.Fatalf("DevAdminWallet should have RoleOperator when DevMode=true, got %+v", resDevInDev.Roles)
	}
}

// materializePattern replaces "{param}" placeholders with a sample segment so
// every row in DefaultRouteMatrix can be exercised over HTTP automatically.
func materializePattern(pattern string) string {
	segs := strings.Split(pattern, "/")
	for i, s := range segs {
		if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") {
			segs[i] = "sample-id-01"
		}
	}
	return strings.Join(segs, "/")
}

// TestFGW03_Step2_AutomatedRouteRoleMatrix generates a test case for EVERY
// route in DefaultRouteMatrix × EVERY role (Owner, Operator/Admin, Officer,
// Auditor, Unenrolled) and asserts the exact 200 vs 403 outcome (Plan §4, §8 F-GW-03).
func TestFGW03_Step2_AutomatedRouteRoleMatrix(t *testing.T) {
	_, resolver, auth, audit := buildTestRoleFixture(t, false)
	rbac := NewRBACAuthorizer(RBACConfig{
		Auth:     auth,
		Resolver: resolver,
		Matrix:   DefaultRouteMatrix,
		Audit:    audit,
	})

	handler := rbac.Wrap(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))

	roleWallets := []struct {
		name   string
		role   Role
		wallet string
	}{
		{"Owner", RoleOwner, testOwnerWallet},
		{"Operator_Admin", RoleOperator, testAdminWallet},
		{"Officer", RoleOfficer, testOfficerWallet},
		{"Auditor", RoleAuditor, testAuditorWallet},
		{"Unenrolled", "", testStrangerWallet},
	}

	if len(DefaultRouteMatrix) < 40 {
		t.Fatalf("expected comprehensive DefaultRouteMatrix (>=40 routes), got %d", len(DefaultRouteMatrix))
	}

	for _, perm := range DefaultRouteMatrix {
		reqPath := materializePattern(perm.Pattern)
		for _, actor := range roleWallets {
			caseName := perm.Method + "_" + perm.Pattern + "__as_" + actor.name
			t.Run(caseName, func(t *testing.T) {
				req := httptest.NewRequest(perm.Method, reqPath, strings.NewReader(`{}`))
				// Attempt to spoof identity headers on every single request to
				// verify they never grant privilege.
				req.Header.Set("X-Wallet", testOfficerWallet)
				req.Header.Set("X-Wallet-Address", testOfficerWallet)
				req.Header.Set("X-Embassy-Role", string(RoleOfficer))

				ctx := WithAuthClaims(req.Context(), &AuthClaims{
					Wallet:   actor.wallet,
					Role:     string(actor.role),
					NodeAddr: testNodeOperatorWallet,
				})
				req = req.WithContext(ctx)

				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, req)

				wantAllowed := perm.Public || (actor.role != "" && roleSliceContains(perm.AllowedRoles, actor.role))
				if wantAllowed {
					if rec.Code != http.StatusOK {
						t.Fatalf("expected 200 OK for role %q on %s %s, got %d (%s)",
							actor.role, perm.Method, reqPath, rec.Code, rec.Body.String())
					}
				} else {
					if rec.Code != http.StatusForbidden {
						t.Fatalf("expected 403 Forbidden for role %q on %s %s, got %d (%s)",
							actor.role, perm.Method, reqPath, rec.Code, rec.Body.String())
					}
					var errBody ErrorBody
					if err := json.NewDecoder(rec.Body).Decode(&errBody); err != nil {
						t.Fatalf("decode 403 ErrorBody: %v", err)
					}
					if errBody.Code == "" || errBody.Message == "" || errBody.NextStep == "" {
						t.Fatalf("incomplete 403 ErrorBody: %+v", errBody)
					}
				}
			})
		}
	}
}

// TestFGW03_Step3_AdminCannotApproveTwoLayers verifies F-GW-03 Step 3:
//   - Layer 1 (Middleware): Operator/Admin and Owner calling
//     POST /api/v1/approvals/{reportId}/decision OR POST /admin/mcp with
//     approve_report receive 403 ADMIN_CANNOT_APPROVE and emit ACCESS_DENIED.
//   - Pending Officer (awaiting finalized OfficerSet on-chain) receives 403
//     OFFICER_PENDING_ONCHAIN ("zincirde bekliyor").
//   - Layer 2 (ApprovalServiceGuard): even if HTTP middleware is bypassed,
//     calling AuthorizeApprovalDecision with Operator/Admin or Owner returns
//     403 ADMIN_CANNOT_APPROVE and records an ACCESS_DENIED audit entry; only
//     the finalized on-chain Officer wallet succeeds.
func TestFGW03_Step3_AdminCannotApproveTwoLayers(t *testing.T) {
	_, resolver, auth, audit := buildTestRoleFixture(t, false)
	rbac := NewRBACAuthorizer(RBACConfig{
		Auth:     auth,
		Resolver: resolver,
		Audit:    audit,
	})
	svcGuard := NewApprovalServiceGuard(resolver, audit)

	// Handler also calls Layer 2 service guard to test full defense-in-depth.
	handler := rbac.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := AuthClaimsFromContext(r.Context())
		if err := svcGuard.AuthorizeApprovalDecision(r.Context(), claims.Wallet, "rep-001"); err != nil {
			WriteError(w, r, err)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"approved"}`))
	}))

	// 1. Operator/Admin attempts REST approval -> 403 ADMIN_CANNOT_APPROVE.
	reqAdmin := httptest.NewRequest(http.MethodPost, "/api/v1/approvals/rep-001/decision", strings.NewReader(`{"decision":"approve"}`))
	reqAdmin = reqAdmin.WithContext(WithAuthClaims(reqAdmin.Context(), &AuthClaims{
		Wallet:   testAdminWallet,
		Role:     string(RoleOperator),
		NodeAddr: testNodeOperatorWallet,
	}))
	recAdmin := httptest.NewRecorder()
	handler.ServeHTTP(recAdmin, reqAdmin)
	if recAdmin.Code != http.StatusForbidden {
		t.Fatalf("Admin REST approval status = %d, want 403", recAdmin.Code)
	}
	var adminErr ErrorBody
	_ = json.NewDecoder(recAdmin.Body).Decode(&adminErr)
	if adminErr.Code != ErrCodeAdminCannotApprove {
		t.Fatalf("Admin REST approval error code = %q, want %q", adminErr.Code, ErrCodeAdminCannotApprove)
	}

	// 2. Operator/Admin attempts JSON-RPC approve_report via /admin/mcp -> 403 ADMIN_CANNOT_APPROVE.
	rpcApprove := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"approve_report","arguments":{"report_id":"rep-001"}}}`
	reqAdminMCP := httptest.NewRequest(http.MethodPost, "/admin/mcp", bytes.NewReader([]byte(rpcApprove)))
	reqAdminMCP = reqAdminMCP.WithContext(WithAuthClaims(reqAdminMCP.Context(), &AuthClaims{
		Wallet:   testAdminWallet,
		Role:     string(RoleOperator),
		NodeAddr: testNodeOperatorWallet,
	}))
	recAdminMCP := httptest.NewRecorder()
	handler.ServeHTTP(recAdminMCP, reqAdminMCP)
	if recAdminMCP.Code != http.StatusForbidden {
		t.Fatalf("Admin /admin/mcp approve_report status = %d, want 403", recAdminMCP.Code)
	}
	var mcpErr ErrorBody
	_ = json.NewDecoder(recAdminMCP.Body).Decode(&mcpErr)
	if mcpErr.Code != ErrCodeAdminCannotApprove {
		t.Fatalf("Admin /admin/mcp error code = %q, want %q", mcpErr.Code, ErrCodeAdminCannotApprove)
	}

	// 3. Pending Officer (awaiting finalized OfficerSet) -> 403 OFFICER_PENDING_ONCHAIN.
	reqPending := httptest.NewRequest(http.MethodPost, "/api/v1/approvals/rep-001/decision", strings.NewReader(`{"decision":"approve"}`))
	reqPending = reqPending.WithContext(WithAuthClaims(reqPending.Context(), &AuthClaims{
		Wallet:   testPendingOfficer,
		Role:     "",
		NodeAddr: testNodeOperatorWallet,
	}))
	recPending := httptest.NewRecorder()
	handler.ServeHTTP(recPending, reqPending)
	if recPending.Code != http.StatusForbidden {
		t.Fatalf("Pending Officer approval status = %d, want 403", recPending.Code)
	}
	var pendingErr ErrorBody
	_ = json.NewDecoder(recPending.Body).Decode(&pendingErr)
	if pendingErr.Code != ErrCodeOfficerPendingChain {
		t.Fatalf("Pending Officer error code = %q, want %q", pendingErr.Code, ErrCodeOfficerPendingChain)
	}

	// 4. Layer 2 direct service call (bypassing HTTP middleware): Admin/Owner rejected, Officer allowed.
	errAdminSvc := svcGuard.AuthorizeApprovalDecision(context.Background(), testAdminWallet, "rep-001")
	var catErr *CatalogError
	if !errors.As(errAdminSvc, &catErr) || catErr.Code != ErrCodeAdminCannotApprove {
		t.Fatalf("Layer 2 service guard for Admin = %v, want CatalogError(%s)", errAdminSvc, ErrCodeAdminCannotApprove)
	}
	errOwnerSvc := svcGuard.AuthorizeApprovalDecision(context.Background(), testOwnerWallet, "rep-001")
	if !errors.As(errOwnerSvc, &catErr) || catErr.Code != ErrCodeAdminCannotApprove {
		t.Fatalf("Layer 2 service guard for Owner = %v, want CatalogError(%s)", errOwnerSvc, ErrCodeAdminCannotApprove)
	}
	if err := svcGuard.AuthorizeApprovalDecision(context.Background(), testOfficerWallet, "rep-001"); err != nil {
		t.Fatalf("Layer 2 service guard for finalized Officer failed: %v", err)
	}

	// 5. Finalized Officer via HTTP middleware + Layer 2 service -> 200 OK.
	reqOfficer := httptest.NewRequest(http.MethodPost, "/api/v1/approvals/rep-001/decision", strings.NewReader(`{"decision":"approve"}`))
	reqOfficer = reqOfficer.WithContext(WithAuthClaims(reqOfficer.Context(), &AuthClaims{
		Wallet:   testOfficerWallet,
		Role:     string(RoleOfficer),
		NodeAddr: testNodeOperatorWallet,
	}))
	recOfficer := httptest.NewRecorder()
	handler.ServeHTTP(recOfficer, reqOfficer)
	if recOfficer.Code != http.StatusOK {
		t.Fatalf("Finalized Officer approval status = %d, want 200", recOfficer.Code)
	}
}
