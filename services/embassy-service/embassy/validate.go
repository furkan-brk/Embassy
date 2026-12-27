// Test-calls a new toolset and checks the health of active ones
// periodically.

package embassy

import (
	"context"
	"log"
	"time"

	"github.com/agenttale/shared/pkg/database"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/safego"
)

// healthCheckInterval is the cadence of the periodic toolset health pass.
const healthCheckInterval = 1 * time.Hour

// ValidateToolSet health-checks one toolset's active tools and updates their
// status. Only side-effect-free GET tools without path parameters are actually
// called — probing a POST /orders endpoint "to see if it works" would mutate
// the owner's upstream. Tools that can't be safely probed keep their status.
//
// Returns (checked, broken).
func (s *Service) ValidateToolSet(ctx context.Context, exec *Executor, slug string) (int, int, error) {
	ts, defs, err := s.GetBySlug(slug)
	if err != nil {
		return 0, 0, err
	}
	// A peer toolset has nothing to probe — a "probe" would submit a federation
	// job to another institution — and its status belongs to the embassyjobs
	// sync (it follows the link), which this pass must not overwrite.
	if ts.Kind == KindEmbassyPeer {
		return 0, 0, nil
	}
	checked, broken := 0, 0
	for i := range defs {
		def := &defs[i]
		if def.Status != "active" && def.Status != "broken" {
			continue // pending tools wait for human approval
		}
		if def.HTTPMethod != "GET" || hasPathParams(def.PathTemplate) {
			continue
		}
		checked++
		res, err := exec.Call(ctx, ts, defs[i:i+1], ts.OwnerWallet, "health", def.Name, map[string]any{}, 0)
		now := time.Now()
		if err != nil || res == nil || res.IsError {
			broken++
			_ = database.DB.Model(def).Update("status", "broken").Error
			continue
		}
		_ = database.DB.Model(def).Updates(map[string]any{"status": "active", "last_ok": &now}).Error
	}

	// Toolset-level status: broken when every probeable tool failed, degraded
	// when some did, active otherwise.
	newStatus := "active"
	if checked > 0 && broken == checked {
		newStatus = "broken"
	} else if broken > 0 {
		newStatus = "degraded"
	}
	if ts.Status != newStatus {
		_ = database.DB.Model(ts).Update("status", newStatus).Error
	}
	s.cache.DeletePrefix(cachePrefix)
	s.bustToolsetCaches()
	return checked, broken, nil
}

// hasPathParams reports whether the template still needs arguments.
func hasPathParams(tpl string) bool {
	for i := 0; i < len(tpl); i++ {
		if tpl[i] == '{' {
			return true
		}
	}
	return false
}

// StartHealthChecker launches the periodic health pass over all toolsets.
// In-process ticker (same trade-off as the mission scheduler's Temporal-off
// fallback): a missed tick only delays a status flip, so durability isn't
// worth a workflow here.
func (s *Service) StartHealthChecker(exec *Executor) {
	safego.Go("mcpbridge-health-checker", func() {
		t := time.NewTicker(healthCheckInterval)
		defer t.Stop()
		for range t.C {
			s.runHealthCheckPass(exec)
		}
	})
}

// runHealthCheckPass runs one health-check tick, recovering a panic on its
// own so a single bad pass (e.g. a malformed upstream response tripping a
// bug in ValidateToolSet) can't permanently kill the periodic checker for
// the rest of the process's life — only the outer ticker goroutine is
// wrapped by StartHealthChecker's safego.Go, and that only protects against
// the loop itself panicking, not each iteration.
func (s *Service) runHealthCheckPass(exec *Executor) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[embassy] health-check pass panicked (recovered): %v", r)
		}
	}()
	if database.DB == nil {
		return
	}
	var slugs []string
	if err := database.DB.Model(&models.ToolSet{}).Pluck("slug", &slugs).Error; err != nil {
		return
	}
	for _, slug := range slugs {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		checked, broken, err := s.ValidateToolSet(ctx, exec, slug)
		cancel()
		if err != nil {
			log.Printf("[embassy] health-check %s failed: %v", slug, err)
		} else if broken > 0 {
			log.Printf("[embassy] health-check %s: %d/%d probeable tools broken", slug, broken, checked)
		}
	}
}
