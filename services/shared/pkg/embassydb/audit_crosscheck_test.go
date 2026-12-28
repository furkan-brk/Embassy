package embassydb

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"testing"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/crypto"
	"gorm.io/gorm"
)

func insertChainEvent(t *testing.T, db *gorm.DB, blk uint64, logIdx uint, txHash, name string, payload map[string]any) {
	t.Helper()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	err = db.Exec(`INSERT INTO embassy_chain_events (chain_id, tx_hash, log_index, block_number, contract, event_name, payload, processed_at)
		VALUES (31337, ?, ?, ?, '0x000000000000000000000000000000000000c0de', ?, ?, 1000)`,
		txHash, logIdx, blk, name, string(raw)).Error
	if err != nil {
		t.Fatal(err)
	}
}

func insertCheckpoint(t *testing.T, db *gorm.DB, blk uint64) {
	t.Helper()
	err := db.Exec(`INSERT INTO embassy_chain_checkpoint (chain_id, last_finalized_block, updated_at)
		VALUES (31337, ?, 1000) ON CONFLICT (chain_id) DO UPDATE SET last_finalized_block = excluded.last_finalized_block`, blk).Error
	if err != nil {
		t.Fatal(err)
	}
}

func testReportIDHex(uid string) string {
	return hex.EncodeToString(crypto.Keccak256([]byte("agenttale-report:" + uid)))
}

func TestAuditLog_CrossCheckChainEvents_FullLifecycleAndMismatches(t *testing.T) {
	forEachDB(t, func(t *testing.T, db *gorm.DB) {
		ctx := context.Background()
		log := NewAuditLog(db)

		const (
			reqAddr   = "0x1111111111111111111111111111111111111111"
			provAddr  = "0x2222222222222222222222222222222222222222"
			otherA    = "0x3333333333333333333333333333333333333333"
			otherB    = "0x4444444444444444444444444444444444444444"
			agrID     = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
			otherAgr  = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
			termsHash = "1111111111111111111111111111111111111111111111111111111111111111"
			hash1     = "2222222222222222222222222222222222222222222222222222222222222222"
			hash2     = "3333333333333333333333333333333333333333333333333333333333333333"
			badComp   = "4444444444444444444444444444444444444444444444444444444444444444"
			txProp    = "0xaaaa000000000000000000000000000000000000000000000000000000000001"
			txAcc     = "0xaaaa000000000000000000000000000000000000000000000000000000000002"
			txAnc1    = "0xaaaa000000000000000000000000000000000000000000000000000000000003"
			txRec1    = "0xaaaa000000000000000000000000000000000000000000000000000000000004"
			txAnc2    = "0xaaaa000000000000000000000000000000000000000000000000000000000005"
			txDisp2   = "0xaaaa000000000000000000000000000000000000000000000000000000000006"
		)

		// 1. Before any finalized projection exists, result is partial.
		res, err := log.CrossCheckChainEvents(ctx, reqAddr)
		if err != nil {
			t.Fatal(err)
		}
		if res.Status != "partial" || res.Scope != "no_projection" || !res.Match {
			t.Fatalf("empty projection = %+v", res)
		}

		// Populate finalized on-chain events: our agreement + unrelated third-party agreement.
		insertCheckpoint(t, db, 120)
		insertChainEvent(t, db, 90, 0, "0x9999000000000000000000000000000000000000000000000000000000000001", "AgreementProposed", map[string]any{
			"agreementID": otherAgr, "requester": otherA, "provider": otherB, "termsHash": termsHash,
		})
		insertChainEvent(t, db, 100, 0, txProp, "AgreementProposed", map[string]any{
			"agreementID": agrID, "requester": reqAddr, "provider": provAddr, "termsHash": termsHash,
		})
		insertChainEvent(t, db, 101, 0, txAcc, "AgreementAccepted", map[string]any{
			"agreementID": agrID, "by": provAddr,
		})
		rep1 := testReportIDHex("rep-1")
		rep2 := testReportIDHex("rep-2")
		insertChainEvent(t, db, 102, 0, txAnc1, "ReportAnchored", map[string]any{
			"agreementID": agrID, "reportID": rep1, "provider": provAddr, "contentHash": hash1,
		})
		insertChainEvent(t, db, 103, 0, txRec1, "ReceiptConfirmed", map[string]any{
			"agreementID": agrID, "reportID": rep1, "requester": reqAddr, "confirmed": 1,
		})
		insertChainEvent(t, db, 104, 0, txAnc2, "ReportAnchored", map[string]any{
			"agreementID": agrID, "reportID": rep2, "provider": provAddr, "contentHash": hash2,
		})
		insertChainEvent(t, db, 105, 0, txDisp2, "ReportDisputed", map[string]any{
			"agreementID": agrID, "reportID": rep2, "requester": reqAddr, "computedHash": badComp,
		})

		// 2. With no local entries, requester sees AgreementProposed as first missing event.
		res, err = log.CrossCheckChainEvents(ctx, reqAddr)
		if err != nil {
			t.Fatal(err)
		}
		if res.Match || res.Status != "mismatch" || res.FirstMismatch == nil ||
			res.FirstMismatch.Kind != "missing_local_entry" || res.FirstMismatch.ChainEvent != "AgreementProposed" {
			t.Fatalf("missing proposal = %+v (first=%+v)", res, res.FirstMismatch)
		}

		// 3. Append matching requester audit entries; third-party agreement must be ignored.
		for _, r := range []embassyports.AuditRecord{
			{EventType: "AGREEMENT_PROPOSED", Actor: reqAddr, PayloadRefs: map[string]string{
				"agreement": "0x" + agrID, "terms_hash": termsHash, "tx": txProp,
			}},
			{EventType: "AGREEMENT_ACTIVATED", Actor: "chain", PayloadRefs: map[string]string{
				"agreement": "0x" + agrID, "to": "active", "chain_status": "active",
			}},
			{EventType: "REPORT_RECEIVED", Actor: provAddr, PayloadRefs: map[string]string{
				"agreement_id": "0x" + agrID, "report_uid": "rep-1", "anchored_hash": "0x" + hash1, "status": "verified",
			}},
			{EventType: "REPORT_RECEIPT_CONFIRMED", Actor: reqAddr, PayloadRefs: map[string]string{
				"agreement_id": "0x" + agrID, "report_uid": "rep-1", "tx": txRec1,
			}},
			{EventType: "REPORT_RECEIVED", Actor: provAddr, PayloadRefs: map[string]string{
				"agreement_id": "0x" + agrID, "report_uid": "rep-2", "anchored_hash": "0x" + hash2, "status": "disputed",
			}},
			{EventType: "REPORT_DISPUTED", Actor: reqAddr, PayloadRefs: map[string]string{
				"agreement_id": "0x" + agrID, "report_uid": "rep-2", "tx": txDisp2, "computed_hash": "0x" + badComp,
			}},
		} {
			if _, err := log.Append(ctx, r); err != nil {
				t.Fatal(err)
			}
		}

		res, err = log.CrossCheckChainEvents(ctx, reqAddr)
		if err != nil {
			t.Fatal(err)
		}
		if !res.Match || res.Status != "matched" || res.CheckedCount != 6 || res.MatchedCount != 6 || res.MismatchCount != 0 {
			t.Fatalf("requester matched = %+v (first=%+v)", res, res.FirstMismatch)
		}

		// 4. Provider view: missing provider entries flagged at AgreementProposed (since accepted).
		resProv, err := log.CrossCheckChainEvents(ctx, provAddr)
		if err != nil {
			t.Fatal(err)
		}
		if resProv.Match || resProv.FirstMismatch == nil || resProv.FirstMismatch.ChainEvent != "AgreementProposed" {
			t.Fatalf("provider missing = %+v (first=%+v)", resProv, resProv.FirstMismatch)
		}

		// Append provider entries with a tampered content_hash on rep-2 -> caught as hash_mismatch.
		for _, r := range []embassyports.AuditRecord{
			{EventType: "AGREEMENT_RECEIVED", Actor: reqAddr, PayloadRefs: map[string]string{
				"agreement": "0x" + agrID, "terms_hash": termsHash,
			}},
			{EventType: "AGREEMENT_ACCEPTED", Actor: provAddr, PayloadRefs: map[string]string{
				"agreement": "0x" + agrID, "tx": txAcc,
			}},
			{EventType: "REPORT_ANCHOR_SUBMITTED", Actor: provAddr, PayloadRefs: map[string]string{
				"agreement_id": "0x" + agrID, "report_uid": "rep-1", "content_hash": "0x" + hash1, "tx": txAnc1,
			}},
			{EventType: "REPORT_ANCHORED", Actor: provAddr, PayloadRefs: map[string]string{
				"agreement_id": "0x" + agrID, "report_uid": "rep-2", "content_hash": "0x" + badComp,
			}},
		} {
			if _, err := log.Append(ctx, r); err != nil {
				t.Fatal(err)
			}
		}
		resProv, err = log.CrossCheckChainEvents(ctx, provAddr)
		if err != nil {
			t.Fatal(err)
		}
		if resProv.Match || resProv.FirstMismatch == nil ||
			resProv.FirstMismatch.Kind != "hash_mismatch" ||
			resProv.FirstMismatch.ChainEvent != "ReportAnchored" ||
			resProv.FirstMismatch.Field != "content_hash" ||
			resProv.FirstMismatch.LocalIdx == nil {
			t.Fatalf("provider hash mismatch = %+v (first=%+v)", resProv, resProv.FirstMismatch)
		}
	})
}
