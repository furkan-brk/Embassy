// Accepts the short method names of the admin JSON-RPC endpoint and turns
// them into MCP calls.

package gateway

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/shared/pkg/mcp"
)

// NewAdminMCPFacade creates the /admin/mcp JSON-RPC 2.0 HTTP handler (Plan §6.1
// & §8 F-GW-09). It wraps an embassy.AdminHandler configured for production or
// development mode (hiding and blocking approve_report in production per K-14),
// wires audit verify/export and audit trail recording to the gateway ports, and
// accepts both standard MCP JSON-RPC calls (tools/list, tools/call) and Plan
// §6.1 dot-method aliases (node.health, approvals.list, outbox.retry,
// assignments.list, runs.trigger, audit.verify, audit.export).
func NewAdminMCPFacade(admin *embassy.AdminHandler, ports *Ports, audit AuditSink, prodMode bool) http.Handler {
	if admin != nil {
		admin.SetProductionMode(prodMode)
		admin.EnableMaintenanceTools(true)
		admin.SetAuditRecorder(func(ctx context.Context, eventType string, refs map[string]string) {
			if audit == nil {
				return
			}
			audit.RecordAudit(ctx, AuditEvent{
				EventType:   eventType,
				Actor:       "admin-mcp",
				PayloadRefs: refs,
			})
		})
		if ports != nil && ports.Audit != nil {
			admin.SetAuditHandlers(
				func(ctx context.Context, args map[string]any) (any, error) {
					return ports.Audit.VerifyIntegrity(ctx, "admin-mcp", args)
				},
				func(ctx context.Context, args map[string]any) (any, error) {
					return ports.Audit.ExportSigned(ctx, "admin-mcp", args)
				},
			)
		}
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			WriteCatalogError(w, r, ErrCodeBadRequest)
			return
		}
		if admin == nil {
			writeJSON(w, http.StatusOK, map[string]any{
				"jsonrpc": "2.0",
				"id":      1,
				"result":  map[string]any{"status": "ok"},
			})
			return
		}

		body, err := io.ReadAll(io.LimitReader(r.Body, DefaultMaxBodyBytes))
		if err != nil {
			WriteCatalogError(w, r, ErrCodeBadRequest)
			return
		}

		// Translate Plan §6.1 shorthand JSON-RPC method names (e.g.
		// "node.health", "outbox.retry") into standard MCP "tools/call"
		// requests so both embassyctl/TUI (MCP protocol) and direct JSON-RPC
		// callers share the exact same AdminHandler implementation.
		body = normalizeAdminJSONRPC(body)

		resp := mcp.HandleRaw(r.Context(), body, admin)
		if resp == nil {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		writeJSON(w, http.StatusOK, resp)
	})
}

var adminMethodAliases = map[string]string{
	"node.health":       embassy.ToolRunnerStatus,
	"approvals.list":    embassy.ToolListReports,
	"reports.list":      embassy.ToolListReports,
	"reports.get":       embassy.ToolGetReport,
	"outbox.retry":      embassy.ToolRetryReport,
	"assignments.list":  embassy.ToolListAssignments,
	"runs.trigger":      embassy.ToolRunAssignment,
	"audit.verify":      embassy.ToolAuditVerify,
	"audit.export":      embassy.ToolAuditExport,
	"node.backup":       embassy.ToolBackup,
	"node.restore":      embassy.ToolRestore,
	"approvals.approve": embassy.ToolApproveReport,
}

func normalizeAdminJSONRPC(body []byte) []byte {
	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return body
	}
	method, _ := raw["method"].(string)
	toolName, ok := adminMethodAliases[strings.TrimSpace(method)]
	if !ok {
		return body
	}
	args, _ := raw["params"].(map[string]any)
	if args == nil {
		args = map[string]any{}
	}
	raw["method"] = "tools/call"
	raw["params"] = map[string]any{
		"name":      toolName,
		"arguments": args,
	}
	rewritten, err := json.Marshal(raw)
	if err != nil {
		return body
	}
	return rewritten
}
