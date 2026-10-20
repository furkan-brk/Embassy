package mcpbridge

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	pkgcrypto "github.com/agenttale/shared/pkg/crypto"
	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/mcp"
	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
	svc  *Service
	gate SpendGate
	http *http.Client
	lore LoreBridge
}

// LoreBridge dispatches a KindLore toolset's tool calls to the Lore service.
// Implemented by an adapter over lore.Service (monolith, in-process); nil in
// deployments without the Lore service, where a KindLore call reports an error.
type LoreBridge interface {
	Search(ctx context.Context, wallet, slug, query string, topK int) (string, error)
	ListDocuments(ctx context.Context, wallet, slug string) (string, error)
}

// SetLoreBridge wires the Lore service into KindLore toolset execution.
func (e *Executor) SetLoreBridge(b LoreBridge) { e.lore = b }

// NewExecutor wires the tool executor. gate may be nil ONLY when all toolsets
// are free (SpendCost 0) — in practice always pass the local gate as fallback.
func NewExecutor(svc *Service, gate SpendGate) *Executor {
	return &Executor{
		svc:  svc,
		gate: gate,
		http: &http.Client{Timeout: 30 * time.Second},
	}
}

// Call executes toolName from ts with args and returns an MCP CallResult.
// Protocol-level problems (unknown tool, denied spend, upstream failure) are
// reported as IsError results, not Go errors — the model/client should see
// them as tool output it can react to.
// agentID scopes the call to one agent's grant (0 = no agent context, the
// pre-grant behaviour every existing caller relies on).
func (e *Executor) Call(ctx context.Context, ts *models.ToolSet, defs []models.ToolDef, callerWallet, source, toolName string, args map[string]any, agentID uint) (*mcp.CallResult, error) {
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

	// A tool outside the toolset's allow-list is refused before the quota and
	// spend gate: the caller must not burn credits on a call we won't make.
	if !toolEnabled(ts, def.Name) {
		return mcp.TextResult(ErrToolNotEnabled.Error()+": "+toolName, true), nil
	}

	// Agent authority (v3.67). A separate layer from the toolset allow-list
	// above — both must pass, neither relaxes the other. Refused here, before
	// the quota and spend gate, so an unauthorised agent burns nothing.
	if agentID > 0 {
		grant, gerr := e.svc.GetAgentGrant(callerWallet, agentID, ts.ID)
		if gerr != nil {
			return mcp.TextResult("agent authorization check failed: "+gerr.Error(), true), nil
		}
		if grant == nil || !grant.Enabled {
			return mcp.TextResult("agent not authorized for this toolset", true), nil
		}
		if !CanCallTool(ts, grant, def.Name) {
			return mcp.TextResult("agent not authorized for tool: "+toolName, true), nil
		}
	}

	// --- Spend gate: non-owners pay SpendCost per call. -------------------
	charge := ts.OwnerWallet != callerWallet && ts.SpendCost > 0
	// reservationID is the pre-booked ToolCallLog row that holds this call's
	// share of the budget while the upstream exchange runs; finalize() rewrites
	// it with the real outcome (and zeroes the cost when nothing was spent).
	var reservationID uint
	finalize := func(httpStatus int, status string, cost int64, txRef, errMsg string) {
		e.finalizeLog(reservationID, ts, def.Name, callerWallet, source, httpStatus, status, cost, txRef, errMsg, started)
	}
	if charge {
		if e.gate == nil {
			return mcp.TextResult("tool charging unavailable on this deployment", true), nil
		}
		// Per-toolset credit budget cap (v3.20). Enforced before HasEnough/Spend
		// so a saturated toolset is rejected without touching the caller's
		// wallet — no credits leave on a quota denial. The check and the booking
		// are one locked transaction (quota.go) so concurrent calls cannot all
		// read the same pre-charge total and all slip past the cap.
		id, exceeded, period, err := reserveQuota(ctx, ts, ts.SpendCost, def.Name, callerWallet, source)
		if err != nil {
			e.writeLog(ts, def.Name, callerWallet, source, 0, "error", 0, "", "quota check: "+err.Error(), started)
			return mcp.TextResult("quota check failed: "+err.Error(), true), nil
		}
		if exceeded {
			e.writeLog(ts, def.Name, callerWallet, source, 0, "denied", 0, "", period+" credit quota exceeded", started)
			return mcp.TextResult(fmt.Sprintf("this toolset has reached its %s credit quota — try again later", period), true), nil
		}
		reservationID = id
		ok, err := e.gate.HasEnough(ctx, callerWallet, ts.SpendCost)
		if err != nil {
			finalize(0, "error", 0, "", "spend gate: "+err.Error())
			return mcp.TextResult("credit check failed: "+err.Error(), true), nil
		}
		if !ok {
			finalize(0, "denied", 0, "", "insufficient credits")
			return mcp.TextResult(fmt.Sprintf("insufficient credits: this tool costs %d credit(s) per call", ts.SpendCost), true), nil
		}
	}

	// --- Run the upstream call. -------------------------------------------
	// Two shapes, one wrapper: a native_mcp toolset forwards JSON-RPC
	// tools/call to its own MCP endpoint, everything else builds a REST
	// request from the OpenAPI-derived tool definition. Both go through the
	// SSRF guard and land back here as (body, statusCode).
	var (
		body       []byte
		statusCode int
		err        error
	)
	switch ts.Kind {
	case KindLore:
		body, statusCode, err = e.callLore(ctx, ts, def, callerWallet, args)
	case KindNativeMCP:
		body, statusCode, err = e.callNativeMCP(ctx, ts, def, args)
	case KindStdioMCP:
		body, statusCode, err = e.callStdioMCP(ctx, ts, def, args)
	case "", KindOpenAPI:
		var req *http.Request
		req, err = e.buildRequest(ctx, ts, def, args)
		if err != nil {
			finalize(0, "error", 0, "", err.Error())
			return mcp.TextResult("request build failed: "+err.Error(), true), nil
		}
		// The guard validates the final URL and owns the transport, including
		// redirect checks and DNS-rebinding protection.
		body, statusCode, err = e.svc.guard.Do(e.http, req, maxUpstreamBody)
	default:
		// Unknown kinds used to fall through to the REST path; refuse instead.
		err = fmt.Errorf("unsupported toolset kind %q", ts.Kind)
	}
	if err != nil {
		finalize(0, "error", 0, "", err.Error())
		return mcp.TextResult("upstream call failed: "+err.Error(), true), nil
	}

	// --- Charge AFTER a completed upstream exchange. 5xx and transport
	// errors are free; 2xx–4xx all count as a served call (a 404 still hit
	// the owner's upstream quota).
	txRef := ""
	cost := int64(0)
	spendErr := ""
	if charge && statusCode < 500 {
		ref, err := e.gate.Spend(ctx, callerWallet, ts.SpendCost, "tool:"+ts.Slug+"/"+def.Name)
		// A send whose outcome is unknown may still mine: treat it like a receipt
		// timeout (pending success, hash kept). The chain client has already
		// started a reconciliation that repairs this log row once the tx is final.
		var amb *chain.ErrSendAmbiguous
		if errors.As(err, &amb) {
			log.Printf("[mcpbridge] spend pending reconciliation (wallet=%s toolset=%s tx=%s): %v", callerWallet, ts.Slug, amb.TxHash.Hex(), err)
			ref, err = amb.TxHash.Hex(), nil
		}
		if err != nil {
			// The call already happened; never fail it retroactively. Log the
			// miss for reconciliation — but leave cost at 0: no credits left the
			// wallet, so this call must not consume the toolset's budget either.
			log.Printf("[mcpbridge] spend failed (wallet=%s toolset=%s): %v", callerWallet, ts.Slug, err)
			txRef = "spend-failed"
			spendErr = "spend failed: " + err.Error()
		} else {
			cost = ts.SpendCost
			txRef = ref
		}
	}

	status := "ok"
	isErr := statusCode >= 400
	if isErr {
		status = "error"
	}
	finalize(statusCode, status, cost, txRef, spendErr)

	text := string(body)
	if len(text) > maxResultChars {
		text = text[:maxResultChars] + fmt.Sprintf("\n... [truncated %d bytes]", len(body)-maxResultChars)
	}
	// MCP kinds (remote and stdio) already carry the server's own error text;
	// prefixing "HTTP 400" onto it would be a fiction, since no HTTP exchange
	// with the tool provider happened.
	if isErr && ts.Kind != KindNativeMCP && ts.Kind != KindStdioMCP {
		text = fmt.Sprintf("HTTP %d\n%s", statusCode, text)
	}
	return mcp.TextResult(text, isErr), nil
}

// callNativeMCP forwards one tools/call to the toolset's own MCP endpoint and
// flattens the result into the (body, statusCode) shape the REST path returns.
// A tool-level error (isError) becomes HTTP 400 — the upstream served the call,
// so it is charged like a 4xx REST response; transport and JSON-RPC failures
// come back as a Go error and stay free.
func (e *Executor) callNativeMCP(ctx context.Context, ts *models.ToolSet, def *models.ToolDef, args map[string]any) ([]byte, int, error) {
	endpoint := ts.McpURL
	if endpoint == "" {
		endpoint = ts.BaseURL
	}
	authHeader, authToken := "", ""
	if ts.AuthType == AuthTypeOAuthRefresh {
		// Same application mechanism as the static bearer branch — only the
		// token's source differs (refreshed on demand, oauth.go).
		tok, err := e.svc.ensureAccessToken(ctx, ts)
		if err != nil {
			return nil, 0, err
		}
		authHeader = defaultAuthHeader
		authToken = "Bearer " + tok
	} else if ts.AuthType != "" && ts.AuthType != "none" && ts.CredentialEnc != "" {
		cred, err := pkgcrypto.Decrypt(ts.CredentialEnc, e.svc.encKey)
		if err != nil {
			return nil, 0, fmt.Errorf("credential decrypt failed (key changed?): %w", err)
		}
		authToken = cred
		authHeader = ts.AuthParamName
		if authHeader == "" {
			authHeader = defaultAuthHeader
		}
	}

	// The MCP client validates the URL through the same SSRF guard and owns the
	// transport; bound the exchange so a slow upstream can't pin a worker.
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Use the transport resolved at import/resync time so every call doesn't
	// redo auto-detection's trial-and-error; "" falls back to auto.
	transport := ts.McpTransport
	if transport == "" {
		transport = mcp.TransportAuto
	}
	res, err := e.svc.mcpc.CallToolWithTransport(ctx, endpoint, authHeader, authToken, def.Name, args, transport)
	if err != nil {
		return nil, 0, err
	}
	var sb strings.Builder
	for _, b := range res.Content {
		sb.WriteString(b.Text)
	}
	if res.IsError {
		return []byte(sb.String()), http.StatusBadRequest, nil
	}
	return []byte(sb.String()), http.StatusOK, nil
}

// callStdioMCP runs one tools/call against a sandboxed stdio MCP server and
// flattens the result into the same (body, statusCode) shape callNativeMCP
// produces, so it flows through the identical quota / spend / log / truncate
// tail as every other toolset kind.
//
// The process itself runs in cmd/stdiorunner, never here: this function only
// decrypts the args/env blob and makes one internal HTTP call. Like the
// native_mcp path, a tool-level error becomes HTTP 400 (the server served the
// call, so it is charged), while a runner or transport failure comes back as a
// Go error and stays free.
func (e *Executor) callStdioMCP(ctx context.Context, ts *models.ToolSet, def *models.ToolDef, args map[string]any) ([]byte, int, error) {
	if e.svc.stdio == nil {
		return nil, 0, errNoStdioRunner
	}
	payload, err := e.svc.decodeStdioPayload(ts)
	if err != nil {
		return nil, 0, err
	}
	// Re-resolve against the catalog on EVERY call: a revoked package stops
	// working at once, and rows created before the catalog existed (their
	// stored argv is whatever the user typed) are covered without a migration.
	// A failure here is a Go error, so nothing is charged.
	resolved := e.svc.ResolveStdio(ts.Command, payload.Args)
	if resolved.Status != StdioResolveApproved {
		return nil, 0, stdioNotApproved(resolved)
	}
	// Bound the exchange so a wedged sandbox cannot pin a worker. The runner
	// applies its own, shorter, per-call deadline as well.
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	res, err := e.svc.stdio.CallTool(ctx, stdioSessionKey(ts), ts.Command,
		resolved.Args, payload.Env, def.Name, args)
	if err != nil {
		return nil, 0, err
	}
	var sb strings.Builder
	for _, b := range res.Content {
		sb.WriteString(b.Text)
	}
	if res.IsError {
		return []byte(sb.String()), http.StatusBadRequest, nil
	}
	return []byte(sb.String()), http.StatusOK, nil
}

// buildRequest assembles the upstream HTTP request from the tool definition
// and call arguments, using the x-location convention written by the parser:
// path-template tokens come from same-named args, "body" becomes the JSON
// body, every other declared property becomes a query parameter.
func (e *Executor) buildRequest(ctx context.Context, ts *models.ToolSet, def *models.ToolDef, args map[string]any) (*http.Request, error) {
	var schema struct {
		Properties map[string]map[string]any `json:"properties"`
		Required   []string                  `json:"required"`
	}
	if def.InputSchema != "" {
		if err := json.Unmarshal([]byte(def.InputSchema), &schema); err != nil {
			return nil, fmt.Errorf("corrupt input schema: %w", err)
		}
	}

	// Every schema-required argument must be present before anything reaches
	// the third party — an unvalidated body is never forwarded upstream.
	var missing []string
	for _, name := range schema.Required {
		if v, ok := args[name]; !ok || v == nil {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required parameter(s): %s", strings.Join(missing, ", "))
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
	req.Header.Set("User-Agent", "agenttale-mcpbridge/1.0")

	if err := e.applyAuth(ctx, req, ts); err != nil {
		return nil, err
	}
	return req, nil
}

// applyAuth decrypts the stored credential and attaches it per the toolset's
// auth config. The credential never leaves this process — tool args cannot
// read or override it.
func (e *Executor) applyAuth(ctx context.Context, req *http.Request, ts *models.ToolSet) error {
	// OAuth refresh-token toolsets carry no static CredentialEnc: the access
	// token is fetched/refreshed on demand and applied exactly like "bearer".
	if ts.AuthType == AuthTypeOAuthRefresh {
		tok, err := e.svc.ensureAccessToken(ctx, ts)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+tok)
		return nil
	}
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

// finalizeLog closes out a call. With a quota reservation (reserveQuota) it
// rewrites that row with the real outcome — crucially zeroing credit_cost when
// nothing was spent, releasing the budget it was holding. Without one (free
// call, or no DB) it appends a fresh audit row.
func (e *Executor) finalizeLog(reservationID uint, ts *models.ToolSet, tool, wallet, source string, httpStatus int, status string, cost int64, txRef, errMsg string, started time.Time) {
	if reservationID == 0 {
		e.writeLog(ts, tool, wallet, source, httpStatus, status, cost, txRef, errMsg, started)
		return
	}
	err := database.DB.Model(&models.ToolCallLog{}).Where("id = ?", reservationID).
		Updates(map[string]any{
			"http_status":  httpStatus,
			"status":       status,
			"credit_cost":  cost,
			"spend_tx_ref": txRef,
			"error":        errMsg,
			"duration_ms":  time.Since(started).Milliseconds(),
		}).Error
	if err != nil {
		log.Printf("[mcpbridge] audit log finalize failed (id=%d): %v", reservationID, err)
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
		// clause.Locking is the GORM v2 API; the v1 "gorm:query_option" knob
		// this replaced was a silent no-op, so the balance check below was
		// racing concurrent spends.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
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
