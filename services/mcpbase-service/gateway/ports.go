// The interfaces the panel API calls, one per area, and mock versions for
// tests.

package gateway

import (
	"context"
	"sync"
	"time"
)

// Subsystem Port Interfaces (Plan §3.3, §6.1, §8 F-GW-04, §9 Contract-First).
// Handlers in DashboardRouter call ONLY these interfaces and contain zero
// business logic. While sibling subsystems (EPIC 1, 2, 4, 5, 6, 7) are under
// construction, MockPorts provides a deterministic contract-first backend that
// can be replaced one field at a time in cmd/mcpbase/main.go.

// NodePort backs NODE and SETTINGS endpoints (§6.1).
type NodePort interface {
	DeregisterNode(ctx context.Context, actor string, body map[string]any) (map[string]any, error)
	RotateNodeKey(ctx context.Context, actor string, body map[string]any) (map[string]any, error)
	GetHealth(ctx context.Context) (map[string]any, error)
	GetNode(ctx context.Context) (map[string]any, error)
	RegisterNode(ctx context.Context, actor string, req map[string]any) (map[string]any, error)
	UpdateNode(ctx context.Context, actor string, req map[string]any) (map[string]any, error)
	FreezeNode(ctx context.Context, actor string, req map[string]any) (map[string]any, error)
	GetSettings(ctx context.Context) (map[string]any, error)
	UpdateSettings(ctx context.Context, actor string, req map[string]any) (map[string]any, error)
	TestLLM(ctx context.Context, actor string, req map[string]any) (map[string]any, error)
	ListOfficers(ctx context.Context) (map[string]any, error)
	UpdateOfficers(ctx context.Context, actor string, req map[string]any) (map[string]any, error)
}

// MCPAdminPort backs MCP TOOLS endpoints (§3.3 IMCPAdminService, §6.1).
type MCPAdminPort interface {
	ImportService(ctx context.Context, actor string, req map[string]any) (map[string]any, error)
	ConfirmImport(ctx context.Context, actor string, req map[string]any) (map[string]any, error)
	DiscoverServices(ctx context.Context, actor string, req map[string]any) (map[string]any, error)
	ResyncService(ctx context.Context, actor, serviceID string) (map[string]any, error)
	SetServiceAuth(ctx context.Context, actor, serviceID string, req map[string]any) (map[string]any, error)
	ListTools(ctx context.Context, dataClass, agentAllowed string) (map[string]any, error)
	UpdateTool(ctx context.Context, actor, toolID string, req map[string]any) (map[string]any, error)
	TestTool(ctx context.Context, actor, toolID string, req map[string]any) (map[string]any, error)
}

// FederationPort backs PEERS, DIRECTORY, LINKS, and JOBS endpoints (§3.3 IFederation, §6.1).
type FederationPort interface {
	PendingJobs(ctx context.Context, actor string, before uint, limit int, summary bool) (map[string]any, error)
	DeletePolicy(ctx context.Context, actor string, id uint) (map[string]any, error)
	PutPolicy(ctx context.Context, actor string, body map[string]any) (map[string]any, error)
	ListPolicies(ctx context.Context) (map[string]any, error)
	AttachScope(ctx context.Context, actor string, peer string, body map[string]any) (map[string]any, error)
	CancelJob(ctx context.Context, actor string, id uint) (map[string]any, error)
	Job(ctx context.Context, actor string, id uint) (map[string]any, error)
	ListPeers(ctx context.Context) (map[string]any, error)
	PairPeer(ctx context.Context, actor string, req map[string]any) (map[string]any, error)
	ConfirmPeer(ctx context.Context, actor, peerWallet string, req map[string]any) (map[string]any, error)
	RevokePeer(ctx context.Context, actor, peerWallet string, req map[string]any) (map[string]any, error)
	ListDirectory(ctx context.Context) (map[string]any, error)
	ListLinks(ctx context.Context) (map[string]any, error)
	CreateLink(ctx context.Context, actor string, req map[string]any) (map[string]any, error)
	DecideLink(ctx context.Context, actor, linkID string, req map[string]any) (map[string]any, error)
	GrantLink(ctx context.Context, actor, linkID string, req map[string]any) (map[string]any, error)
	RevokeLink(ctx context.Context, actor, linkID string, req map[string]any) (map[string]any, error)
	ListJobs(ctx context.Context, actor, direction string, before uint, limit int) (map[string]any, error)
	CreateJob(ctx context.Context, actor string, req map[string]any) (map[string]any, error)
	DecideJob(ctx context.Context, actor, jobID string, req map[string]any) (map[string]any, error)
}

// AgreementPort backs TEMPLATES and AGREEMENTS endpoints (§3.3 IAgreement, §6.1).
type AgreementPort interface {
	ListTemplates(ctx context.Context) (map[string]any, error)
	CreateTemplate(ctx context.Context, actor string, req map[string]any) (map[string]any, error)
	ListTemplateVersions(ctx context.Context, templateID string) (map[string]any, error)
	CreateTemplateVersion(ctx context.Context, actor, templateID string, req map[string]any) (map[string]any, error)
	ListAgreements(ctx context.Context, status, counterparty, page string) (map[string]any, error)
	GetAgreement(ctx context.Context, agreementID string) (map[string]any, error)
	CreateAgreementDraft(ctx context.Context, actor string, req map[string]any) (map[string]any, error)
	ProposeAgreement(ctx context.Context, actor string, req map[string]any) (map[string]any, error)
	DecideAgreement(ctx context.Context, actor, agreementID string, req map[string]any) (map[string]any, error)
	WithdrawAgreement(ctx context.Context, actor, agreementID string, req map[string]any) (map[string]any, error)
	RequestCancelAgreement(ctx context.Context, actor, agreementID string, req map[string]any) (map[string]any, error)
	RequestChangeAgreement(ctx context.Context, actor, agreementID string, req map[string]any) (map[string]any, error)
	SetAgreementLore(ctx context.Context, actor, agreementID string, req map[string]any) (map[string]any, error)
}

// ExecutionPort backs ASSIGNMENTS and RUNS endpoints (§3.3 IRunTrigger, §6.1).
type ExecutionPort interface {
	CreateAssignment(ctx context.Context, actor, agreementID string, req map[string]any) (map[string]any, error)
	TriggerAssignment(ctx context.Context, actor, assignmentID string, req map[string]any) (map[string]any, error)
	RemoveAssignment(ctx context.Context, actor, assignmentID string) (map[string]any, error)
	ListRuns(ctx context.Context, assignmentID string) (map[string]any, error)
	GetRun(ctx context.Context, runID string) (map[string]any, error)
}

// ApprovalPort backs APPROVALS endpoints (§3.3 IApprovalQueue, §6.1).
type ApprovalPort interface {
	ListApprovals(ctx context.Context) (map[string]any, error)
	GetApproval(ctx context.Context, reportID string) (map[string]any, error)
	SubmitApprovalDecision(ctx context.Context, actor, reportID string, req map[string]any) (map[string]any, error)
}

// DeliveryPort backs OUTBOX and INBOUND endpoints (§3.3 IOutboxService, §6.1).
type DeliveryPort interface {
	ListOutbox(ctx context.Context) (map[string]any, error)
	RetryOutbox(ctx context.Context, actor, envelopeID string) (map[string]any, error)
	ListInbound(ctx context.Context) (map[string]any, error)
	GetInbound(ctx context.Context, reportID string) (map[string]any, error)
	PreviewInbound(ctx context.Context, actor, reportID string) (map[string]any, error)
	DownloadInbound(ctx context.Context, actor, reportID string) (map[string]any, error)
	DisputeInbound(ctx context.Context, actor, reportID string, req map[string]any) (map[string]any, error)
	AddInboundLore(ctx context.Context, actor, reportID string) (map[string]any, error)
	RemoveInboundLore(ctx context.Context, actor, reportID string) (map[string]any, error)
	SearchInboundLore(ctx context.Context, query string) (map[string]any, error)
}

// AuditPort backs AUDIT endpoints (§3.3 IAuditLog, §6.1).
type AuditPort interface {
	QueryEntries(ctx context.Context, eventType, actor, agreement, from, to string) (map[string]any, error)
	VerifyIntegrity(ctx context.Context, actor string, req map[string]any) (map[string]any, error)
	ExportSigned(ctx context.Context, actor string, req map[string]any) (map[string]any, error)
}

// Ports bundles all subsystem ports required by DashboardRouter. Any nil field
// falls back automatically to NewMockPorts() so contract-first development and
// partial subsystem wiring work seamlessly (F-GW-04 Step 1 & Step 2).
type Ports struct {
	Node       NodePort
	MCPAdmin   MCPAdminPort
	Federation FederationPort
	Agreement  AgreementPort
	Execution  ExecutionPort
	Approval   ApprovalPort
	Delivery   DeliveryPort
	Audit      AuditPort
}

func (p Ports) withDefaults(auditRecorder *MemoryAuditRecorder) Ports {
	mock := NewMockPorts(auditRecorder)
	if p.Node == nil {
		p.Node = mock.Node
	}
	if p.MCPAdmin == nil {
		p.MCPAdmin = mock.MCPAdmin
	}
	if p.Federation == nil {
		p.Federation = mock.Federation
	}
	if p.Agreement == nil {
		p.Agreement = mock.Agreement
	}
	if p.Execution == nil {
		p.Execution = mock.Execution
	}
	if p.Approval == nil {
		p.Approval = mock.Approval
	}
	if p.Delivery == nil {
		p.Delivery = mock.Delivery
	}
	if p.Audit == nil {
		p.Audit = mock.Audit
	}
	return p
}

// MockPorts implements all 8 subsystem port interfaces in-memory for
// contract-first frontend and gateway testing (Plan §9, F-GW-04 Step 1).
type MockPorts struct {
	mu       sync.Mutex
	settings map[string]any
	auditRec *MemoryAuditRecorder
}

// NewMockPorts returns a Ports bundle backed by a thread-safe MockPorts instance.
func NewMockPorts(auditRec *MemoryAuditRecorder) Ports {
	m := &MockPorts{
		settings: map[string]any{
			"llm": map[string]any{
				"provider":         "ollama",
				"baseUrl":          "http://ollama:11434/v1",
				"model":            "llama3.1:8b",
				"cloudEnabled":     false,
				"credentialLocked": false,
			},
			"defaultDataClass": "internal",
			"cidrs":            []string{"172.20.0.0/16"},
		},
		auditRec: auditRec,
	}
	return Ports{
		Node:       m,
		MCPAdmin:   m,
		Federation: m,
		Agreement:  m,
		Execution:  m,
		Approval:   m,
		Delivery:   m,
		Audit:      m,
	}
}

func (m *MockPorts) GetHealth(_ context.Context) (map[string]any, error) {
	return map[string]any{
		"status":       string(HealthStatusOK),
		"db":           string(HealthStatusOK),
		"rpc":          string(HealthStatusOK),
		"llm":          string(HealthStatusOK),
		"peers":        string(HealthStatusOK),
		"chain_worker": string(HealthStatusOK),
		"listener_lag": string(HealthStatusOK),
		"checked_at":   time.Now().UTC().UnixMilli(),
	}, nil
}

func (m *MockPorts) GetNode(_ context.Context) (map[string]any, error) {
	return map[string]any{
		"nodeId":       "node-mock-01",
		"operatorAddr": "0x1111111111111111111111111111111111111111",
		"ownerAddr":    "0x2222222222222222222222222222222222222222",
		"keyVersion":   1,
		"registered":   true,
	}, nil
}

func (m *MockPorts) RegisterNode(_ context.Context, actor string, req map[string]any) (map[string]any, error) {
	return map[string]any{"status": "registered", "actor": actor, "request": req}, nil
}

func (m *MockPorts) UpdateNode(_ context.Context, actor string, req map[string]any) (map[string]any, error) {
	return map[string]any{"status": "updated", "actor": actor, "request": req}, nil
}

func (m *MockPorts) FreezeNode(_ context.Context, actor string, req map[string]any) (map[string]any, error) {
	return map[string]any{"status": "frozen", "actor": actor, "request": req}, nil
}

func (m *MockPorts) GetSettings(_ context.Context) (map[string]any, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]any, len(m.settings))
	for k, v := range m.settings {
		out[k] = v
	}
	return out, nil
}

func (m *MockPorts) UpdateSettings(_ context.Context, _ string, req map[string]any) (map[string]any, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, v := range req {
		m.settings[k] = v
	}
	return m.settings, nil
}

func (m *MockPorts) TestLLM(_ context.Context, _ string, req map[string]any) (map[string]any, error) {
	provider, _ := req["provider"].(string)
	if provider == "" {
		provider = "ollama"
	}
	model, _ := req["model"].(string)
	if model == "" {
		model = "llama3.1:8b"
	}
	endpoint, _ := req["baseUrl"].(string)
	if endpoint == "" {
		endpoint = "http://ollama:11434/v1"
	}
	return map[string]any{
		"ok":         true,
		"status":     "ok",
		"httpStatus": 200,
		"latencyMs":  12,
		"provider":   provider,
		"endpoint":   endpoint,
		"model":      model,
		"models":     []string{model},
		"modelFound": true,
	}, nil
}

func (m *MockPorts) ListOfficers(_ context.Context) (map[string]any, error) {
	return map[string]any{"officers": []any{}}, nil
}

func (m *MockPorts) UpdateOfficers(_ context.Context, actor string, req map[string]any) (map[string]any, error) {
	return map[string]any{"status": "updated", "actor": actor, "officers": req["officers"]}, nil
}

func (m *MockPorts) ImportService(_ context.Context, _ string, req map[string]any) (map[string]any, error) {
	return map[string]any{"preview": true, "tools": []any{}, "source": req["source"]}, nil
}

func (m *MockPorts) ConfirmImport(_ context.Context, _ string, req map[string]any) (map[string]any, error) {
	return map[string]any{"status": "imported", "selection": req["selection"]}, nil
}

func (m *MockPorts) DiscoverServices(_ context.Context, _ string, _ map[string]any) (map[string]any, error) {
	return map[string]any{"candidates": []any{}}, nil
}

func (m *MockPorts) ResyncService(_ context.Context, _, serviceID string) (map[string]any, error) {
	return map[string]any{"serviceId": serviceID, "status": "resynced"}, nil
}

func (m *MockPorts) SetServiceAuth(_ context.Context, _, serviceID string, req map[string]any) (map[string]any, error) {
	return map[string]any{"service_id": serviceID, "auth": map[string]any{"kind": req["kind"]}}, nil
}

func (m *MockPorts) ListTools(_ context.Context, dataClass, agentAllowed string) (map[string]any, error) {
	return map[string]any{"tools": []any{}, "class": dataClass, "agent": agentAllowed}, nil
}

func (m *MockPorts) UpdateTool(_ context.Context, _, toolID string, req map[string]any) (map[string]any, error) {
	return map[string]any{"toolId": toolID, "updated": req}, nil
}

func (m *MockPorts) TestTool(_ context.Context, _, toolID string, _ map[string]any) (map[string]any, error) {
	return map[string]any{"toolId": toolID, "status": 200, "ms": 12, "preview": `{"ok":true}`}, nil
}

func (m *MockPorts) ListPeers(_ context.Context) (map[string]any, error) {
	return map[string]any{"peers": []any{}}, nil
}

func (m *MockPorts) PairPeer(_ context.Context, _ string, req map[string]any) (map[string]any, error) {
	return map[string]any{"status": "pairing_requested", "request": req}, nil
}

func (m *MockPorts) ConfirmPeer(_ context.Context, _, peerWallet string, _ map[string]any) (map[string]any, error) {
	return map[string]any{"peer": peerWallet, "status": "trusted"}, nil
}

func (m *MockPorts) RevokePeer(_ context.Context, _, peerWallet string, _ map[string]any) (map[string]any, error) {
	return map[string]any{"peer": peerWallet, "status": "revoked"}, nil
}

func (m *MockPorts) ListDirectory(_ context.Context) (map[string]any, error) {
	return map[string]any{"nodes": []any{}, "stale": false}, nil
}

func (m *MockPorts) ListTemplates(_ context.Context) (map[string]any, error) {
	return map[string]any{"templates": []any{}}, nil
}

func (m *MockPorts) CreateTemplate(_ context.Context, _ string, req map[string]any) (map[string]any, error) {
	return map[string]any{"templateId": "tpl-001", "version": 1, "name": req["name"]}, nil
}

func (m *MockPorts) ListTemplateVersions(_ context.Context, templateID string) (map[string]any, error) {
	return map[string]any{"templateId": templateID, "versions": []any{}}, nil
}

func (m *MockPorts) CreateTemplateVersion(_ context.Context, _, templateID string, _ map[string]any) (map[string]any, error) {
	return map[string]any{"templateId": templateID, "version": 2}, nil
}

func (m *MockPorts) ListAgreements(_ context.Context, status, counterparty, page string) (map[string]any, error) {
	return map[string]any{"agreements": []any{}, "status": status, "counterparty": counterparty, "page": page}, nil
}

func (m *MockPorts) GetAgreement(_ context.Context, agreementID string) (map[string]any, error) {
	return map[string]any{"agreementId": agreementID, "status": "Active"}, nil
}

func (m *MockPorts) CreateAgreementDraft(_ context.Context, _ string, req map[string]any) (map[string]any, error) {
	return map[string]any{"draftId": "draft-001", "status": "Draft", "terms": req["terms"]}, nil
}

func (m *MockPorts) ProposeAgreement(_ context.Context, _ string, _ map[string]any) (map[string]any, error) {
	return map[string]any{"agreementId": "ag-001", "status": "Proposed"}, nil
}

func (m *MockPorts) DecideAgreement(_ context.Context, _, agreementID string, req map[string]any) (map[string]any, error) {
	return map[string]any{"agreementId": agreementID, "decision": req["decision"]}, nil
}

func (m *MockPorts) WithdrawAgreement(_ context.Context, _, agreementID string, _ map[string]any) (map[string]any, error) {
	return map[string]any{"agreementId": agreementID, "status": "Cancelled"}, nil
}

func (m *MockPorts) RequestCancelAgreement(_ context.Context, _, agreementID string, _ map[string]any) (map[string]any, error) {
	return map[string]any{"agreementId": agreementID, "status": "CancellationRequested"}, nil
}

func (m *MockPorts) RequestChangeAgreement(_ context.Context, _, agreementID string, req map[string]any) (map[string]any, error) {
	return map[string]any{"agreementId": agreementID, "comment": req["comment"]}, nil
}

func (m *MockPorts) SetAgreementLore(_ context.Context, _, agreementID string, req map[string]any) (map[string]any, error) {
	return map[string]any{"agreementId": agreementID, "loreEnabled": req["enabled"]}, nil
}

func (m *MockPorts) CreateAssignment(_ context.Context, _, agreementID string, _ map[string]any) (map[string]any, error) {
	return map[string]any{"assignmentId": "asg-001", "agreementId": agreementID}, nil
}

func (m *MockPorts) TriggerAssignment(_ context.Context, _, assignmentID string, req map[string]any) (map[string]any, error) {
	return map[string]any{"runId": "run-001", "assignmentId": assignmentID, "mode": req["mode"]}, nil
}

func (m *MockPorts) RemoveAssignment(_ context.Context, _, assignmentID string) (map[string]any, error) {
	return map[string]any{"assignmentId": assignmentID, "removed": true}, nil
}

func (m *MockPorts) ListRuns(_ context.Context, assignmentID string) (map[string]any, error) {
	return map[string]any{"runs": []any{}, "assignment": assignmentID}, nil
}

func (m *MockPorts) GetRun(_ context.Context, runID string) (map[string]any, error) {
	return map[string]any{"runId": runID, "status": "Succeeded", "trace": []any{}}, nil
}

func (m *MockPorts) ListApprovals(_ context.Context) (map[string]any, error) {
	return map[string]any{"items": []any{}, "total": 0}, nil
}

func (m *MockPorts) GetApproval(_ context.Context, reportID string) (map[string]any, error) {
	return map[string]any{"reportId": reportID, "status": "PendingApproval", "format": "json", "summary": "{}"}, nil
}

func (m *MockPorts) SubmitApprovalDecision(_ context.Context, actor, reportID string, req map[string]any) (map[string]any, error) {
	return map[string]any{"reportId": reportID, "officer": actor, "decision": req["decision"]}, nil
}

func (m *MockPorts) ListOutbox(_ context.Context) (map[string]any, error) {
	return map[string]any{"envelopes": []any{}}, nil
}

func (m *MockPorts) RetryOutbox(_ context.Context, _, envelopeID string) (map[string]any, error) {
	return map[string]any{"envelopeId": envelopeID, "status": "Pending"}, nil
}

func (m *MockPorts) ListInbound(_ context.Context) (map[string]any, error) {
	return map[string]any{"reports": []any{}}, nil
}

func (m *MockPorts) GetInbound(_ context.Context, reportID string) (map[string]any, error) {
	return map[string]any{"reportId": reportID, "status": "Verified"}, nil
}

func (m *MockPorts) PreviewInbound(_ context.Context, _, reportID string) (map[string]any, error) {
	return map[string]any{"reportId": reportID, "format": "json", "content": map[string]any{}}, nil
}
func (m *MockPorts) DownloadInbound(_ context.Context, _, reportID string) (map[string]any, error) {
	return map[string]any{"reportId": reportID, "format": "json", "content": map[string]any{}}, nil
}

func (m *MockPorts) DisputeInbound(_ context.Context, _, reportID string, _ map[string]any) (map[string]any, error) {
	return map[string]any{"reportId": reportID, "status": "Disputed"}, nil
}

func (m *MockPorts) AddInboundLore(_ context.Context, _, reportID string) (map[string]any, error) {
	return map[string]any{"reportId": reportID, "loreStatus": "InLore"}, nil
}

func (m *MockPorts) RemoveInboundLore(_ context.Context, _, reportID string) (map[string]any, error) {
	return map[string]any{"reportId": reportID, "loreStatus": "Confirmed"}, nil
}

func (m *MockPorts) SearchInboundLore(_ context.Context, _ string) (map[string]any, error) {
	return map[string]any{"chunks": []any{}}, nil
}

func (m *MockPorts) ListLinks(_ context.Context) (map[string]any, error) {
	return map[string]any{"links": []any{}}, nil
}

func (m *MockPorts) CreateLink(_ context.Context, _ string, _ map[string]any) (map[string]any, error) {
	return map[string]any{"linkId": "lnk-001", "status": "Proposed"}, nil
}

func (m *MockPorts) DecideLink(_ context.Context, _, linkID string, req map[string]any) (map[string]any, error) {
	return map[string]any{"linkId": linkID, "decision": req["decision"]}, nil
}

func (m *MockPorts) GrantLink(_ context.Context, _, linkID string, _ map[string]any) (map[string]any, error) {
	return map[string]any{"linkId": linkID, "status": "Active"}, nil
}

func (m *MockPorts) RevokeLink(_ context.Context, _, linkID string, _ map[string]any) (map[string]any, error) {
	return map[string]any{"linkId": linkID, "status": "Revoked"}, nil
}

func (m *MockPorts) PendingJobs(_ context.Context, _ string, _ uint, _ int, summary bool) (map[string]any, error) {
	if summary {
		return map[string]any{"pending_count": 0}, nil
	}
	return map[string]any{"pending_count": 0, "jobs": []any{}, "next_before": 0}, nil
}

func (m *MockPorts) ListJobs(_ context.Context, _, _ string, _ uint, _ int) (map[string]any, error) {
	return map[string]any{"jobs": []any{}}, nil
}

func (m *MockPorts) CreateJob(_ context.Context, _ string, _ map[string]any) (map[string]any, error) {
	return map[string]any{"jobId": "job-001", "status": "Created"}, nil
}

func (m *MockPorts) DecideJob(_ context.Context, _, jobID string, req map[string]any) (map[string]any, error) {
	return map[string]any{"jobId": jobID, "approve": req["approve"]}, nil
}

func (m *MockPorts) QueryEntries(_ context.Context, eventType, actor, agreement, from, to string) (map[string]any, error) {
	var entries []AuditEvent
	if m.auditRec != nil {
		entries = m.auditRec.Events()
	}
	return map[string]any{
		"entries":   entries,
		"filters":   map[string]string{"type": eventType, "actor": actor, "agreement": agreement, "from": from, "to": to},
		"integrity": "ok",
	}, nil
}

func (m *MockPorts) VerifyIntegrity(_ context.Context, _ string, _ map[string]any) (map[string]any, error) {
	return map[string]any{"valid": true, "checkedCount": 0, "firstBrokenIdx": nil}, nil
}

func (m *MockPorts) ExportSigned(_ context.Context, _ string, req map[string]any) (map[string]any, error) {
	format, _ := req["format"].(string)
	if format == "" {
		format = "json"
	}
	return map[string]any{"format": format, "signature": "0xmock-ed25519-sig", "entries": []any{}}, nil
}

func (m *MockPorts) RotateNodeKey(ctx context.Context, actor string, body map[string]any) (map[string]any, error) {
	return map[string]any{"ok": true}, nil
}
func (m *MockPorts) DeregisterNode(ctx context.Context, actor string, body map[string]any) (map[string]any, error) {
	return map[string]any{"ok": true}, nil
}
func (m *MockPorts) Job(ctx context.Context, actor string, id uint) (map[string]any, error) {
	return map[string]any{"ok": true}, nil
}
func (m *MockPorts) CancelJob(ctx context.Context, actor string, id uint) (map[string]any, error) {
	return map[string]any{"ok": true}, nil
}
func (m *MockPorts) AttachScope(ctx context.Context, actor string, peer string, body map[string]any) (map[string]any, error) {
	return map[string]any{"ok": true}, nil
}
func (m *MockPorts) ListPolicies(ctx context.Context) (map[string]any, error) {
	return map[string]any{"ok": true}, nil
}
func (m *MockPorts) PutPolicy(ctx context.Context, actor string, body map[string]any) (map[string]any, error) {
	return map[string]any{"ok": true}, nil
}
func (m *MockPorts) DeletePolicy(ctx context.Context, actor string, id uint) (map[string]any, error) {
	return map[string]any{"ok": true}, nil
}

func (m *MockPorts) Overview(context.Context) (map[string]any, error) { return map[string]any{}, nil }
func (m *MockPorts) ListAssignments(context.Context) (map[string]any, error) {
	return map[string]any{"assignments": []any{}}, nil
}
func (m *MockPorts) LinkCapabilities(context.Context, string) (map[string]any, error) {
	return map[string]any{"link_scope_v2": false}, nil
}
func (m *MockPorts) TemplateWorkspace(context.Context, string, map[string]any) (map[string]any, error) {
	return map[string]any{"items": []any{}}, nil
}
