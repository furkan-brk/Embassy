// The embassyctl command line: status, runs, outbox, audit, backup and
// export check.

package embassy

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/mcp"
)

// runVerifyExport checks an export bundle offline (F-STO-09): Ed25519
// signature, content hash, and every exported entry's hash and links. No
// node is contacted. Exit 3 = invalid, 2 = usage / unreadable file.
func runVerifyExport(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("embassyctl audit verify-export", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fileFlag := fs.String("file", "", "Export file written by 'audit export --out'")
	pubFlag := fs.String("pubkey", "", "Expected node Ed25519 public key (base64); strongly recommended")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	raw, err := os.ReadFile(strings.TrimSpace(*fileFlag))
	if err != nil {
		fmt.Fprintf(stderr, "embassyctl audit verify-export: %v\n", err)
		return 2
	}
	var wrapped struct {
		Bundle *embassydb.SignedExport `json:"bundle"`
	}
	var bundle embassydb.SignedExport
	if json.Unmarshal(raw, &wrapped) == nil && wrapped.Bundle != nil {
		bundle = *wrapped.Bundle
	} else if err := json.Unmarshal(raw, &bundle); err != nil {
		fmt.Fprintf(stderr, "embassyctl audit verify-export: not an export bundle: %v\n", err)
		return 2
	}
	var pin []byte
	if p := strings.TrimSpace(*pubFlag); p != "" {
		if pin, err = base64.StdEncoding.DecodeString(p); err != nil {
			fmt.Fprintln(stderr, "embassyctl audit verify-export: --pubkey is not base64")
			return 2
		}
	} else {
		fmt.Fprintln(stderr, "warning: no --pubkey given; the bundle's own key is trusted — compare it with the node's key")
	}
	if err := embassydb.VerifySignedExport(bundle, pin); err != nil {
		fmt.Fprintf(stderr, "embassyctl audit verify-export: INVALID: %v\n", err)
		return 3
	}
	fmt.Fprintf(stdout, "export valid: %d entries (%d..%d), head %s, signed by %s\n", bundle.Manifest.Count,
		bundle.Manifest.FirstIdx, bundle.Manifest.LastIdx, bundle.Manifest.HeadHash, bundle.PublicKey)
	return 0
}

// DefaultAdminMCPURL is the default local node admin JSON-RPC endpoint.
const DefaultAdminMCPURL = "https://localhost:8443/admin/mcp"

// CtlConfig holds connection parameters for the embassyctl operator CLI
// (Plan §8 F-GW-09).
type CtlConfig struct {
	AdminURL   string
	AdminToken string
	HTTPClient *http.Client
	JSONOutput bool
}

// ConfigFromCtlEnv populates CtlConfig from environment variables.
func ConfigFromCtlEnv() CtlConfig {
	url := strings.TrimSpace(os.Getenv("EMBASSY_ADMIN_URL"))
	if url == "" {
		url = DefaultAdminMCPURL
	}
	return CtlConfig{
		AdminURL:   normalizeAdminURL(url),
		AdminToken: strings.TrimSpace(os.Getenv("MCP_ADMIN_TOKEN")),
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func normalizeAdminURL(raw string) string {
	u := strings.TrimRight(strings.TrimSpace(raw), "/")
	if u == "" {
		return DefaultAdminMCPURL
	}
	if !strings.HasSuffix(u, "/admin/mcp") {
		u += "/admin/mcp"
	}
	return u
}

// RunCLI executes one embassyctl invocation against /admin/mcp and returns the
// process exit code (0 on success, non-zero on error).
//
// Supported commands (Plan §8 F-GW-09):
//   - embassyctl status
//   - embassyctl reports [--state <state>] [--id <report_id>]
//   - embassyctl outbox retry <report_id>
//   - embassyctl audit verify [--from <idx>] [--to <idx>]
//   - embassyctl audit export [--format json|csv] [--from <idx>] [--to <idx>] [--out <file>]
//   - embassyctl backup [--dest <path>]
//   - embassyctl restore <src_path>
//
// Approval is intentionally absent: Admin/Operator cannot approve reports
// (ADR-K01, K-14).
func RunCLI(ctx context.Context, args []string, cfg CtlConfig, stdout, stderr io.Writer) int {
	globalFlags := flag.NewFlagSet("embassyctl", flag.ContinueOnError)
	globalFlags.SetOutput(stderr)
	urlFlag := globalFlags.String("url", cfg.AdminURL, "Admin MCP JSON-RPC URL (or EMBASSY_ADMIN_URL)")
	tokenFlag := globalFlags.String("token", cfg.AdminToken, "Admin bearer token (or MCP_ADMIN_TOKEN)")
	jsonFlag := globalFlags.Bool("json", cfg.JSONOutput, "Emit raw JSON output")

	if err := globalFlags.Parse(args); err != nil {
		return 2
	}
	rest := globalFlags.Args()
	if len(rest) == 0 {
		printUsage(stderr)
		return 2
	}

	cfg.AdminURL = normalizeAdminURL(*urlFlag)
	cfg.AdminToken = strings.TrimSpace(*tokenFlag)
	cfg.JSONOutput = *jsonFlag
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 30 * time.Second}
	}

	subcmd := strings.ToLower(strings.TrimSpace(rest[0]))
	subArgs := rest[1:]

	switch subcmd {
	case "approve", "approve_report":
		fmt.Fprintln(stderr, "ADMIN_CANNOT_APPROVE: approve command is forbidden in embassyctl (ADR-K01 / K-14: Admin/Operator cannot approve reports; an Officer must sign via dashboard or mobile).")
		return 2

	case "status":
		return runStatusCmd(ctx, subArgs, cfg, stdout, stderr)

	case "reports":
		return runReportsCmd(ctx, subArgs, cfg, stdout, stderr)

	case "outbox":
		return runOutboxCmd(ctx, subArgs, cfg, stdout, stderr)

	case "audit":
		return runAuditCmd(ctx, subArgs, cfg, stdout, stderr)

	case "backup":
		return runBackupCmd(ctx, subArgs, cfg, stdout, stderr)

	case "restore":
		return runRestoreCmd(ctx, subArgs, cfg, stdout, stderr)

	case "help", "-h", "--help":
		printUsage(stdout)
		return 0

	default:
		fmt.Fprintf(stderr, "embassyctl: unknown command %q\n", subcmd)
		printUsage(stderr)
		return 2
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage: embassyctl [--url URL] [--token TOKEN] [--json] <command> [args]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Commands:")
	fmt.Fprintln(w, "  status                                  Show node runner, report, and outbox status")
	fmt.Fprintln(w, "  reports [--state STATE] [--id ID]       List reports or inspect a single report")
	fmt.Fprintln(w, "  outbox retry <report_id>                Requeue a dead report in the delivery outbox")
	fmt.Fprintln(w, "  audit verify [--from IDX] [--to IDX]    Verify hash-chain audit integrity")
	fmt.Fprintln(w, "  audit export [--format json|csv] [--out FILE]  Export signed audit trail")
	fmt.Fprintln(w, "  backup [--dest FILE]                    Create an atomic state backup snapshot")
	fmt.Fprintln(w, "  restore <src_file>                      Restore state from a backup and print gap report")
}

func runStatusCmd(ctx context.Context, args []string, cfg CtlConfig, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("embassyctl status", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonFlag := fs.Bool("json", cfg.JSONOutput, "Emit raw JSON output")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	cfg.JSONOutput = *jsonFlag

	text, err := callAdminMCPTool(ctx, cfg, ToolRunnerStatus, map[string]any{})
	if err != nil {
		fmt.Fprintf(stderr, "embassyctl status: %v\n", err)
		return 1
	}
	if cfg.JSONOutput {
		fmt.Fprintln(stdout, text)
		return 0
	}
	var st struct {
		Assignments     int    `json:"assignments"`
		Reports         int    `json:"reports"`
		PendingApproval int    `json:"pending_approval"`
		Rejected        int    `json:"rejected"`
		Outbox          int    `json:"outbox"`
		Delivered       int    `json:"delivered"`
		Dead            int    `json:"dead"`
		Provider        string `json:"provider"`
		Model           string `json:"model"`
		RunnerEnabled   bool   `json:"runner_enabled"`
	}
	if err := json.Unmarshal([]byte(text), &st); err != nil {
		fmt.Fprintln(stdout, text)
		return 0
	}
	fmt.Fprintf(stdout, "Runner Enabled : %v (provider=%s model=%s)\n", st.RunnerEnabled, st.Provider, st.Model)
	fmt.Fprintf(stdout, "Assignments    : %d\n", st.Assignments)
	fmt.Fprintf(stdout, "Reports        : %d (pending_approval=%d, outbox=%d, delivered=%d, dead=%d, rejected=%d)\n",
		st.Reports, st.PendingApproval, st.Outbox, st.Delivered, st.Dead, st.Rejected)
	return 0
}

func runReportsCmd(ctx context.Context, args []string, cfg CtlConfig, stdout, stderr io.Writer) int {
	if len(args) > 0 && strings.EqualFold(args[0], "approve") {
		fmt.Fprintln(stderr, "ADMIN_CANNOT_APPROVE: reports approve is forbidden in embassyctl (ADR-K01 / K-14).")
		return 2
	}
	if len(args) >= 2 && strings.EqualFold(args[0], "get") {
		return fetchSingleReport(ctx, strings.TrimSpace(args[1]), cfg, stdout, stderr)
	}

	fs := flag.NewFlagSet("embassyctl reports", flag.ContinueOnError)
	fs.SetOutput(stderr)
	stateFlag := fs.String("state", "", "Filter reports by state (pending_approval, approved, delivering, delivered, rejected, dead)")
	idFlag := fs.String("id", "", "Fetch full detail for one report ID")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if strings.TrimSpace(*idFlag) != "" {
		return fetchSingleReport(ctx, strings.TrimSpace(*idFlag), cfg, stdout, stderr)
	}

	toolArgs := map[string]any{}
	if s := strings.TrimSpace(*stateFlag); s != "" {
		toolArgs["state"] = s
	}
	text, err := callAdminMCPTool(ctx, cfg, ToolListReports, toolArgs)
	if err != nil {
		fmt.Fprintf(stderr, "embassyctl reports: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, text)
	return 0
}

func fetchSingleReport(ctx context.Context, reportID string, cfg CtlConfig, stdout, stderr io.Writer) int {
	if reportID == "" {
		fmt.Fprintln(stderr, "embassyctl reports: report_id is required")
		return 2
	}
	text, err := callAdminMCPTool(ctx, cfg, ToolGetReport, map[string]any{"report_id": reportID})
	if err != nil {
		fmt.Fprintf(stderr, "embassyctl reports get: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, text)
	return 0
}

func runOutboxCmd(ctx context.Context, args []string, cfg CtlConfig, stdout, stderr io.Writer) int {
	if len(args) < 1 || !strings.EqualFold(args[0], "retry") {
		fmt.Fprintln(stderr, "Usage: embassyctl outbox retry <report_id>")
		return 2
	}
	fs := flag.NewFlagSet("embassyctl outbox retry", flag.ContinueOnError)
	fs.SetOutput(stderr)
	idFlag := fs.String("id", "", "Report ID to retry")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	reportID := strings.TrimSpace(*idFlag)
	if reportID == "" && fs.NArg() > 0 {
		reportID = strings.TrimSpace(fs.Arg(0))
	}
	if reportID == "" {
		fmt.Fprintln(stderr, "embassyctl outbox retry: report_id is required")
		return 2
	}
	text, err := callAdminMCPTool(ctx, cfg, ToolRetryReport, map[string]any{"report_id": reportID})
	if err != nil {
		fmt.Fprintf(stderr, "embassyctl outbox retry: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, text)
	return 0
}

func runAuditCmd(ctx context.Context, args []string, cfg CtlConfig, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "Usage: embassyctl audit <verify|export|verify-export> [flags]")
		return 2
	}
	action := strings.ToLower(strings.TrimSpace(args[0]))
	switch action {
	case "verify":
		fs := flag.NewFlagSet("embassyctl audit verify", flag.ContinueOnError)
		fs.SetOutput(stderr)
		fromFlag := fs.String("from", "", "Start audit entry index")
		toFlag := fs.String("to", "", "End audit entry index")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		toolArgs := map[string]any{}
		if f := strings.TrimSpace(*fromFlag); f != "" {
			toolArgs["from"] = f
		}
		if t := strings.TrimSpace(*toFlag); t != "" {
			toolArgs["to"] = t
		}
		text, err := callAdminMCPTool(ctx, cfg, ToolAuditVerify, toolArgs)
		if err != nil {
			fmt.Fprintf(stderr, "embassyctl audit verify: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, text)
		// Exit 3 when the chain does not verify, so scripts and cron catch it.
		var res struct {
			Valid *bool `json:"valid"`
		}
		if json.Unmarshal([]byte(text), &res) == nil && res.Valid != nil && !*res.Valid {
			fmt.Fprintln(stderr, "embassyctl audit verify: the audit chain does NOT verify")
			return 3
		}
		return 0

	case "verify-export":
		return runVerifyExport(args[1:], stdout, stderr)

	case "export":
		fs := flag.NewFlagSet("embassyctl audit export", flag.ContinueOnError)
		fs.SetOutput(stderr)
		formatFlag := fs.String("format", "json", "Export format (json or csv)")
		fromFlag := fs.String("from", "", "Start audit entry index")
		toFlag := fs.String("to", "", "End audit entry index")
		outFlag := fs.String("out", "", "Optional output file path")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		toolArgs := map[string]any{
			"format": strings.ToLower(strings.TrimSpace(*formatFlag)),
		}
		if f := strings.TrimSpace(*fromFlag); f != "" {
			toolArgs["from"] = f
		}
		if t := strings.TrimSpace(*toFlag); t != "" {
			toolArgs["to"] = t
		}
		text, err := callAdminMCPTool(ctx, cfg, ToolAuditExport, toolArgs)
		if err != nil {
			fmt.Fprintf(stderr, "embassyctl audit export: %v\n", err)
			return 1
		}
		if outPath := strings.TrimSpace(*outFlag); outPath != "" {
			if err := os.WriteFile(outPath, []byte(text+"\n"), 0o600); err != nil {
				fmt.Fprintf(stderr, "embassyctl audit export: write %s: %v\n", outPath, err)
				return 1
			}
		}
		fmt.Fprintln(stdout, text)
		return 0

	default:
		fmt.Fprintf(stderr, "embassyctl audit: unknown subcommand %q (want verify or export)\n", action)
		return 2
	}
}

func runBackupCmd(ctx context.Context, args []string, cfg CtlConfig, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("embassyctl backup", flag.ContinueOnError)
	fs.SetOutput(stderr)
	destFlag := fs.String("dest", "", "Destination backup snapshot path")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	dest := strings.TrimSpace(*destFlag)
	if dest == "" && fs.NArg() > 0 {
		dest = strings.TrimSpace(fs.Arg(0))
	}
	if dest == "" {
		dest = "embassy-backup.json"
	}
	text, err := callAdminMCPTool(ctx, cfg, ToolBackup, map[string]any{"dest": dest})
	if err != nil {
		fmt.Fprintf(stderr, "embassyctl backup: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, text)
	return 0
}

func runRestoreCmd(ctx context.Context, args []string, cfg CtlConfig, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("embassyctl restore", flag.ContinueOnError)
	fs.SetOutput(stderr)
	srcFlag := fs.String("src", "", "Source backup snapshot path")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	src := strings.TrimSpace(*srcFlag)
	if src == "" && fs.NArg() > 0 {
		src = strings.TrimSpace(fs.Arg(0))
	}
	if src == "" {
		fmt.Fprintln(stderr, "embassyctl restore: source backup path is required")
		return 2
	}
	text, err := callAdminMCPTool(ctx, cfg, ToolRestore, map[string]any{"src": src})
	if err != nil {
		fmt.Fprintf(stderr, "embassyctl restore: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, text)
	return 0
}

// callAdminMCPTool invokes a single tool on /admin/mcp using MCP JSON-RPC 2.0
// (method: "tools/call") and returns the text payload or an error.
func callAdminMCPTool(ctx context.Context, cfg CtlConfig, toolName string, arguments map[string]any) (string, error) {
	if arguments == nil {
		arguments = map[string]any{}
	}
	rpcReq := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      toolName,
			"arguments": arguments,
		},
	}
	rawBody, err := json.Marshal(rpcReq)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.AdminURL, bytes.NewReader(rawBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if cfg.AdminToken != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.AdminToken)
	}

	resp, err := cfg.HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}

	var rpcResp struct {
		Result *mcp.CallResult `json:"result,omitempty"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error,omitempty"`
	}
	if err := json.Unmarshal(respBytes, &rpcResp); err != nil {
		return "", fmt.Errorf("invalid JSON-RPC response: %w", err)
	}
	if rpcResp.Error != nil {
		return "", fmt.Errorf("JSON-RPC error %d: %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}
	if rpcResp.Result == nil || len(rpcResp.Result.Content) == 0 {
		return "", fmt.Errorf("empty tool result from /admin/mcp")
	}
	text := rpcResp.Result.Content[0].Text
	if rpcResp.Result.IsError {
		return "", fmt.Errorf("%s", text)
	}
	return text, nil
}
