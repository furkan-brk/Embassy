package mcpbridge

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	pkgcrypto "github.com/agentstore/backend/pkg/crypto"
	"github.com/agentstore/backend/pkg/database"
	"github.com/agentstore/backend/pkg/mcp"
	"github.com/agentstore/backend/pkg/models"
	"github.com/agentstore/backend/pkg/tunnel"
	"gorm.io/gorm"
)

// maxResultChars caps the text returned to the MCP client / model — upstream
// responses can be arbitrarily large and tool results flow into LLM context.
const maxResultChars = 10_000

// maxUpstreamBody caps how much of the upstream response we even read.
const maxUpstreamBody = 256 << 10 // 256 KiB

// SpendGate charges a wallet for tool usage. Two implementations are wired in
// cmd/monolith: chain.CreditsClient (on-chain, when CREDITS_CONTRACT_ADDRESS +
// REGISTRY_PRIVATE_KEY are set) and localSpendGate (DB ledger fallback for
// air-gapped installs).
type SpendGate interface {
	HasEnough(ctx context.Context, wallet string, amount int64) (bool, error)
	// Spend returns a reference for the audit log: a tx hash on-chain, "local"
	// for the DB ledger.
	Spend(ctx context.Context, wallet string, amount int64, reason string) (string, error)
}

// Executor runs MCP tool calls against upstream HTTP APIs.
type Executor struct {
	svc    *Service
	gate   SpendGate
	http   *http.Client
	tunnel *ConnectorHub // optional — connector:// base URLs (v3.19)
}

// NewExecutor wires the tool executor. gate may be nil ONLY when all toolsets
// are free (SpendCost 0) — in practice always pass the local gate as fallback.
func NewExecutor(svc *Service, gate SpendGate) *Executor {
	return &Executor{
		svc:  svc,
		gate: gate,
		http: &http.Client{Timeout: 30 * time.Second},
	}
}

// SetTunnel enables connector:// base URLs (customer-side outbound tunnels).
func (e *Executor) SetTunnel(hub *ConnectorHub) { e.tunnel = hub }

// Call executes toolName from ts with args and returns an MCP CallResult.
// Protocol-level problems (unknown tool, denied spend, upstream failure) are
// reported as IsError results, not Go errors — the model/client should see
// them as tool output it can react to.
func (e *Executor) Call(ctx context.Context, ts *models.ToolSet, defs []models.ToolDef, callerWallet, source, toolName string, args map[string]any) (*mcp.CallResult, error) {
	started := time.Now()

	var def *models.ToolDef
	for i := range defs {
		if defs[i].Name == toolName && defs[i].Status == "active" {
			def = &defs[i]
			break
		}
	}
	if def == nil {
		return mcp.TextResult("unknown or inactive tool: "+toolName, true), nil
	}

	// --- Spend gate: non-owners pay SpendCost per call. -------------------
	charge := ts.OwnerWallet != callerWallet && ts.SpendCost > 0
	if charge {
		if e.gate == nil {
			return mcp.TextResult("tool charging unavailable on this deployment", true), nil
		}
		// Per-toolset credit budget cap (v3.20). Enforced before HasEnough/Spend
		// so a saturated toolset is rejected without touching the caller's
		// wallet — no credits leave on a quota denial.
		exceeded, period, err := quotaExceeded(ctx, ts, ts.SpendCost, started)
		if err != nil {
			e.writeLog(ts, def.Name, callerWallet, source, 0, "error", 0, "", "quota check: "+err.Error(), started)
			return mcp.TextResult("quota check failed: "+err.Error(), true), nil
		}
		if exceeded {
			e.writeLog(ts, def.Name, callerWallet, source, 0, "denied", 0, "", period+" credit quota exceeded", started)
			return mcp.TextResult(fmt.Sprintf("this toolset has reached its %s credit quota — try again later", period), true), nil
		}
		ok, err := e.gate.HasEnough(ctx, callerWallet, ts.SpendCost)
		if err != nil {
			e.writeLog(ts, def.Name, callerWallet, source, 0, "error", 0, "", "spend gate: "+err.Error(), started)
			return mcp.TextResult("credit check failed: "+err.Error(), true), nil
		}
		if !ok {
			e.writeLog(ts, def.Name, callerWallet, source, 0, "denied", ts.SpendCost, "", "insufficient credits", started)
			return mcp.TextResult(fmt.Sprintf("insufficient credits: this tool costs %d credit(s) per call", ts.SpendCost), true), nil
		}
	}

	// --- Build + run the upstream request. --------------------------------
	req, err := e.buildRequest(ctx, ts, def, args)
	if err != nil {
		e.writeLog(ts, def.Name, callerWallet, source, 0, "error", 0, "", err.Error(), started)
		return mcp.TextResult("request build failed: "+err.Error(), true), nil
	}

	var statusCode int
	var body []byte
	if strings.HasPrefix(ts.BaseURL, "connector://") {
		// Tunnelled call — the connector's target allowlist replaces the SSRF
		// guard (the upstream is resolved on the customer's side).
		statusCode, body, err = e.doTunnel(ctx, ts, req)
		if err != nil {
			e.writeLog(ts, def.Name, callerWallet, source, 0, "error", 0, "", err.Error(), started)
			return mcp.TextResult("tunnel call failed: "+err.Error(), true), nil
		}
	} else {
		// Re-validate the final URL — path/query args could try to smuggle a
		// different host via template injection.
		if err := e.svc.guard.check(req.URL.String()); err != nil {
			e.writeLog(ts, def.Name, callerWallet, source, 0, "denied", 0, "", err.Error(), started)
			return mcp.TextResult("target rejected by network policy", true), nil
		}
		resp, err := e.http.Do(req)
		if err != nil {
			e.writeLog(ts, def.Name, callerWallet, source, 0, "error", 0, "", err.Error(), started)
			return mcp.TextResult("upstream call failed: "+err.Error(), true), nil
		}
		defer resp.Body.Close()
		body, _ = io.ReadAll(io.LimitReader(resp.Body, maxUpstreamBody))
		statusCode = resp.StatusCode
	}

	// --- Charge AFTER a completed upstream exchange. 5xx and transport
	// errors are free; 2xx–4xx all count as a served call (a 404 still hit
	// the owner's upstream quota).
	txRef := ""
	cost := int64(0)
	if charge && statusCode < 500 {
		cost = ts.SpendCost
		ref, err := e.gate.Spend(ctx, callerWallet, ts.SpendCost, "tool:"+ts.Slug+"/"+def.Name)
		if err != nil {
			// The call already happened; never fail it retroactively. Log the
			// miss for reconciliation.
			log.Printf("[mcpbridge] spend failed (wallet=%s toolset=%s): %v", callerWallet, ts.Slug, err)
			txRef = "spend-failed"
		} else {
			txRef = ref
		}
	}

	status := "ok"
	isErr := statusCode >= 400
	if isErr {
		status = "error"
	}
	e.writeLog(ts, def.Name, callerWallet, source, statusCode, status, cost, txRef, "", started)

	text := string(body)
	if len(text) > maxResultChars {
		text = text[:maxResultChars] + fmt.Sprintf("\n... [truncated %d bytes]", len(body)-maxResultChars)
	}
	if isErr {
		text = fmt.Sprintf("HTTP %d\n%s", statusCode, text)
	}
	return mcp.TextResult(text, isErr), nil
}

// doTunnel sends the built request through the connector hub. The request URL
// has the shape connector://<id>/<target>/<path>?<query> (buildRequest used
// the raw BaseURL); this converts it to the tunnel wire format.
func (e *Executor) doTunnel(ctx context.Context, ts *models.ToolSet, req *http.Request) (int, []byte, error) {
	if e.tunnel == nil {
		return 0, nil, fmt.Errorf("connector tunnelling not enabled on this deployment")
	}
	connectorID, target, err := parseConnectorBaseURL(ts.BaseURL)
	if err != nil {
		return 0, nil, err
	}

	// Strip "/<target>" — url.Parse put the connector id into Host, so Path
	// is "/<target>/<tool path>".
	path := strings.TrimPrefix(req.URL.Path, "/"+target)
	if path == "" {
		path = "/"
	}
	if q := req.URL.RawQuery; q != "" {
		path += "?" + q
	}

	headers := map[string]string{}
	for k := range req.Header {
		headers[k] = req.Header.Get(k)
	}
	var body []byte
	if req.Body != nil {
		body, _ = io.ReadAll(io.LimitReader(req.Body, tunnel.MaxBodyBytes))
	}

	resp, err := e.tunnel.RoundTrip(ctx, connectorID, &tunnel.Request{
		ID:      newTunnelID(),
		Type:    "http_request",
		Target:  target,
		Method:  req.Method,
		Path:    path,
		Headers: headers,
		Body:    body,
	})
	if err != nil {
		return 0, nil, err
	}
	if resp.Error != "" {
		return 0, nil, fmt.Errorf("connector error: %s", resp.Error)
	}
	respBody := resp.Body
	if len(respBody) > maxUpstreamBody {
		respBody = respBody[:maxUpstreamBody]
	}
	return resp.Status, respBody, nil
}

// buildRequest assembles the upstream HTTP request from the tool definition
// and call arguments, using the x-location convention written by the parser:
// path-template tokens come from same-named args, "body" becomes the JSON
// body, every other declared property becomes a query parameter.
func (e *Executor) buildRequest(ctx context.Context, ts *models.ToolSet, def *models.ToolDef, args map[string]any) (*http.Request, error) {
	var schema struct {
		Properties map[string]map[string]any `json:"properties"`
	}
	if def.InputSchema != "" {
		if err := json.Unmarshal([]byte(def.InputSchema), &schema); err != nil {
			return nil, fmt.Errorf("corrupt input schema: %w", err)
		}
	}

	// Path: replace {param} tokens; required params must be present.
	path := def.PathTemplate
	used := map[string]bool{}
	for name, val := range args {
		token := "{" + name + "}"
		if strings.Contains(path, token) {
			path = strings.ReplaceAll(path, token, url.PathEscape(fmt.Sprintf("%v", val)))
			used[name] = true
		}
	}
	if strings.Contains(path, "{") {
		return nil, fmt.Errorf("missing path parameter(s) in %s", path)
	}

	// Body: the single "body" property, JSON-encoded.
	var bodyReader io.Reader
	contentType := ""
	if bodyVal, ok := args["body"]; ok {
		used["body"] = true
		b, err := json.Marshal(bodyVal)
		if err != nil {
			return nil, fmt.Errorf("encode body: %w", err)
		}
		bodyReader = bytes.NewReader(b)
		contentType = "application/json"
	}

	// Query: remaining args that are declared properties (undeclared args are
	// dropped — never let a model invent query params like ?admin=true unless
	// the spec declared them).
	query := url.Values{}
	for name, val := range args {
		if used[name] {
			continue
		}
		if _, declared := schema.Properties[name]; !declared {
			continue
		}
		query.Set(name, fmt.Sprintf("%v", val))
	}

	fullURL := strings.TrimRight(ts.BaseURL, "/") + "/" + strings.TrimLeft(path, "/")
	if enc := query.Encode(); enc != "" {
		if strings.Contains(fullURL, "?") {
			fullURL += "&" + enc
		} else {
			fullURL += "?" + enc
		}
	}

	req, err := http.NewRequestWithContext(ctx, def.HTTPMethod, fullURL, bodyReader)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "agentstore-mcpbridge/1.0")

	if err := e.applyAuth(req, ts); err != nil {
		return nil, err
	}
	return req, nil
}

// applyAuth decrypts the stored credential and attaches it per the toolset's
// auth config. The credential never leaves this process — tool args cannot
// read or override it.
func (e *Executor) applyAuth(req *http.Request, ts *models.ToolSet) error {
	if ts.AuthType == "" || ts.AuthType == "none" || ts.CredentialEnc == "" {
		return nil
	}
	cred, err := pkgcrypto.Decrypt(ts.CredentialEnc, e.svc.encKey)
	if err != nil {
		return fmt.Errorf("credential decrypt failed (key changed?): %w", err)
	}
	switch ts.AuthType {
	case "bearer":
		req.Header.Set("Authorization", "Bearer "+cred)
	case "basic":
		// Credential stored as "user:password".
		req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(cred)))
	case "api_key":
		name := ts.AuthParamName
		if name == "" {
			name = "X-API-Key"
		}
		if ts.AuthLocation == "query" {
			q := req.URL.Query()
			q.Set(name, cred)
			req.URL.RawQuery = q.Encode()
		} else {
			req.Header.Set(name, cred)
		}
	}
	return nil
}

// writeLog appends one audit row. Synchronous + best-effort: a failed audit
// write must not fail the tool call, but we never fire-and-forget goroutines
// for DB writes (t.Cleanup race — see CLAUDE.md Established Patterns).
func (e *Executor) writeLog(ts *models.ToolSet, tool, wallet, source string, httpStatus int, status string, cost int64, txRef, errMsg string, started time.Time) {
	if database.DB == nil {
		return
	}
	row := models.ToolCallLog{
		ToolSetID:    ts.ID,
		ToolSetSlug:  ts.Slug,
		ToolName:     tool,
		CallerWallet: wallet,
		Source:       source,
		HTTPStatus:   httpStatus,
		Status:       status,
		CreditCost:   cost,
		SpendTxRef:   txRef,
		Error:        errMsg,
		DurationMs:   time.Since(started).Milliseconds(),
	}
	if err := database.DB.Create(&row).Error; err != nil {
		log.Printf("[mcpbridge] audit log write failed: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Local (air-gap) spend gate — DB ledger fallback when no credits contract is
// configured. Mirrors services/agent appendLedgerTx: row-locked balance check,
// atomic deduct + CreditTransaction + CreditLedgerEntry in one transaction.
// ---------------------------------------------------------------------------

// LocalSpendGate charges the User.Credits DB balance.
type LocalSpendGate struct{}

// HasEnough reads the local balance.
func (LocalSpendGate) HasEnough(ctx context.Context, wallet string, amount int64) (bool, error) {
	var user models.User
	if err := database.DB.WithContext(ctx).
		Where("wallet_address = ?", wallet).First(&user).Error; err != nil {
		return false, fmt.Errorf("user not found")
	}
	return user.Credits >= amount, nil
}

// Spend atomically deducts amount and writes ledger rows. Returns "local" as
// the audit reference.
func (LocalSpendGate) Spend(ctx context.Context, wallet string, amount int64, reason string) (string, error) {
	err := database.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.Set("gorm:query_option", "FOR UPDATE").
			Where("wallet_address = ?", wallet).First(&user).Error; err != nil {
			return fmt.Errorf("user not found: %w", err)
		}
		newBalance := user.Credits - amount
		if newBalance < 0 {
			return fmt.Errorf("insufficient credits: have %d, need %d", user.Credits, amount)
		}
		if err := tx.Model(&models.User{}).Where("wallet_address = ?", wallet).
			UpdateColumn("credits", gorm.Expr("credits - ?", amount)).Error; err != nil {
			return err
		}
		if err := tx.Create(&models.CreditTransaction{
			Wallet: wallet,
			Type:   "tool_call",
			Amount: -amount,
			Action: "spend",
		}).Error; err != nil {
			return err
		}
		nodeRef := reason
		return tx.Create(&models.CreditLedgerEntry{
			UserWallet:   wallet,
			Delta:        -amount,
			BalanceAfter: newBalance,
			ActionType:   "tool_call",
			NodeRef:      &nodeRef,
		}).Error
	})
	if err != nil {
		return "", err
	}
	return "local", nil
}
