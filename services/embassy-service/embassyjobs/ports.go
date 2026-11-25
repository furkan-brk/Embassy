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
// ScopeContext.JobID is the on-chain job id; PeerWallet, when set, must be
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

func (v *ScopeVerifier) IsToolInScope(ctx context.Context, scope embassyports.ScopeContext, toolName string) (bool, error) {
	if strings.TrimSpace(scope.JobID) == "" {
		return false, ErrScopeNeedsJob
	}
	jobs := embassydb.NewJobs(v.DB)
	row, err := jobs.ByChainID(ctx, models.EmbassyJobIn, scope.JobID)
	if errors.Is(err, embassydb.ErrNotFound) {
		row, err = jobs.ByChainID(ctx, models.EmbassyJobOut, scope.JobID)
	}
	if err != nil {
		return false, err
	}
	if !common.IsHexAddress(row.Peer) {
		return false, errors.New("embassyjobs: job row has no valid peer")
	}
	peer := common.HexToAddress(row.Peer)
	if scope.PeerWallet != "" && !strings.EqualFold(scope.PeerWallet, peer.Hex()) {
		return false, nil
	}
	from, to := peer, v.Self // inbound: the peer's link to us
	if row.Direction == models.EmbassyJobOut {
		from, to = v.Self, peer
	}
	tools, err := v.Scopes.EffectiveScope(ctx, from, to, row.LinkVersion)
	if err != nil {
		return false, err
	}
	return slices.Contains(tools, toolName), nil
}
