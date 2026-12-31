// Terms of a tool link (tools, limits, expiry) and the usage counted
// against them.

package embassyjobs

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/models"
	"gorm.io/gorm"
)

// LinkTerms uses an object in the existing scope dictionary. A legacy
// reader expecting []string fails closed instead of dropping the terms.
type LinkTerms struct {
	V            int      `json:"v"`
	Tools        []string `json:"tools"`
	CallsPerHour int64    `json:"callsPerHour"`
	ValidUntil   int64    `json:"validUntil"`
}

// Canonical returns the terms' canonical JSON and its Keccak-256 hash, the
// value both nodes compare.
func (t LinkTerms) Canonical() (string, [32]byte, error) {
	tools, _, err := NormalizeScope(t.Tools, false)
	if err != nil {
		return "", [32]byte{}, err
	}
	if t.V != 2 || t.CallsPerHour < 1 || t.CallsPerHour > 9007199254740991 || t.ValidUntil < 1 || t.ValidUntil > 253402300799 {
		return "", [32]byte{}, linkErr(400, "invalid_terms", "invalid scope version, quota or expiry")
	}
	// Use the chain's JCS encoder for UTF-16 order and escaping.
	list := strings.TrimSuffix(strings.TrimPrefix(string(chain.ScopeCanonicalJSON(tools)), `{"tools":`), `,"v":1}`)
	raw := fmt.Sprintf(`{"callsPerHour":%d,"tools":%s,"v":2,"validUntil":%d}`, t.CallsPerHour, list, t.ValidUntil)
	return raw, chain.Keccak256Hash([]byte(raw)), nil
}

// DecodeScope reads stored terms and refuses them when they do not match
// hash. Terms are nil for the older list-of-tools form.
func DecodeScope(raw, hash string) ([]string, *LinkTerms, error) {
	if strings.HasPrefix(strings.TrimSpace(raw), "[") {
		var tools []string
		if err := json.Unmarshal([]byte(raw), &tools); err != nil {
			return nil, nil, err
		}
		if chaintq.HashHex(chain.ScopeHash(tools)) != strings.TrimPrefix(hash, "0x") {
			return nil, nil, fmt.Errorf("scope hash mismatch")
		}
		return tools, nil, nil
	}
	var t LinkTerms
	if err := json.Unmarshal([]byte(raw), &t); err != nil {
		return nil, nil, err
	}
	canonical, h, err := t.Canonical()
	if err != nil || canonical != raw || chaintq.HashHex(h) != strings.TrimPrefix(hash, "0x") {
		return nil, nil, fmt.Errorf("invalid link scope")
	}
	return t.Tools, &t, nil
}

func (a *Activities) jobTerms(ctx context.Context, row *models.EmbassyJob) (*LinkTerms, error) {
	if _, ok := a.Scopes.(*DBScopeProvider); !ok {
		return nil, nil
	}
	var scope models.EmbassyLinkScope
	res := a.DB.WithContext(ctx).Where("from_node = ? AND to_node = ? AND link_version = ? AND kind = ?", row.Peer, a.Self.Hex(), row.LinkVersion, models.EmbassyScopeAgreed).Limit(1).Find(&scope)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, fmt.Errorf("missing agreed scope")
	}
	_, terms, err := DecodeScope(scope.ToolsJSON, scope.ScopeHash)
	return terms, err
}

// ReserveAcceptance runs after human approval, before the durable accept
// intent. The job's unique (direction, job_id) is the idempotency key.
func (a *Activities) ReserveAcceptance(ctx context.Context, id uint) (uint8, error) {
	row, err := a.loadRow(ctx, id, models.EmbassyJobIn)
	if err != nil {
		return 0, err
	}
	return a.reserve(ctx, row, time.Now)
}

func (a *Activities) reserve(ctx context.Context, row *models.EmbassyJob, clock func() time.Time) (uint8, error) {
	terms, err := a.jobTerms(ctx, row)
	if err != nil || terms == nil {
		return 0, err
	}
	var reason uint8
	err = a.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Serialize the direction across workers and agreement versions.
		if tx.Dialector.Name() == "postgres" {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", row.Peer+a.Self.Hex()).Error; err != nil {
				return err
			}
		}
		store := embassydb.NewJobs(tx)
		fresh, err := store.Get(ctx, row.ID, models.EmbassyJobIn)
		if err != nil {
			return err
		}
		if models.EmbassyJobTerminal(fresh.State) {
			return embassydb.ErrConflict
		}
		if fresh.QuotaAt != nil {
			*row = *fresh
			return nil
		}
		now := clock().UTC()
		if now.Unix() >= terms.ValidUntil {
			reason = uint8(chain.ReasonLink)
			return nil
		}
		var used int64
		if err := usage(tx, row.Peer, now).Count(&used).Error; err != nil {
			return err
		}
		if used >= terms.CallsPerHour {
			reason = uint8(chain.ReasonQuota)
			return nil
		}
		if err := store.Update(ctx, fresh, map[string]any{"quota_at": now}); err != nil {
			return err
		}
		fresh.QuotaAt = &now
		*row = *fresh
		return nil
	})
	return reason, err
}
func usage(db *gorm.DB, peer string, now time.Time) *gorm.DB {
	return embassydb.NewJobs(db).Query(db.Statement.Context).Where("direction = ? AND peer = ? AND quota_at > ? AND state NOT IN ?", models.EmbassyJobIn, peer, now.Add(-time.Hour), []string{models.EmbassyJobCancelled, models.EmbassyJobRejected})
}

func (s *LinksService) document(ctx context.Context, from, to, hash string) ([]string, *LinkTerms) {
	if hash == "" {
		return nil, nil
	}
	var r models.EmbassyScopeList
	if s.DB.WithContext(ctx).Where("from_node = ? AND to_node = ? AND scope_hash = ?", from, to, hash).Take(&r).Error != nil {
		return nil, nil
	}
	tools, t, _ := DecodeScope(r.ToolsJSON, hash)
	return tools, t
}
