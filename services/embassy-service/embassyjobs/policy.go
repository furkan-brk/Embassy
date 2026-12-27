// Rules and limits an inbound job must pass before a tool runs.

package embassyjobs

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"gorm.io/gorm"
)

// The inbound side's decision points are interfaces: #17 ships safe defaults
// and #18/#19 replace them (operator UI, per-tool auto-approve, rate limits).

// LocalToolRunner executes one tool of a local toolset for an inbound job.
// The wiring layer adapts embassy-service's Executor (cmd/embassyjobs). output
// is the tool's JSON result; ok=false is a tool-level failure that is still
// returned to the sender. err is an infrastructure failure.
type LocalToolRunner interface {
	RunTool(ctx context.Context, toolsetSlug, toolName string, args map[string]any) (output []byte, ok bool, err error)
}

// ScopeProvider returns the effective scope (agreed ∪ grant) of link
// from → to at linkVersion, as "<slug>/<tool>" entries (ADR §3.2/§4).
type ScopeProvider interface {
	EffectiveScope(ctx context.Context, from, to common.Address, linkVersion uint32) ([]string, error)
}

// PolicyInput is what the policy sees. Deliberately no arguments: whoever
// needs to see the call (the #18 operator screen) reads it from the row.
type PolicyInput struct {
	From        common.Address
	Tool        string
	LinkVersion uint32
}

// Decision values.
const (
	DecisionApprove         = "approve"          // run without a human
	DecisionRequireApproval = "require_approval" // park in waiting_approval
	DecisionReject          = "reject"           // reject with Reason
)

// PolicyDecision is InboundPolicy's verdict.
type PolicyDecision struct {
	Action string
	Reason chain.ReasonCode // for DecisionReject (default ReasonPolicyScope)
}

// InboundPolicy decides what happens to an in-scope inbound job.
type InboundPolicy interface {
	Decide(ctx context.Context, in PolicyInput) (PolicyDecision, error)
}

// RequireApprovalPolicy is the #17 default: every job waits for an operator.
type RequireApprovalPolicy struct{}

func (RequireApprovalPolicy) Decide(context.Context, PolicyInput) (PolicyDecision, error) {
	return PolicyDecision{Action: DecisionRequireApproval}, nil
}

// LimitInput is what the limiter sees: the sender, the job's row (already
// inserted, so it is excluded from "other open jobs") and its on-chain size.
type LimitInput struct {
	From        common.Address
	RowID       uint
	PayloadSize uint32
}

// InboundLimiter is the #19 hook for per-link rate limits, open-job caps and
// byte budgets (reject(2)), evaluated before any blob fetch. DBLimiter is the
// production implementation; AllowAll is for tests.
type InboundLimiter interface {
	Allow(ctx context.Context, in LimitInput) (bool, error)
}

// AllowAll is a limiter that never refuses; used when no limiter is set.
type AllowAll struct{}

func (AllowAll) Allow(context.Context, LimitInput) (bool, error) { return true, nil }

// DBScopeProvider reads embassy_link_scopes (written by #18 link management).
// No row for the version ⇒ empty scope ⇒ nothing allowed.
type DBScopeProvider struct{ DB *gorm.DB }

// EffectiveScope returns the tools both sides agreed on for that link
// version.
func (p *DBScopeProvider) EffectiveScope(ctx context.Context, from, to common.Address, linkVersion uint32) ([]string, error) {
	var rows []models.EmbassyLinkScope
	err := p.DB.WithContext(ctx).
		Where("from_node = ? AND to_node = ? AND link_version = ?", from.Hex(), to.Hex(), linkVersion).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, r := range rows {
		tools, _, err := DecodeScope(r.ToolsJSON, r.ScopeHash)
		if err != nil {
			return nil, fmt.Errorf("embassyjobs: scope row %d: %w", r.ID, err)
		}
		for _, t := range tools {
			if !seen[t] {
				seen[t] = true
				out = append(out, t)
			}
		}
	}
	return out, nil
}

// SaveLinkScope records the plain list behind one scope hash for a link
// version (the helper #18 and tests use). The hash is computed here.
func SaveLinkScope(db *gorm.DB, from, to common.Address, linkVersion uint32, kind string, tools []string) error {
	body, err := json.Marshal(tools)
	if err != nil {
		return err
	}
	h := chain.ScopeHash(tools)
	return db.Create(&models.EmbassyLinkScope{FromNode: from.Hex(), ToNode: to.Hex(), LinkVersion: linkVersion,
		Kind: kind, ToolsJSON: string(body), ScopeHash: strings.TrimPrefix(fmt.Sprintf("%x", h[:]), "0x")}).Error
}
