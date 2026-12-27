// Package mcpbase is the "elçilik" (embassy) service: customers register
// network-reachable MCP servers (one per on-prem project) as McpBase rows, and
// the platform's agent introspects N >= 2 of them per run — sending an MCP
// initialize + tools/list "envoy" to each — then merges the gathered knowledge
// with the Case 1 (feature diff) / Case 2 (endpoint merge) executors.
//
// It replaces the retired connector-tunnel + casebridge stack: no WS tunnel,
// no A/B bridge pair, no consensus gate. On-chain attestation of a finished
// run's output hash is optional and never blocks execution.
//
// The package owns two tables (McpBase, CaseRun) and depends on the rest of
// the system only through small interfaces (ClaudeClient, OnchainAttester).
package mcpbase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/discovery"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/safego"
	"github.com/ethereum/go-ethereum/common"
	"gorm.io/gorm"
)

// maxBasesPerRun caps a single run's project count — Case 1 prompt size and
// the comparison matrix grow with N.
const maxBasesPerRun = 5

// Error sentinels mapped to HTTP status codes by the handler.
var (
	ErrBaseNotFound        = errors.New("mcp base not found")
	ErrRunNotFound         = errors.New("case run not found")
	ErrUnknownCase         = errors.New("unknown case number")
	ErrBaseCount           = errors.New("a case run needs between 2 and 5 distinct mcp bases")
	ErrInsufficientCredits = errors.New("insufficient credits")
	ErrInputUnavailable    = errors.New("could not derive case input from the mcp bases; provide input_json")
	ErrChainDisabled       = errors.New("on-chain attestation is not configured on this deployment")
	ErrRunNotFinished      = errors.New("only a successful run can be attested")
)

// ClaudeClient is the minimal LLM surface the case executors need.
type ClaudeClient interface {
	Complete(ctx context.Context, prompt string) (string, error)
}

// OnchainAttester anchors a run's output hash on-chain. Satisfied by
// *chain.CaseBridgeClient (registerAgreement doubles as a hash anchor); nil
// means attestation is disabled.
type OnchainAttester interface {
	RegisterAgreement(ctx context.Context, id uint, hash [32]byte, partyA, partyB common.Address) (string, error)
}

// caseDef is a statically registered case contract.
type caseDef struct {
	No           int
	InputFormat  string
	OutputFormat string
	Credits      int
}

// caseRegistry holds the supported case contracts.
var caseRegistry = map[int]caseDef{
	1: {No: 1, InputFormat: Case1InputFormat, OutputFormat: Case1OutputFormat, Credits: 3},
	2: {No: 2, InputFormat: Case2InputFormat, OutputFormat: Case2OutputFormat, Credits: 5},
}

// Service is the mcp-base business layer.
type Service struct {
	db         *gorm.DB
	ai         ClaudeClient
	encKey     string        // AES-GCM master key (TOOLSET_ENCRYPTION_KEY), shared with ToolSet.CredentialEnc
	introspect *Introspector // nil = no auto-input / health checks degrade to error
	onchain    OnchainAttester
	// E8: Lore is injected on every agent surface. The embassy binary is
	// isolated (no platform DB), so the platform does it here — auto-context
	// prepended to the assignment prompt at sync, the returned report captured
	// as L0 memory. Both nil = feature off.
	loreCtx    LoreContextBuilder
	memorySink MemorySink
	// documentSink persists the FULL report (summary + output + tool calls) as
	// a Lore document, complementing memorySink's truncated L0 turn. nil = off.
	documentSink DocumentSink
	// agentOwner resolves an agent's creator wallet (agent_owner_lookup.go).
	// The embassy's caller wallet is the base owner, which is NOT necessarily
	// the agent's creator when the assignment runs a purchased agent. nil =
	// best-effort degrade to the caller wallet.
	agentOwner AgentOwnerLookup
	// toolsets mirrors every base as a Kind=="embassy" ToolSet and holds the
	// node token (toolset_sync.go). nil = legacy: token in AuthTokenEnc.
	toolsets ToolSetSync
}

// LoreContextBuilder resolves an agent's auto-bound Lore context for one
// query (lore-service Service.BuildContext).
type LoreContextBuilder interface {
	BuildContext(ctx context.Context, wallet string, agentID uint, query string) (string, error)
}

// MemorySink captures an embassy run's report into the agent's layered memory
// (lore-service POST /memory/append).
type MemorySink interface {
	Capture(ctx context.Context, wallet, sessionID string, agentID uint, userText, assistantText string)
}

// DocumentSink persists an embassy run's full report as a retrievable Lore
// document (lore-service POST /bases/mem-<agentID>/documents/paste). Unlike
// MemorySink it is synchronous and returns an error — the caller decides
// whether to treat a failure as fire-and-forget.
type DocumentSink interface {
	CaptureDocument(ctx context.Context, wallet string, agentID uint, title, text string) error
}

// SetLoreContext / SetMemorySink / SetDocumentSink wire the E8 hooks.
func (s *Service) SetLoreContext(b LoreContextBuilder) { s.loreCtx = b }

// SetMemorySink sets where report summaries are stored as memory; nil turns
// it off.
func (s *Service) SetMemorySink(m MemorySink) { s.memorySink = m }

// SetDocumentSink sets where reports are stored as documents; nil turns it
// off.
func (s *Service) SetDocumentSink(d DocumentSink) { s.documentSink = d }

// NewService wires the mcp-base service. db may be nil at construction; the
// live global database.DB is resolved per-call via gdb().
func NewService(db *gorm.DB, ai ClaudeClient, encKey string) *Service {
	return &Service{db: db, ai: ai, encKey: encKey}
}

// SetIntrospector injects the profile fetcher (MCP handshake + OpenAPI fallback).
func (s *Service) SetIntrospector(in *Introspector) { s.introspect = in }

// SetOnchain enables optional on-chain attestation of run outputs.
func (s *Service) SetOnchain(a OnchainAttester) { s.onchain = a }

// gdb returns the injected DB when present (tests), otherwise the live global.
func (s *Service) gdb() *gorm.DB {
	if s.db != nil {
		return s.db
	}
	return database.DB
}

// BaseInput is the create/update payload for a McpBase.
type BaseInput struct {
	Name       string `json:"name" binding:"required"`
	McpURL     string `json:"mcp_url" binding:"required"`
	AuthHeader string `json:"auth_header"`
	AuthToken  string `json:"auth_token"` // plaintext in flight, encrypted at rest
	BaseURL    string `json:"base_url"`
}

// CreateBase registers a new MCP base for the wallet.
func (s *Service) CreateBase(ctx context.Context, ownerWallet string, in BaseInput) (*models.McpBase, error) {
	base := models.McpBase{
		OwnerWallet: ownerWallet,
		Name:        strings.TrimSpace(in.Name),
		McpURL:      strings.TrimSpace(in.McpURL),
		AuthHeader:  strings.TrimSpace(in.AuthHeader),
		BaseURL:     strings.TrimSpace(in.BaseURL),
		LastStatus:  "unknown",
	}
	if base.Name == "" || base.McpURL == "" {
		return nil, errors.New("name and mcp_url are required")
	}
	if err := s.gdb().WithContext(ctx).Create(&base).Error; err != nil {
		return nil, err
	}
	// Mirror as a Kind=="embassy" toolset; the token goes there. A failed sync
	// never fails registration (toolset_synced=false, retried on /check).
	s.syncToolSet(ctx, &base, in.AuthToken, true)
	if err := s.persistTokenFallback(ctx, &base, in.AuthToken); err != nil {
		return nil, err
	}
	bases := []models.McpBase{base}
	s.annotateToolSets(ctx, bases)
	return &bases[0], nil
}

// ListBases returns the wallet's registered bases, newest first.
func (s *Service) ListBases(ctx context.Context, ownerWallet string) ([]models.McpBase, error) {
	var bases []models.McpBase
	if err := s.gdb().WithContext(ctx).
		Where("owner_wallet = ?", ownerWallet).
		Order("id DESC").
		Find(&bases).Error; err != nil {
		return nil, err
	}
	s.annotateToolSets(ctx, bases)
	return bases, nil
}

// BaseDetail is one base plus its cached introspection profile (if any).
type BaseDetail struct {
	models.McpBase
	Profile *ProjectProfile `json:"profile,omitempty"`
}

// GetBase returns one owned base with its cached profile. A base owned by a
// different wallet is reported as not found (no existence leak).
func (s *Service) GetBase(ctx context.Context, id uint, ownerWallet string) (*BaseDetail, error) {
	base, err := s.ownedBase(ctx, id, ownerWallet)
	if err != nil {
		return nil, err
	}
	annotated := []models.McpBase{*base}
	s.annotateToolSets(ctx, annotated)
	detail := &BaseDetail{McpBase: annotated[0]}
	if base.ProfileJSON != "" {
		var p ProjectProfile
		if json.Unmarshal([]byte(base.ProfileJSON), &p) == nil {
			detail.Profile = &p
		}
	}
	// An MCP-sourced profile (no SpecURL) is cached without its tool list; the
	// linked toolset's ToolDefs are the one copy, rebuilt into the same
	// endpoints shape the clients already read.
	if detail.Profile != nil && detail.Profile.SpecURL == "" && len(detail.Profile.Endpoints) == 0 {
		if names, err := s.activeToolNames(ctx, base.ID); err == nil {
			detail.Profile.Endpoints = endpointsFromToolNames(names)
		}
	}
	return detail, nil
}

// endpointsFromToolNames renders ToolDef names in the ProjectProfile endpoint
// shape fetchMCPProfile produces (describe_project is metadata, not an
// endpoint).
func endpointsFromToolNames(names []string) []ProfileEndpoint {
	eps := make([]ProfileEndpoint, 0, len(names))
	for _, n := range names {
		if n == describeToolName {
			continue
		}
		eps = append(eps, ProfileEndpoint{Method: "MCP", Path: n})
	}
	return eps
}

// UpdateBase updates an owned base. An empty AuthToken keeps the stored
// credential; a non-empty one replaces it.
func (s *Service) UpdateBase(ctx context.Context, id uint, ownerWallet string, in BaseInput) (*models.McpBase, error) {
	base, err := s.ownedBase(ctx, id, ownerWallet)
	if err != nil {
		return nil, err
	}
	updates := map[string]any{
		"name":        strings.TrimSpace(in.Name),
		"mcp_url":     strings.TrimSpace(in.McpURL),
		"auth_header": strings.TrimSpace(in.AuthHeader),
		"base_url":    strings.TrimSpace(in.BaseURL),
	}
	if err := s.gdb().WithContext(ctx).Model(base).Updates(updates).Error; err != nil {
		return nil, err
	}
	updated, err := s.ownedBase(ctx, id, ownerWallet)
	if err != nil {
		return nil, err
	}
	s.syncToolSet(ctx, updated, in.AuthToken, true)
	if err := s.persistTokenFallback(ctx, updated, in.AuthToken); err != nil {
		return nil, err
	}
	bases := []models.McpBase{*updated}
	s.annotateToolSets(ctx, bases)
	return &bases[0], nil
}

// DeleteBase removes an owned base. Past CaseRuns keep their snapshot data.
func (s *Service) DeleteBase(ctx context.Context, id uint, ownerWallet string) error {
	if _, err := s.ownedBase(ctx, id, ownerWallet); err != nil {
		return err
	}
	if err := s.gdb().WithContext(ctx).Delete(&models.McpBase{}, id).Error; err != nil {
		return err
	}
	// The embassy toolset goes with its base. A failure leaves an orphan the
	// startup backfill removes; it never resurrects the base.
	if s.toolsets != nil {
		if err := s.toolsets.RemoveBase(ctx, id); err != nil {
			log.Printf("[mcpbase] toolset removal for base %d failed (backfill will retry): %v", id, err)
		}
	}
	return nil
}

// CheckBase introspects one base and persists the liveness/profile cache.
// This is the platform-side health probe — the base runs no heartbeat.
func (s *Service) CheckBase(ctx context.Context, id uint, ownerWallet string) (*BaseDetail, error) {
	base, err := s.ownedBase(ctx, id, ownerWallet)
	if err != nil {
		return nil, err
	}
	if s.introspect == nil {
		return nil, errors.New("introspection is not configured on this deployment")
	}

	now := time.Now()
	profile, ierr := s.introspectBase(ctx, base)
	updates := map[string]any{"last_checked_at": &now}
	if ierr != nil {
		updates["last_status"] = "offline"
	} else {
		updates["last_status"] = "online"
		// /check is also the toolset sync retry. On success the MCP tool list
		// lives only in the toolset's ToolDefs, so the cached profile drops it.
		cached := *profile
		if s.syncToolSet(ctx, base, "", true) && profile.SpecURL == "" {
			cached.Endpoints = nil
		}
		if raw, err := json.Marshal(cached); err == nil {
			updates["profile_json"] = string(raw)
		}
	}
	if err := s.gdb().WithContext(ctx).Model(base).Updates(updates).Error; err != nil {
		return nil, err
	}

	annotated := []models.McpBase{*base}
	s.annotateToolSets(ctx, annotated)
	detail := &BaseDetail{McpBase: annotated[0], Profile: profile}
	detail.LastStatus = updates["last_status"].(string)
	detail.LastCheckedAt = &now
	if ierr != nil {
		return detail, nil // offline is a valid answer, not an error
	}
	return detail, nil
}

// Discover calls a registered base's Pathfinder tool (pathfinder_discover,
// legacy discover_services) and returns the candidate services it found.
// Introspection is free (no credit deduction). The base must be an embassy
// running with a PATHFINDER_* (legacy DISCOVER_*) source enabled. Discover
// only reads (the ownership lookup) and never registers a candidate —
// CreateBase is the sole registration path (TestDiscover_NeverWritesToDB).
func (s *Service) Discover(ctx context.Context, id uint, ownerWallet string) ([]discovery.Candidate, error) {
	base, err := s.ownedBase(ctx, id, ownerWallet)
	if err != nil {
		return nil, err
	}
	if s.introspect == nil {
		return nil, errors.New("introspection is not configured on this deployment")
	}
	token, err := s.nodeToken(ctx, base)
	if err != nil {
		return nil, err
	}
	return s.introspect.DiscoverServices(ctx, base, token)
}

// introspectBase decrypts the base's credential and fetches its profile.
func (s *Service) introspectBase(ctx context.Context, base *models.McpBase) (*ProjectProfile, error) {
	token, err := s.nodeToken(ctx, base)
	if err != nil {
		return nil, err
	}
	return s.introspect.Introspect(ctx, base, token)
}

// RunCase executes a case over N owned bases. Introspection happens BEFORE the
// credit deduction so a failed fetch never burns the operator's balance, then
// the executor runs asynchronously and the pending run is returned (HTTP 202).
func (s *Service) RunCase(ctx context.Context, ownerWallet string, caseNo int, baseIDs []uint, inputJSON string) (*models.CaseRun, error) {
	def, ok := caseRegistry[caseNo]
	if !ok {
		return nil, ErrUnknownCase
	}

	distinct := map[uint]bool{}
	for _, id := range baseIDs {
		distinct[id] = true
	}
	if len(distinct) < 2 || len(distinct) > maxBasesPerRun {
		return nil, ErrBaseCount
	}

	bases := make([]*models.McpBase, 0, len(baseIDs))
	seen := map[uint]bool{}
	for _, id := range baseIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		base, err := s.ownedBase(ctx, id, ownerWallet)
		if err != nil {
			return nil, err
		}
		bases = append(bases, base)
	}

	// Auto-derive the input from the bases when the caller supplied none.
	if strings.TrimSpace(inputJSON) == "" {
		built, err := s.buildInputFromBases(ctx, bases, caseNo)
		if err != nil {
			return nil, err
		}
		inputJSON = built
	}

	if err := s.deductCredits(ctx, ownerWallet, def.Credits); err != nil {
		return nil, err
	}

	idsJSON, _ := json.Marshal(baseIDList(bases))
	run := models.CaseRun{
		OwnerWallet:  ownerWallet,
		BaseIDs:      string(idsJSON),
		CaseNo:       caseNo,
		Status:       "pending",
		CreditsSpent: def.Credits,
		InputJSON:    inputJSON,
	}
	if err := s.gdb().WithContext(ctx).Create(&run).Error; err != nil {
		return nil, err
	}

	var exec interface {
		Run(context.Context, *gorm.DB, *models.CaseRun, string)
	}
	switch caseNo {
	case 2:
		exec = &Case2Executor{ai: s.ai}
	default:
		exec = &Case1Executor{ai: s.ai}
	}
	safego.Go("mcpbase-case-run", func() { exec.Run(context.Background(), s.gdb(), &run, run.InputJSON) })

	return &run, nil
}

// buildInputFromBases introspects every base concurrently and renders the Case
// input. Any failure wraps ErrInputUnavailable so the handler can ask the
// operator to provide input_json manually.
func (s *Service) buildInputFromBases(ctx context.Context, bases []*models.McpBase, caseNo int) (string, error) {
	if s.introspect == nil {
		return "", fmt.Errorf("%w: introspection is not configured", ErrInputUnavailable)
	}

	profiles := make([]*ProjectProfile, len(bases))
	errs := make([]error, len(bases))
	var wg sync.WaitGroup
	for i, base := range bases {
		wg.Add(1)
		i, base := i, base
		safego.Go("mcpbase-introspect", func() {
			defer wg.Done()
			profiles[i], errs[i] = s.introspectBase(ctx, base)
		})
	}
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			return "", fmt.Errorf("%w: %s (%s): %v", ErrInputUnavailable, bases[i].Name, bases[i].McpURL, err)
		}
	}

	switch caseNo {
	case 2:
		return buildCase2Input(profiles)
	default:
		return buildCase1Input(profiles)
	}
}

// ListCaseRuns lists the wallet's runs, newest first, optionally filtered by
// case number.
func (s *Service) ListCaseRuns(ctx context.Context, ownerWallet string, caseNo int) ([]models.CaseRun, error) {
	q := s.gdb().WithContext(ctx).Where("owner_wallet = ?", ownerWallet)
	if caseNo != 0 {
		q = q.Where("case_no = ?", caseNo)
	}
	var runs []models.CaseRun
	if err := q.Order("id DESC").Limit(50).Find(&runs).Error; err != nil {
		return nil, err
	}
	return runs, nil
}

// GetCaseRun returns one owned run (poll target for the 202 flow).
func (s *Service) GetCaseRun(ctx context.Context, id uint, ownerWallet string) (*models.CaseRun, error) {
	var run models.CaseRun
	err := s.gdb().WithContext(ctx).Where("id = ?", id).First(&run).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRunNotFound
	}
	if err != nil {
		return nil, err
	}
	if run.OwnerWallet != ownerWallet {
		return nil, ErrRunNotFound
	}
	return &run, nil
}

// AttestRun anchors a successful run's output hash on-chain and stores the tx
// hash on the row. Optional badge — never required to run cases.
func (s *Service) AttestRun(ctx context.Context, id uint, ownerWallet string) (*models.CaseRun, error) {
	if s.onchain == nil {
		return nil, ErrChainDisabled
	}
	run, err := s.GetCaseRun(ctx, id, ownerWallet)
	if err != nil {
		return nil, err
	}
	if run.Status != "success" {
		return nil, ErrRunNotFinished
	}

	sum := sha256.Sum256([]byte(run.OutputJSON))
	owner := common.HexToAddress(ownerWallet)
	tx, err := s.onchain.RegisterAgreement(ctx, run.ID, sum, owner, owner)
	// A receipt that has not arrived yet (or a send of unknown outcome) is not a
	// failure: the tx is on its way. Record the hash WITHOUT attested_at, which
	// marks the anchor pending; the chain client already started a reconciliation
	// that stamps attested_at once the tx is final, or clears the hash if it is not.
	pending := false
	var amb *chain.ErrSendAmbiguous
	switch {
	case err == nil:
	case errors.As(err, &amb):
		tx, pending, err = amb.TxHash.Hex(), true, nil
	case errors.Is(err, chain.ErrReceiptTimeout) && tx != "":
		pending, err = true, nil
	}
	if err != nil {
		return nil, fmt.Errorf("attest: %w", err)
	}

	updates := map[string]any{
		"attest_hash": hex.EncodeToString(sum[:]),
		"attest_tx":   tx,
	}
	if !pending {
		now := time.Now()
		updates["attested_at"] = &now
	}
	if err := s.gdb().WithContext(ctx).Model(run).Updates(updates).Error; err != nil {
		return nil, err
	}
	return s.GetCaseRun(ctx, id, ownerWallet)
}

// deductCredits atomically debits a wallet under a row lock.
func (s *Service) deductCredits(ctx context.Context, wallet string, amount int) error {
	return s.gdb().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.Set("gorm:query_option", "FOR UPDATE").
			Where("wallet_address = ?", wallet).First(&user).Error; err != nil {
			return err
		}
		if user.Credits < int64(amount) {
			return ErrInsufficientCredits
		}
		return tx.Model(&models.User{}).
			Where("wallet_address = ?", wallet).
			UpdateColumn("credits", gorm.Expr("credits - ?", amount)).Error
	})
}

// ownedBase loads a base and enforces ownership, mapping misses to
// ErrBaseNotFound (a foreign-owned base is indistinguishable from absent).
func (s *Service) ownedBase(ctx context.Context, id uint, ownerWallet string) (*models.McpBase, error) {
	var base models.McpBase
	err := s.gdb().WithContext(ctx).Where("id = ?", id).First(&base).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrBaseNotFound
	}
	if err != nil {
		return nil, err
	}
	if base.OwnerWallet != ownerWallet {
		return nil, ErrBaseNotFound
	}
	return &base, nil
}

// baseIDList extracts the IDs in run order.
func baseIDList(bases []*models.McpBase) []uint {
	ids := make([]uint, 0, len(bases))
	for _, b := range bases {
		ids = append(ids, b.ID)
	}
	return ids
}
