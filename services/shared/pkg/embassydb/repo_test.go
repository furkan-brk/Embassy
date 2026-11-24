package embassydb

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/agenttale/shared/pkg/embassyports"
	"gorm.io/gorm"
)

// seedParents inserts the peer and template an agreement points at.
func seedParents(t *testing.T, db *gorm.DB) {
	t.Helper()
	for _, s := range []string{
		`INSERT INTO embassy_peer_links (peer_wallet, peer_node_id, x25519_pub, ed25519_pub, key_version, endpoint) VALUES ('0xbbb', 'node-b', 'x', 'e', 1, 'https://b')`,
		`INSERT INTO embassy_report_templates (template_id, version, name, format, max_bytes, template_hash, created_at) VALUES ('stock', 1, 'Stock', 'json', 65536, 'th1', 1)`,
	} {
		if err := db.Exec(s).Error; err != nil {
			t.Fatal(err)
		}
	}
}

func newAgreement() embassyports.Agreement {
	return embassyports.Agreement{
		AgreementID: "ag-1", LocalRole: "provider", CounterpartyWallet: "0xbbb",
		RequesterWallet: "0xbbb", ProviderWallet: "0xaaa", TemplateHash: "th1",
		Terms: json.RawMessage(`{"maxRuns":3}`), TermsHash: "h1",
		ValidFrom: 1000, ValidUntil: 2000, MaxRuns: 3, Status: embassyports.AgreementProposed,
	}
}

func TestRepoInsertGetUpdate(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		seedParents(t, db)
		repo := NewRepository(db)
		ctx := context.Background()

		var saved embassyports.Agreement
		err := repo.WithTx(ctx, func(tx embassyports.RepoTx) error {
			var err error
			saved, err = tx.Agreements().Save(ctx, newAgreement())
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		if saved.Version != 1 {
			t.Fatalf("version after insert = %d", saved.Version)
		}

		err = repo.WithTx(ctx, func(tx embassyports.RepoTx) error {
			got, err := tx.Agreements().Get(ctx, "ag-1")
			if err != nil {
				return err
			}
			var terms map[string]any
			if err := json.Unmarshal(got.Terms, &terms); err != nil || terms["maxRuns"] != float64(3) {
				t.Errorf("terms round-trip = %s (%v)", got.Terms, err)
			}
			got.Status = embassyports.AgreementActive
			got.RunsApproved = 1
			updated, err := tx.Agreements().Save(ctx, got)
			if err != nil {
				return err
			}
			if updated.Version != 2 {
				t.Errorf("version after update = %d", updated.Version)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}

		// A writer still holding version 1 loses.
		err = repo.WithTx(ctx, func(tx embassyports.RepoTx) error {
			stale := saved
			stale.Status = embassyports.AgreementCancelled
			_, err := tx.Agreements().Save(ctx, stale)
			return err
		})
		if !errors.Is(err, embassyports.ErrConflict) {
			t.Fatalf("stale save err = %v, want ErrConflict", err)
		}

		_ = repo.WithTx(ctx, func(tx embassyports.RepoTx) error {
			got, err := tx.Agreements().Get(ctx, "ag-1")
			if err != nil || got.Status != embassyports.AgreementActive || got.RunsApproved != 1 || got.Version != 2 {
				t.Errorf("after conflict: %+v, %v", got, err)
			}
			if _, err := tx.Agreements().Get(ctx, "nope"); !errors.Is(err, embassyports.ErrNotFound) {
				t.Errorf("missing get err = %v", err)
			}
			list, err := tx.Agreements().List(ctx, 10)
			if err != nil || len(list) != 1 {
				t.Errorf("list = %v, %v", list, err)
			}
			return nil
		})
	})
}

func TestRepoWithTxRollsBack(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		repo := NewRepository(db)
		ctx := context.Background()
		boom := errors.New("boom")
		err := repo.WithTx(ctx, func(tx embassyports.RepoTx) error {
			if _, err := tx.Officers().Save(ctx, embassyports.Officer{WalletAddr: "0xo1", Role: "officer", CreatedAt: 1}); err != nil {
				return err
			}
			return boom
		})
		if !errors.Is(err, boom) {
			t.Fatalf("err = %v", err)
		}
		_ = repo.WithTx(ctx, func(tx embassyports.RepoTx) error {
			if _, err := tx.Officers().Get(ctx, "0xo1"); !errors.Is(err, embassyports.ErrNotFound) {
				t.Errorf("rolled-back row visible: %v", err)
			}
			return nil
		})
	})
}

// Updating a row that does not exist is a conflict, not a silent insert.
func TestRepoUpdateMissingIsConflict(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		repo := NewRepository(db)
		ctx := context.Background()
		err := repo.WithTx(ctx, func(tx embassyports.RepoTx) error {
			_, err := tx.Officers().Save(ctx, embassyports.Officer{WalletAddr: "0xghost", Role: "officer", Version: 4})
			return err
		})
		if !errors.Is(err, embassyports.ErrConflict) {
			t.Fatalf("err = %v", err)
		}
	})
}

// The whole chain agreement → assignment → run → report → envelope, plus a
// chain task, round-trips through the typed repositories.
func TestRepoAggregatesRoundTrip(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		seedParents(t, db)
		repo := NewRepository(db)
		ctx := context.Background()
		err := repo.WithTx(ctx, func(tx embassyports.RepoTx) error {
			if _, err := tx.Agreements().Save(ctx, newAgreement()); err != nil {
				return err
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Exec(`INSERT INTO embassy_agent_assignments (assignment_id, agreement_id, prompt_version, prompt_text, prompt_hash, tool_allowlist, tool_list_hash) VALUES ('as-1', 'ag-1', 1, 'p', 'ph', '[]', 'tl')`).Error; err != nil {
			t.Fatal(err)
		}

		err = repo.WithTx(ctx, func(tx embassyports.RepoTx) error {
			run, err := tx.Runs().Save(ctx, embassyports.Run{
				RunID: "run-1", AssignmentID: "as-1", Mode: embassyports.RunManual, Status: "succeeded",
				StartedAt: 10, EndedAt: 25,
				ToolTrace: []embassyports.ToolTrace{{Seq: 1, Tool: "get_stock", ArgHash: "a", ResultDigest: "r", Bytes: 9, Ms: 3}},
			})
			if err != nil {
				return err
			}
			if len(run.ToolTrace) != 1 || run.ToolTrace[0].Tool != "get_stock" {
				t.Errorf("trace = %+v", run.ToolTrace)
			}
			rep, err := tx.Reports().Save(ctx, embassyports.Report{
				ReportID: "rep-1", AgreementID: "ag-1", RunID: "run-1",
				BodyCanonical: []byte(`{"sku":"A","qty":2}`), ContentHash: "ch", Status: "pending_approval", CreatedAt: 30,
			})
			if err != nil {
				return err
			}
			if string(rep.BodyCanonical) != `{"sku":"A","qty":2}` {
				t.Errorf("body = %q", rep.BodyCanonical)
			}
			if _, err := tx.Envelopes().Save(ctx, embassyports.Envelope{
				EnvelopeID: "env-1", ReportID: "rep-1", IdempotencyKey: "idem-1", BlobPath: "outbox/env-1",
				ExpiresAt: 99, NextAttemptAt: 40, Status: "pending",
			}); err != nil {
				return err
			}
			if _, err := tx.ChainTasks().Save(ctx, embassyports.ChainTask{TaskID: "ct-1", Kind: "anchor", RefID: "rep-1", Status: "queued", CreatedAt: 50}); err != nil {
				return err
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}

		_ = repo.WithTx(ctx, func(tx embassyports.RepoTx) error {
			run, err := tx.Runs().Get(ctx, "run-1")
			if err != nil || run.EndedAt != 25 || run.ToolTrace[0].ArgHash != "a" {
				t.Errorf("run = %+v, %v", run, err)
			}
			env, err := tx.Envelopes().Get(ctx, "env-1")
			if err != nil || env.BlobPath != "outbox/env-1" || env.ExpiresAt != 99 {
				t.Errorf("envelope = %+v, %v", env, err)
			}
			env.Attempts, env.Status = 1, "inflight"
			if env, err = tx.Envelopes().Save(ctx, env); err != nil || env.Version != 2 || env.BlobPath != "outbox/env-1" {
				t.Errorf("envelope update = %+v, %v", env, err)
			}
			ct, err := tx.ChainTasks().Get(ctx, "ct-1")
			if err != nil || ct.Kind != "anchor" || ct.CreatedAt != 50 {
				t.Errorf("chain task = %+v, %v", ct, err)
			}
			return nil
		})

		// latency_ms is derived from start/end.
		var lat int64
		db.Raw(`SELECT latency_ms FROM embassy_agent_runs WHERE run_id = 'run-1'`).Scan(&lat)
		if lat != 15 {
			t.Errorf("latency_ms = %d", lat)
		}
	})
}

func TestRepoRejectsInvalidJSON(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		seedParents(t, db)
		a := newAgreement()
		a.Terms = json.RawMessage(`{broken`)
		err := NewRepository(db).WithTx(context.Background(), func(tx embassyports.RepoTx) error {
			_, err := tx.Agreements().Save(context.Background(), a)
			return err
		})
		if err == nil {
			t.Fatal("invalid JSON accepted")
		}
	})
}
