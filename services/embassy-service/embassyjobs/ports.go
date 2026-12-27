// Adapter that answers "is this tool in scope?" for a job (embassyports).

package embassyjobs

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"gorm.io/gorm"
)

// ScopeVerifier adapts the link-scope provider to embassyports.IToolScopeVerifier
// (F-FND-02): a remote job's tool is in scope when it is in the effective
// scope of the link version the job was created under (ADR §4).
// CallerContext.JobID is the on-chain job id; PeerWallet, when set, must be
// the job's counterparty.
type ScopeVerifier struct {
	DB     *gorm.DB
	Scopes ScopeProvider
	Self   common.Address
}

var _ embassyports.IToolScopeVerifier = (*ScopeVerifier)(nil)

// ErrScopeNeedsJob: this verifier only answers for remote jobs; agreement
// runs are scoped by the agreement state (F-FED-09).
var ErrScopeNeedsJob = errors.New("embassyjobs: scope check needs a job id")

// IsToolInScope implements IToolScopeVerifier (SDD Table 21).
func (v *ScopeVerifier) IsToolInScope(ctx context.Context, caller embassyports.CallerContext, toolID string) (embassyports.ScopeDecision, error) {
	if strings.TrimSpace(caller.JobID) == "" {
		return embassyports.ScopeDecision{}, ErrScopeNeedsJob
	}
	jobs := embassydb.NewJobs(v.DB)
	row, err := jobs.ByChainID(ctx, models.EmbassyJobIn, caller.JobID)
	if errors.Is(err, embassydb.ErrNotFound) {
		row, err = jobs.ByChainID(ctx, models.EmbassyJobOut, caller.JobID)
	}
	if err != nil {
		return embassyports.ScopeDecision{}, err
	}
	if !common.IsHexAddress(row.Peer) {
		return embassyports.ScopeDecision{}, errors.New("embassyjobs: job row has no valid peer")
	}
	peer := common.HexToAddress(row.Peer)
	if caller.PeerWallet != "" && !strings.EqualFold(caller.PeerWallet, peer.Hex()) {
		return embassyports.ScopeDecision{Reason: "caller is not the job's counterparty"}, nil
	}
	from, to := peer, v.Self // inbound: the peer's link to us
	if row.Direction == models.EmbassyJobOut {
		from, to = v.Self, peer
	}
	tools, err := v.Scopes.EffectiveScope(ctx, from, to, row.LinkVersion)
	if err != nil {
		return embassyports.ScopeDecision{}, err
	}
	if !slices.Contains(tools, toolID) {
		return embassyports.ScopeDecision{Reason: "tool is not in the link's effective scope"}, nil
	}
	return embassyports.ScopeDecision{InScope: true}, nil
}
