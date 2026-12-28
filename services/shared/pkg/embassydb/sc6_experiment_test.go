package embassydb

import (
	"context"
	"fmt"
	"math/rand/v2"
	"sort"
	"testing"
	"time"

	"github.com/agenttale/shared/pkg/canon"
	"gorm.io/gorm"
)

// TestAuditLog_SC6Experiment1000Entries runs the defense-grade SC-6 tamper
// experiment on a 1,000-entry hash-chained audit log:
//   - k in {1, 2, 10} distinct entries, 50 trials per k = 150 trials total
//   - Mutation categories cycled across modification, deletion, and reordering
//   - Every trial must be detected (100%) and report the exact lowest affected index.
func TestAuditLog_SC6Experiment1000Entries(t *testing.T) {
	if testing.Short() {
		t.Skip("short")
	}
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		ctx := context.Background()
		const chainLen = 1000
		const trialsPerK = 50
		const seed = 0x5c601000

		// Build pristine 1,000-entry chain via batch insert using real canon.AuditEntryHash.
		rows := make([]auditEntryRow, 0, chainLen)
		prev := canon.GenesisPrevHash
		for i := int64(1); i <= chainLen; i++ {
			evType := []string{"RUN_STARTED", "REPORT_APPROVED", "LOGIN"}[i%3]
			refs := map[string]string{"n": fmt.Sprint(i), "report": fmt.Sprintf("r-%d", i%17)}
			ts := int64(1_735_000_000_000) + i
			ph, eh, err := computeEntry(prev, i, ts, evType, "0xabc", refs, 1)
			if err != nil {
				t.Fatal(err)
			}
			rows = append(rows, auditEntryRow{
				Idx:           i,
				Ts:            ts,
				EventType:     evType,
				Actor:         "0xabc",
				PayloadRefs:   fmt.Sprintf(`{"n":"%d","report":"r-%d"}`, i, i%17),
				PayloadHash:   hexHash(ph),
				PrevHash:      hexHash(prev),
				EntryHash:     hexHash(eh),
				FormatVersion: 1,
			})
			prev = eh
		}
		if err := db.CreateInBatches(rows, 250).Error; err != nil {
			t.Fatal(err)
		}
		l := NewAuditLog(db)
		if res, err := l.Verify(ctx, 0, 0); err != nil || !res.Valid || res.CheckedCount != chainLen {
			t.Fatalf("pristine 1000-entry chain failed: %+v %v", res, err)
		}
		allowTamper(t, db)

		rng := rand.New(rand.NewPCG(seed, seed))
		categories := []string{"modify", "delete", "reorder"}
		catStats := map[string][2]int{} // [detected, exact]
		totalDetected, totalExact, totalTrials := 0, 0, 0
		var totalVerifyDur time.Duration

		for _, k := range []int{1, 2, 10} {
			detected, exact := 0, 0
			for trial := 0; trial < trialsPerK; trial++ {
				totalTrials++
				cat := categories[trial%len(categories)]
				picked := rng.Perm(chainLen)[:k]
				idxs := make([]int64, k)
				for i, p := range picked {
					idxs[i] = int64(p + 1)
				}
				sort.Slice(idxs, func(a, b int) bool { return idxs[a] < idxs[b] })
				wantBroken := idxs[0]

				tx := db.Begin()
				if tx.Error != nil {
					t.Fatal(tx.Error)
				}
				switch cat {
				case "modify":
					for _, idx := range idxs {
						m := tamperKinds[rng.IntN(len(tamperKinds))]
						args := []any{idx}
						if m.arg != nil {
							args = []any{m.arg(idx), idx}
						}
						if err := tx.Exec(m.sql, args...).Error; err != nil {
							tx.Rollback()
							t.Fatalf("k=%d trial=%d modify@%d: %v", k, trial, idx, err)
						}
					}
				case "delete":
					for _, idx := range idxs {
						if err := tx.Exec(`DELETE FROM embassy_audit_entries WHERE idx = ?`, idx).Error; err != nil {
							tx.Rollback()
							t.Fatalf("k=%d trial=%d delete@%d: %v", k, trial, idx, err)
						}
					}
				case "reorder":
					// Swap each targeted index with its neighbor (or chainLen for boundary) so
					// every chosen entry breaks order/linkage; lowest affected index is bounded.
					minAffected := int64(chainLen + 1)
					for _, idx := range idxs {
						partner := idx + 1
						if partner > chainLen {
							partner = idx - 1
						}
						lo, hi := idx, partner
						if partner < idx {
							lo, hi = partner, idx
						}
						if lo < minAffected {
							minAffected = lo
						}
						const tempIdx = int64(-999999)
						if err := tx.Exec(`UPDATE embassy_audit_entries SET idx = ? WHERE idx = ?`, tempIdx, lo).Error; err != nil {
							tx.Rollback()
							t.Fatalf("k=%d trial=%d reorder temp: %v", k, trial, err)
						}
						if err := tx.Exec(`UPDATE embassy_audit_entries SET idx = ? WHERE idx = ?`, lo, hi).Error; err != nil {
							tx.Rollback()
							t.Fatalf("k=%d trial=%d reorder hi->lo: %v", k, trial, err)
						}
						if err := tx.Exec(`UPDATE embassy_audit_entries SET idx = ? WHERE idx = ?`, hi, tempIdx).Error; err != nil {
							tx.Rollback()
							t.Fatalf("k=%d trial=%d reorder temp->hi: %v", k, trial, err)
						}
					}
					wantBroken = minAffected
				}

				start := time.Now()
				res, err := NewAuditLog(tx).Verify(ctx, 0, 0)
				totalVerifyDur += time.Since(start)
				tx.Rollback()
				if err != nil {
					t.Fatalf("k=%d trial=%d (%s) verify error: %v", k, trial, cat, err)
				}
				cs := catStats[cat]
				if !res.Valid && res.FirstBrokenIdx != nil {
					detected++
					totalDetected++
					cs[0]++
					if *res.FirstBrokenIdx == wantBroken {
						exact++
						totalExact++
						cs[1]++
					} else {
						t.Errorf("k=%d trial=%d (%s): want firstBroken=%d, got %d (idxs=%v)", k, trial, cat, wantBroken, *res.FirstBrokenIdx, idxs)
					}
				} else {
					t.Errorf("k=%d trial=%d (%s): NOT detected (idxs=%v)", k, trial, cat, idxs)
				}
				catStats[cat] = cs
			}
			t.Logf("SC-6-1000 k=%d: detected %d/%d, exact_first_idx %d/%d", k, detected, trialsPerK, exact, trialsPerK)
		}
		for _, cat := range categories {
			cs := catStats[cat]
			t.Logf("SC-6-1000 category=%s: detected=%d exact=%d", cat, cs[0], cs[1])
		}
		t.Logf("SC-6-1000 TOTAL: trials=%d detected=%d/%d (%.1f%%) exact=%d/%d (%.1f%%) mean_verify=%s",
			totalTrials, totalDetected, totalTrials, 100*float64(totalDetected)/float64(totalTrials),
			totalExact, totalTrials, 100*float64(totalExact)/float64(totalTrials),
			totalVerifyDur/time.Duration(totalTrials))
	})
}
