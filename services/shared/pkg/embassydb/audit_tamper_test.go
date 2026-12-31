package embassydb

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"sort"
	"testing"

	"gorm.io/gorm"
)

// SC-6 / F-TST-08 tamper bench (plan §7 Doğrulama, §12.1): on a 1000-entry
// chain, k ∈ {1, 2, 10} distinct entries are edited, deleted or moved one position,
// 50 trials per k. Every trial must be detected (100 %) and Verify must
// report the lowest tampered index as FirstBrokenIdx. Each trial runs in a
// transaction that is rolled back, so the chain is pristine again before
// the next one. The seed is fixed so a failure is reproducible.

const (
	tamperChainLen = 1000
	tamperTrials   = 50
	tamperSeed     = 0x5c6
)

// tamperKinds each change one column of an entry to a value that differs
// from the original, so no mutation is a silent no-op.
var tamperKinds = []struct {
	name string
	sql  string
	arg  func(idx int64) any
}{
	{"payload_refs", `UPDATE embassy_audit_entries SET payload_refs = ? WHERE idx = ?`,
		func(idx int64) any { return fmt.Sprintf(`{"tampered":"%d"}`, idx) }},
	{"event_type", `UPDATE embassy_audit_entries SET event_type = event_type || '_X' WHERE idx = ?`, nil},
	{"actor", `UPDATE embassy_audit_entries SET actor = actor || 'x' WHERE idx = ?`, nil},
	{"ts", `UPDATE embassy_audit_entries SET ts = ts + 1 WHERE idx = ?`, nil},
	{"entry_hash", `UPDATE embassy_audit_entries SET entry_hash = ? WHERE idx = ?`,
		func(idx int64) any { return forgedHash("entry", idx) }},
	{"prev_hash", `UPDATE embassy_audit_entries SET prev_hash = ? WHERE idx = ?`,
		func(idx int64) any { return forgedHash("prev", idx) }},
}

func forgedHash(tag string, idx int64) string {
	return hexHash(sha256.Sum256([]byte(fmt.Sprintf("tamper-%s-%d", tag, idx))))
}

func TestAuditLog_TamperBench(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		ctx := context.Background()
		l := NewAuditLog(db)
		for i := 0; i < tamperChainLen; i++ {
			if _, err := l.Append(ctx, rec([]string{"RUN_STARTED", "REPORT_APPROVED", "LOGIN"}[i%3], i)); err != nil {
				t.Fatal(err)
			}
		}
		if res, err := l.Verify(ctx, 0, 0); err != nil || !res.Valid {
			t.Fatalf("pristine chain: %+v %v", res, err)
		}
		allowTamper(t, db)

		rng := rand.New(rand.NewPCG(tamperSeed, tamperSeed))
		for _, k := range []int{1, 2, 10} {
			detected, exact := 0, 0
			for trial := 0; trial < tamperTrials; trial++ {
				// Keep a successor as witness. A move exchanges an entry with its neighbour.
				picked := rng.Perm(tamperChainLen / 2)[:k]
				idxs := make([]int64, k)
				for i, p := range picked {
					idxs[i] = int64(2*p + 1)
				}
				sort.Slice(idxs, func(a, b int) bool { return idxs[a] < idxs[b] })

				tx := db.Begin()
				if tx.Error != nil {
					t.Fatal(tx.Error)
				}
				var kinds []string
				for _, idx := range idxs {
					if trial%3 != 0 {
						query := "DELETE FROM embassy_audit_entries WHERE idx = ?"
						args := []any{idx}
						if trial%3 == 2 {
							// An unused positive index avoids unique-key conflicts during the swap.
							for _, pair := range [][2]int64{{idx, tamperChainLen + 1}, {idx + 1, idx}, {tamperChainLen + 1, idx + 1}} {
								if err := tx.Exec("UPDATE embassy_audit_entries SET idx=? WHERE idx=?", pair[1], pair[0]).Error; err != nil {
									tx.Rollback()
									t.Fatal(err)
								}
							}
							continue
						}
						if err := tx.Exec(query, args...).Error; err != nil {
							tx.Rollback()
							t.Fatal(err)
						}
						continue
					}
					m := tamperKinds[rng.IntN(len(tamperKinds))]
					kinds = append(kinds, m.name)
					args := []any{idx}
					if m.arg != nil {
						args = []any{m.arg(idx), idx}
					}
					if err := tx.Exec(m.sql, args...).Error; err != nil {
						tx.Rollback()
						t.Fatalf("k=%d trial %d: tamper %s@%d: %v", k, trial, m.name, idx, err)
					}
				}
				res, err := NewAuditLog(tx).Verify(ctx, 0, 0)
				tx.Rollback()
				if err != nil {
					t.Fatalf("k=%d trial %d: verify: %v", k, trial, err)
				}
				if !res.Valid && res.FirstBrokenIdx != nil {
					detected++
					if *res.FirstBrokenIdx == idxs[0] {
						exact++
					} else {
						t.Errorf("k=%d trial %d: tampered %v (%v), first broken reported %d", k, trial, idxs, kinds, *res.FirstBrokenIdx)
					}
				} else {
					t.Errorf("k=%d trial %d: tamper of %v (%v) NOT detected: %+v", k, trial, idxs, kinds, res)
				}
			}
			t.Logf("SC-6 k=%d: detected %d/%d, first broken idx exact %d/%d", k, detected, tamperTrials, exact, tamperTrials)
		}

		// Rollbacks left the chain intact.
		if res, err := l.Verify(ctx, 0, 0); err != nil || !res.Valid || res.CheckedCount != tamperChainLen {
			t.Fatalf("chain after bench: %+v %v", res, err)
		}
	})
}
