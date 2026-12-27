// Checks that a tool is on the assignment's allow-list.

package embassy

import (
	"context"
	"fmt"

	"github.com/agenttale/shared/pkg/embassyports"
)

// ScopeVerifier is the node's IToolScopeVerifier (SDD §3.5 Protection
// Proxy, Table 21; F-MCP-07, F-FED-17):
//
//   - a local run (RunID): the run must be in progress on this node, the
//     tool on its assignment's effective allow-list (EffectiveAllowList: an
//     agreement with an empty list allows nothing), and — for an agreement
//     run that is not a dry run — the agreement must still allow runs
//     (Runner.Gate, i.e. IAgreementState.CheckRunAllowed) at the moment of
//     the call, not only when the run started;
//   - a remote job (JobID): answered by Jobs when the node runs remote jobs;
//     otherwise refused.
//
// Whether the tool exists and is enabled for agents is the catalogue's
// check (toolgate), made right after this one.
type ScopeVerifier struct {
	Runner *Runner
	Jobs   embassyports.IToolScopeVerifier
}

var _ embassyports.IToolScopeVerifier = ScopeVerifier{}

// IsToolInScope answers for one call. A refusal is a value, not an error.
func (v ScopeVerifier) IsToolInScope(ctx context.Context, c embassyports.CallerContext, toolID string) (embassyports.ScopeDecision, error) {
	if c.JobID != "" {
		if v.Jobs == nil {
			return deny("remote jobs are not run on this node"), nil
		}
		return v.Jobs.IsToolInScope(ctx, c, toolID)
	}
	if c.RunID == "" || v.Runner == nil {
		return deny("no run"), nil
	}
	a, dryRun, ok := v.Runner.ActiveRun(c.RunID)
	if !ok {
		return deny("run is not in progress"), nil
	}
	if c.AgreementID != "" && c.AgreementID != a.AgreementID {
		return deny("run belongs to another agreement"), nil
	}
	allow, none := EffectiveAllowList(a)
	if none {
		return deny("the assignment's allow-list is empty"), nil
	}
	if len(allow) > 0 && !contains(allow, toolID) {
		return deny("tool is not on the assignment's allow-list"), nil
	}
	if a.AgreementID != "" && !dryRun && v.Runner.Gate != nil {
		if err := v.Runner.Gate(ctx, a, v.Runner.now()); err != nil {
			return deny(fmt.Sprintf("agreement does not allow runs: %v", err)), nil
		}
	}
	return embassyports.ScopeDecision{InScope: true}, nil
}

func deny(reason string) embassyports.ScopeDecision {
	return embassyports.ScopeDecision{InScope: false, Reason: reason}
}
