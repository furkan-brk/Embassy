// Database-backed job rules per partner and tool, and the inbound rate
// limit.

package embassyjobs

import (
	"context"
	"errors"
	"fmt"
	"github.com/agenttale/shared/pkg/embassydb"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/models"
	"github.com/ethereum/go-ethereum/common"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ── Tool policy (#18) ──────────────────────────────────────────────────────

// DBPolicy is the embassy_tool_policies-backed InboundPolicy. It runs only
// after the link's effective scope admitted the tool (a rule can narrow, never
// widen). Precedence:
//
//  1. any matching deny (peer-specific or wildcard, tool exact or "*") → reject(1)
//  2. the most specific non-deny rule: peer+tool > peer+"*" > "*"+tool > "*"+"*"
//  3. no rule → require operator approval
type DBPolicy struct{ DB *gorm.DB }

// Decide applies the most specific rule for the partner and tool.
func (p *DBPolicy) Decide(ctx context.Context, in PolicyInput) (PolicyDecision, error) {
	var rows []models.EmbassyToolPolicy
	err := p.DB.WithContext(ctx).
		Where("peer IN ? AND tool IN ?", []string{in.From.Hex(), models.EmbassyPolicyWildcard}, []string{in.Tool, models.EmbassyPolicyWildcard}).
		Find(&rows).Error
	if err != nil {
		return PolicyDecision{}, err
	}
	return decide(rows, in.From.Hex(), in.Tool), nil
}

func decide(rows []models.EmbassyToolPolicy, peer, tool string) PolicyDecision {
	best, bestRank := "", -1
	for _, r := range rows {
		if r.Peer != peer && r.Peer != models.EmbassyPolicyWildcard || r.Tool != tool && r.Tool != models.EmbassyPolicyWildcard {
			continue
		}
		if r.Mode == models.EmbassyPolicyDeny {
			return PolicyDecision{Action: DecisionReject, Reason: chain.ReasonPolicyScope}
		}
		rank := 0
		if r.Peer == peer {
			rank += 2
		}
		if r.Tool == tool {
			rank++
		}
		if rank > bestRank {
			best, bestRank = r.Mode, rank
		}
	}
	if best == models.EmbassyPolicyAuto {
		return PolicyDecision{Action: DecisionApprove}
	}
	return PolicyDecision{Action: DecisionRequireApproval}
}

// PolicyInputRule is a create/replace request.
type PolicyInputRule struct {
	Peer string `json:"peer"` // node address or "*"
	Tool string `json:"tool"` // "<slug>/<tool>" or "*"
	Mode string `json:"mode"` // auto | approve | deny
}

func normalizeRule(in PolicyInputRule) (PolicyInputRule, error) {
	in.Peer, in.Tool, in.Mode = strings.TrimSpace(in.Peer), strings.TrimSpace(in.Tool), strings.ToLower(strings.TrimSpace(in.Mode))
	switch {
	case in.Peer == models.EmbassyPolicyWildcard:
	case common.IsHexAddress(in.Peer):
		in.Peer = common.HexToAddress(in.Peer).Hex()
	default:
		return in, fmt.Errorf("%w: peer must be a node address or \"*\"", ErrBadRequest)
	}
	if in.Tool != models.EmbassyPolicyWildcard {
		if _, _, ok := SplitTool(in.Tool); !ok {
			return in, fmt.Errorf("%w: tool must be \"<toolset>/<tool>\" or \"*\"", ErrBadRequest)
		}
	}
	switch in.Mode {
	case models.EmbassyPolicyAuto, models.EmbassyPolicyApprove, models.EmbassyPolicyDeny:
	default:
		return in, fmt.Errorf("%w: mode must be auto, approve or deny", ErrBadRequest)
	}
	return in, nil
}

// PolicyService is the CRUD behind /api/v1/embassy/policies (operator only;
// the handler enforces the role).
type PolicyService struct{ DB *gorm.DB }

func (s *PolicyService) List(ctx context.Context) ([]models.EmbassyToolPolicy, error) {
	rows := []models.EmbassyToolPolicy{}
	return rows, s.DB.WithContext(ctx).Order("peer, tool").Find(&rows).Error
}

// Put creates or replaces the rule for (peer, tool).
func (s *PolicyService) Put(ctx context.Context, operator string, in PolicyInputRule) (*models.EmbassyToolPolicy, error) {
	in, err := normalizeRule(in)
	if err != nil {
		return nil, err
	}
	row := &models.EmbassyToolPolicy{Peer: in.Peer, Tool: in.Tool, Mode: in.Mode, UpdatedBy: strings.ToLower(operator)}
	err = s.DB.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "peer"}, {Name: "tool"}},
		DoUpdates: clause.AssignmentColumns([]string{"mode", "updated_by", "updated_at"}),
	}).Create(row).Error
	if err != nil {
		return nil, err
	}
	if err := s.DB.WithContext(ctx).Where("peer = ? AND tool = ?", in.Peer, in.Tool).Take(row).Error; err != nil {
		return nil, err
	}
	writeAudit(ctx, s.DB, models.EmbassyAudit{Actor: strings.ToLower(operator), Action: AuditPolicySet, Peer: in.Peer,
		Result: in.Mode, Detail: "tool=" + in.Tool})
	return row, nil
}

func (s *PolicyService) Delete(ctx context.Context, operator string, id uint) error {
	var row models.EmbassyToolPolicy
	err := s.DB.WithContext(ctx).Where("id = ?", id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if err := s.DB.WithContext(ctx).Delete(&row).Error; err != nil {
		return err
	}
	writeAudit(ctx, s.DB, models.EmbassyAudit{Actor: strings.ToLower(operator), Action: AuditPolicyDelete, Peer: row.Peer,
		Result: "deleted", Detail: "tool=" + row.Tool + " mode=" + row.Mode})
	return nil
}

// ── Inbound limits (#19) ───────────────────────────────────────────────────

// DBLimiter enforces ADR §8's local limits from the job rows themselves (no
// extra state, survives restarts, identical across replicas sharing the DB):
//
//   - RPM: JobCreated rows from the peer in the last Window (every attempt
//     counts, rejected ones included — each one costs this node a reject tx)
//   - MaxOpenPerPeer / MaxOpenTotal: ADMITTED, unfinished inbound jobs (a
//     flood rejected early never occupies another peer's room)
//   - BytesPerHour: admitted payload bytes from the peer in the last hour
//
// Concurrent registrations can overshoot a cap by at most the worker's
// activity concurrency (counts are not taken under a lock). Zero = no limit.
type DBLimiter struct {
	DB             *gorm.DB
	RPM            int
	Window         time.Duration // default 1 minute
	MaxOpenPerPeer int
	MaxOpenTotal   int
	BytesPerHour   int64
	Now            func() time.Time
}

var terminalStates = []string{models.EmbassyJobCompleted, models.EmbassyJobRejected, models.EmbassyJobCancelled,
	models.EmbassyJobExpired, models.EmbassyJobFailed}

func (l *DBLimiter) Allow(ctx context.Context, in LimitInput) (bool, error) {
	now := time.Now
	if l.Now != nil {
		now = l.Now
	}
	t := now().UTC()
	window := l.Window
	if window <= 0 {
		window = time.Minute
	}
	peer := in.From.Hex()
	base := func() *gorm.DB {
		return embassydb.NewJobs(l.DB).Query(ctx).Where("direction = ?", models.EmbassyJobIn)
	}
	var n int64
	if l.RPM > 0 {
		if err := base().Where("peer = ? AND created_at >= ?", peer, t.Add(-window)).Count(&n).Error; err != nil {
			return false, err
		}
		if n > int64(l.RPM) {
			return false, nil
		}
	}
	open := func() *gorm.DB {
		return base().Where("id <> ? AND admitted_at IS NOT NULL AND state NOT IN ?", in.RowID, terminalStates)
	}
	if l.MaxOpenPerPeer > 0 {
		if err := open().Where("peer = ?", peer).Count(&n).Error; err != nil {
			return false, err
		}
		if n >= int64(l.MaxOpenPerPeer) {
			return false, nil
		}
	}
	if l.MaxOpenTotal > 0 {
		if err := open().Count(&n).Error; err != nil {
			return false, err
		}
		if n >= int64(l.MaxOpenTotal) {
			return false, nil
		}
	}
	if l.BytesPerHour > 0 {
		var sum struct{ Total int64 }
		if err := base().Select("COALESCE(SUM(payload_size), 0) AS total").
			Where("peer = ? AND id <> ? AND admitted_at IS NOT NULL AND admitted_at >= ?", peer, in.RowID, t.Add(-time.Hour)).
			Scan(&sum).Error; err != nil {
			return false, err
		}
		if sum.Total+int64(in.PayloadSize) > l.BytesPerHour {
			return false, nil
		}
	}
	return true, nil
}
