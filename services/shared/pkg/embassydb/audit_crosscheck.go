// Cross-checks the local hash-chained audit log against finalized on-chain
// agreement and report events projected into embassy_chain_events (FR-U4).

package embassydb

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/crypto"
)

// EventCrossCheck summarizes the comparison between local audit entries and
// finalized on-chain events (AgreementProposed, AgreementAccepted,
// ReportAnchored, ReceiptConfirmed, ReportDisputed) for this node (FR-U4).
type EventCrossCheck struct {
	Status          string         `json:"status"`                     // "matched" | "mismatch" | "partial"
	Scope           string         `json:"scope"`                      // "finalized_projection" | "no_projection"
	NodeAddr        string         `json:"node_addr,omitempty"`        // lowercase 0x… node address checked
	CheckpointBlock uint64         `json:"checkpoint_block,omitempty"` // highest finalized block recorded by listener
	CheckedCount    int            `json:"checked_count"`              // node-relevant finalized on-chain events checked
	MatchedCount    int            `json:"matched_count"`
	MismatchCount   int            `json:"mismatch_count"`
	Match           bool           `json:"match"`
	FirstMismatch   *EventMismatch `json:"first_mismatch,omitempty"`
	Reason          string         `json:"reason,omitempty"`
}

// EventMismatch describes the first missing or inconsistent local audit record
// found when comparing against finalized on-chain events (FR-U4).
type EventMismatch struct {
	Kind          string   `json:"kind"` // "missing_local_entry" | "hash_mismatch" | "tx_mismatch" | "status_mismatch"
	ChainEvent    string   `json:"chain_event"`
	BlockNumber   uint64   `json:"block_number"`
	LogIndex      uint     `json:"log_index"`
	TxHash        string   `json:"tx_hash"`
	AgreementID   string   `json:"agreement_id,omitempty"`
	ReportID      string   `json:"report_id,omitempty"`
	ExpectedAudit []string `json:"expected_audit_events"`
	LocalIdx      *int64   `json:"local_idx,omitempty"`
	Field         string   `json:"field,omitempty"`
	ExpectedValue string   `json:"expected_value,omitempty"`
	ActualValue   string   `json:"actual_value,omitempty"`
	Detail        string   `json:"detail"`
}

var crossCheckEventNames = []string{
	"AgreementProposed",
	"AgreementAccepted",
	"ReportAnchored",
	"ReceiptConfirmed",
	"ReportDisputed",
}

type chainEventRow struct {
	TxHash      string `gorm:"column:tx_hash"`
	LogIndex    uint   `gorm:"column:log_index"`
	BlockNumber uint64 `gorm:"column:block_number"`
	EventName   string `gorm:"column:event_name"`
	Payload     string `gorm:"column:payload"`
}

type chainAgreementParties struct {
	Requester string
	Provider  string
	TermsHash string
}

// CrossCheckChainEvents compares local audit entries against finalized on-chain
// proposal, acceptance, report anchoring, receipt confirmation, and dispute
// events in embassy_chain_events (FR-U4).
//
// selfAddr is this node's lowercase 0x… address; only events where this node is
// the responsible party are required to appear locally, so third-party
// agreements on a shared contract never cause false mismatches.
func (l *AuditLog) CrossCheckChainEvents(ctx context.Context, selfAddr string) (EventCrossCheck, error) {
	self := normAddr(selfAddr)
	out := EventCrossCheck{
		NodeAddr: self,
	}

	var checkpoint struct {
		Count int64  `gorm:"column:cnt"`
		Block uint64 `gorm:"column:blk"`
	}
	if err := l.db.WithContext(ctx).Raw(`SELECT COUNT(*) AS cnt, COALESCE(MAX(last_finalized_block), 0) AS blk FROM embassy_chain_checkpoint`).Scan(&checkpoint).Error; err != nil {
		return out, err
	}
	out.CheckpointBlock = checkpoint.Block

	var evRows []chainEventRow
	if err := l.db.WithContext(ctx).Table("embassy_chain_events").
		Select("tx_hash, log_index, block_number, event_name, payload").
		Where("event_name IN ?", crossCheckEventNames).
		Order("block_number ASC, log_index ASC").
		Find(&evRows).Error; err != nil {
		return out, err
	}

	if checkpoint.Count == 0 && len(evRows) == 0 {
		out.Status = "partial"
		out.Scope = "no_projection"
		out.Match = true
		out.Reason = "no finalized chain event projection recorded yet"
		return out, nil
	}
	out.Scope = "finalized_projection"

	if self == "" {
		out.Status = "partial"
		out.Match = true
		out.Reason = "node address is unknown; cannot scope on-chain events to this node"
		return out, nil
	}

	// Build party map from projected agreements and AgreementProposed events so
	// subsequent events (AgreementAccepted, ReportAnchored, etc.) know roles.
	parties := map[string]chainAgreementParties{}
	var projectedAgreements []struct {
		AgreementID   string `gorm:"column:agreement_id"`
		RequesterAddr string `gorm:"column:requester_addr"`
		ProviderAddr  string `gorm:"column:provider_addr"`
		TermsHash     string `gorm:"column:terms_hash"`
	}
	if err := l.db.WithContext(ctx).Table("embassy_chain_agreements").
		Select("agreement_id, requester_addr, provider_addr, terms_hash").
		Find(&projectedAgreements).Error; err != nil {
		return out, err
	}
	for _, a := range projectedAgreements {
		aid := normHex(a.AgreementID)
		if aid != "" {
			parties[aid] = chainAgreementParties{
				Requester: normAddr(a.RequesterAddr),
				Provider:  normAddr(a.ProviderAddr),
				TermsHash: normHex(a.TermsHash),
			}
		}
	}

	// Local agreements that exist on this node (used to decide whether a
	// provider has processed a proposal off-chain).
	localAgreements := map[string]bool{}
	var localAgrRows []struct {
		AgreementID string `gorm:"column:agreement_id"`
	}
	if err := l.db.WithContext(ctx).Table("embassy_report_agreements").Select("agreement_id").Find(&localAgrRows).Error; err == nil {
		for _, r := range localAgrRows {
			localAgreements[normHex(r.AgreementID)] = true
		}
	}

	// Parse events once and note which agreements saw later lifecycle events.
	type parsedChainEvent struct {
		row          chainEventRow
		agreementID  string
		reportID     string
		requester    string
		provider     string
		by           string
		termsHash    string
		contentHash  string
		computedHash string
	}
	parsed := make([]parsedChainEvent, 0, len(evRows))
	acceptedOrLater := map[string]bool{}
	for _, r := range evRows {
		var p map[string]any
		_ = json.Unmarshal([]byte(r.Payload), &p)
		pe := parsedChainEvent{
			row:          r,
			agreementID:  normHex(mapStr(p, "agreementID", "agreementId", "agreement_id")),
			reportID:     normHex(mapStr(p, "reportID", "reportId", "report_id")),
			requester:    normAddr(mapStr(p, "requester")),
			provider:     normAddr(mapStr(p, "provider")),
			by:           normAddr(mapStr(p, "by")),
			termsHash:    normHex(mapStr(p, "termsHash", "terms_hash")),
			contentHash:  normHex(mapStr(p, "contentHash", "content_hash")),
			computedHash: normHex(mapStr(p, "computedHash", "computed_hash")),
		}
		if pe.agreementID != "" {
			cur := parties[pe.agreementID]
			if pe.requester != "" {
				cur.Requester = pe.requester
			}
			if pe.provider != "" {
				cur.Provider = pe.provider
			}
			if r.EventName == "AgreementAccepted" && cur.Provider == "" && pe.by != "" {
				cur.Provider = pe.by
			}
			if pe.termsHash != "" {
				cur.TermsHash = pe.termsHash
			}
			parties[pe.agreementID] = cur
			if r.EventName != "AgreementProposed" {
				acceptedOrLater[pe.agreementID] = true
			}
		}
		parsed = append(parsed, pe)
	}

	// Load relevant local audit entries in ascending idx order.
	auditTypes := []string{
		"AGREEMENT_PROPOSED",
		"AGREEMENT_RECEIVED",
		"AGREEMENT_TERMS_MISMATCH",
		"AGREEMENT_ACCEPTED",
		"AGREEMENT_ACTIVATED",
		"AGREEMENT_STATE_CHANGED",
		"REPORT_ANCHORED",
		"REPORT_ANCHOR_SUBMITTED",
		"REPORT_APPROVED",
		"REPORT_RECEIVED",
		"REPORT_RECEIPT_CONFIRMED",
		"REPORT_DISPUTED",
	}
	entries, err := l.Query(ctx, embassyports.AuditFilter{EventTypes: auditTypes})
	if err != nil {
		return out, err
	}

	// Index local audit entries by agreement and (agreement, report) for fast lookup.
	byAgr := map[string][]embassyports.AuditEntry{}
	byRep := map[string][]embassyports.AuditEntry{}
	for _, e := range entries {
		aid := normHex(firstRef(e.PayloadRefs, "agreement_id", "agreement"))
		if aid != "" {
			byAgr[aid] = append(byAgr[aid], e)
		}
		rid := reportIDFromRefs(e.PayloadRefs)
		if rid != "" {
			key := aid + ":" + rid
			byRep[key] = append(byRep[key], e)
			byRep[":"+rid] = append(byRep[":"+rid], e)
		}
	}

	recordMismatch := func(m EventMismatch) {
		out.MismatchCount++
		if out.FirstMismatch == nil {
			cp := m
			out.FirstMismatch = &cp
		}
	}

	for _, pe := range parsed {
		pt := parties[pe.agreementID]
		isReq := pt.Requester == self || pe.requester == self
		isProv := pt.Provider == self || pe.provider == self
		if !isReq && !isProv {
			continue
		}

		txNorm := normHex(pe.row.TxHash)
		aidHex := hexWith0x(pe.agreementID)
		ridHex := hexWith0x(pe.reportID)

		switch pe.row.EventName {
		case "AgreementProposed":
			if isReq {
				out.CheckedCount++
				matches := filterAuditTypes(byAgr[pe.agreementID], "AGREEMENT_PROPOSED")
				if len(matches) == 0 {
					recordMismatch(EventMismatch{
						Kind:          "missing_local_entry",
						ChainEvent:    pe.row.EventName,
						BlockNumber:   pe.row.BlockNumber,
						LogIndex:      pe.row.LogIndex,
						TxHash:        pe.row.TxHash,
						AgreementID:   aidHex,
						ExpectedAudit: []string{"AGREEMENT_PROPOSED"},
						Detail:        fmt.Sprintf("finalized AgreementProposed for %s has no local AGREEMENT_PROPOSED audit entry", aidHex),
					})
					continue
				}
				if m := verifyAgreementProposedEntry(matches, pe.row, aidHex, pe.termsHash, txNorm, []string{"AGREEMENT_PROPOSED"}); m != nil {
					recordMismatch(*m)
					continue
				}
				out.MatchedCount++
			}
			if isProv {
				// Provider only logs AGREEMENT_RECEIVED / AGREEMENT_TERMS_MISMATCH once
				// off-chain terms arrived or the agreement progressed locally/on-chain.
				matches := filterAuditTypes(byAgr[pe.agreementID], "AGREEMENT_RECEIVED", "AGREEMENT_TERMS_MISMATCH")
				if !localAgreements[pe.agreementID] && !acceptedOrLater[pe.agreementID] && len(matches) == 0 {
					continue
				}
				out.CheckedCount++
				if len(matches) == 0 {
					recordMismatch(EventMismatch{
						Kind:          "missing_local_entry",
						ChainEvent:    pe.row.EventName,
						BlockNumber:   pe.row.BlockNumber,
						LogIndex:      pe.row.LogIndex,
						TxHash:        pe.row.TxHash,
						AgreementID:   aidHex,
						ExpectedAudit: []string{"AGREEMENT_RECEIVED", "AGREEMENT_TERMS_MISMATCH"},
						Detail:        fmt.Sprintf("finalized AgreementProposed for provider agreement %s has no local receipt/mismatch audit entry", aidHex),
					})
					continue
				}
				if m := verifyAgreementProposedEntry(matches, pe.row, aidHex, pe.termsHash, "", []string{"AGREEMENT_RECEIVED", "AGREEMENT_TERMS_MISMATCH"}); m != nil {
					recordMismatch(*m)
					continue
				}
				out.MatchedCount++
			}

		case "AgreementAccepted":
			out.CheckedCount++
			expected := []string{"AGREEMENT_ACTIVATED"}
			if isProv {
				expected = []string{"AGREEMENT_ACCEPTED", "AGREEMENT_ACTIVATED"}
			}
			matches := filterAgreementAccepted(byAgr[pe.agreementID], isProv)
			if len(matches) == 0 {
				recordMismatch(EventMismatch{
					Kind:          "missing_local_entry",
					ChainEvent:    pe.row.EventName,
					BlockNumber:   pe.row.BlockNumber,
					LogIndex:      pe.row.LogIndex,
					TxHash:        pe.row.TxHash,
					AgreementID:   aidHex,
					ExpectedAudit: expected,
					Detail:        fmt.Sprintf("finalized AgreementAccepted for %s has no local acceptance/activation audit entry", aidHex),
				})
				continue
			}
			if isProv {
				if m := checkTxAgainstEntries(matches, "AGREEMENT_ACCEPTED", pe.row, aidHex, "", txNorm, expected); m != nil {
					recordMismatch(*m)
					continue
				}
			}
			out.MatchedCount++

		case "ReportAnchored":
			repEntries := lookupReportEntries(byRep, pe.agreementID, pe.reportID)
			if isProv {
				out.CheckedCount++
				expected := []string{"REPORT_ANCHORED", "REPORT_ANCHOR_SUBMITTED", "REPORT_APPROVED"}
				matches := filterAuditTypes(repEntries, expected...)
				if len(matches) == 0 {
					recordMismatch(EventMismatch{
						Kind:          "missing_local_entry",
						ChainEvent:    pe.row.EventName,
						BlockNumber:   pe.row.BlockNumber,
						LogIndex:      pe.row.LogIndex,
						TxHash:        pe.row.TxHash,
						AgreementID:   aidHex,
						ReportID:      ridHex,
						ExpectedAudit: expected,
						Detail:        fmt.Sprintf("finalized ReportAnchored for report %s has no local anchor/approval audit entry", ridHex),
					})
					continue
				}
				if m := verifyReportHashAndTx(matches, pe.row, aidHex, ridHex, "content_hash", pe.contentHash, txNorm, expected); m != nil {
					recordMismatch(*m)
					continue
				}
				out.MatchedCount++
			} else if isReq {
				// Requester only audits REPORT_RECEIVED once off-chain delivery arrives;
				// if present, verify its anchored_hash agrees with ReportAnchored.
				received := filterAuditTypes(repEntries, "REPORT_RECEIVED")
				if len(received) == 0 {
					continue
				}
				out.CheckedCount++
				if m := verifySingleHashField(received, pe.row, aidHex, ridHex, "anchored_hash", pe.contentHash, []string{"REPORT_RECEIVED"}); m != nil {
					recordMismatch(*m)
					continue
				}
				out.MatchedCount++
			}

		case "ReceiptConfirmed":
			if !isReq {
				continue
			}
			out.CheckedCount++
			expected := []string{"REPORT_RECEIPT_CONFIRMED"}
			repEntries := lookupReportEntries(byRep, pe.agreementID, pe.reportID)
			matches := filterAuditTypes(repEntries, expected...)
			if len(matches) == 0 {
				recordMismatch(EventMismatch{
					Kind:          "missing_local_entry",
					ChainEvent:    pe.row.EventName,
					BlockNumber:   pe.row.BlockNumber,
					LogIndex:      pe.row.LogIndex,
					TxHash:        pe.row.TxHash,
					AgreementID:   aidHex,
					ReportID:      ridHex,
					ExpectedAudit: expected,
					Detail:        fmt.Sprintf("finalized ReceiptConfirmed for report %s has no local REPORT_RECEIPT_CONFIRMED audit entry", ridHex),
				})
				continue
			}
			if m := checkTxAgainstEntries(matches, "REPORT_RECEIPT_CONFIRMED", pe.row, aidHex, ridHex, txNorm, expected); m != nil {
				recordMismatch(*m)
				continue
			}
			// Cross-check that local REPORT_RECEIVED (if present) does not claim disputed.
			if recv := filterAuditTypes(repEntries, "REPORT_RECEIVED"); len(recv) > 0 {
				for _, e := range recv {
					if strings.EqualFold(e.PayloadRefs["status"], "disputed") {
						idx := e.Idx
						recordMismatch(EventMismatch{
							Kind:          "status_mismatch",
							ChainEvent:    pe.row.EventName,
							BlockNumber:   pe.row.BlockNumber,
							LogIndex:      pe.row.LogIndex,
							TxHash:        pe.row.TxHash,
							AgreementID:   aidHex,
							ReportID:      ridHex,
							ExpectedAudit: expected,
							LocalIdx:      &idx,
							Field:         "status",
							ExpectedValue: "verified|verified_with_violations",
							ActualValue:   e.PayloadRefs["status"],
							Detail:        fmt.Sprintf("local audit #%d records status %q but chain finalized ReceiptConfirmed", idx, e.PayloadRefs["status"]),
						})
						goto nextEvent
					}
				}
			}
			out.MatchedCount++

		case "ReportDisputed":
			if !isReq {
				continue
			}
			out.CheckedCount++
			expected := []string{"REPORT_DISPUTED"}
			repEntries := lookupReportEntries(byRep, pe.agreementID, pe.reportID)
			matches := filterAuditTypes(repEntries, expected...)
			if len(matches) == 0 {
				recordMismatch(EventMismatch{
					Kind:          "missing_local_entry",
					ChainEvent:    pe.row.EventName,
					BlockNumber:   pe.row.BlockNumber,
					LogIndex:      pe.row.LogIndex,
					TxHash:        pe.row.TxHash,
					AgreementID:   aidHex,
					ReportID:      ridHex,
					ExpectedAudit: expected,
					Detail:        fmt.Sprintf("finalized ReportDisputed for report %s has no local REPORT_DISPUTED audit entry", ridHex),
				})
				continue
			}
			if m := verifyReportHashAndTx(matches, pe.row, aidHex, ridHex, "computed_hash", pe.computedHash, txNorm, expected); m != nil {
				recordMismatch(*m)
				continue
			}
			out.MatchedCount++
		}
	nextEvent:
	}

	if out.MismatchCount > 0 {
		out.Status = "mismatch"
		out.Match = false
		return out, nil
	}
	out.Status = "matched"
	out.Match = true
	return out, nil
}

func verifyAgreementProposedEntry(entries []embassyports.AuditEntry, row chainEventRow, aidHex, termsHash, txNorm string, expected []string) *EventMismatch {
	var firstMismatch *EventMismatch
	for _, e := range entries {
		idx := e.Idx
		if termsHash != "" {
			if got := normHex(firstRef(e.PayloadRefs, "terms_hash", "termsHash")); got != "" && got != termsHash {
				if firstMismatch == nil {
					firstMismatch = &EventMismatch{
						Kind:          "hash_mismatch",
						ChainEvent:    row.EventName,
						BlockNumber:   row.BlockNumber,
						LogIndex:      row.LogIndex,
						TxHash:        row.TxHash,
						AgreementID:   aidHex,
						ExpectedAudit: expected,
						LocalIdx:      &idx,
						Field:         "terms_hash",
						ExpectedValue: hexWith0x(termsHash),
						ActualValue:   hexWith0x(got),
						Detail:        fmt.Sprintf("local audit #%d terms_hash disagrees with finalized %s", idx, row.EventName),
					}
				}
				continue
			}
		}
		if txNorm != "" {
			if got := normHex(firstRef(e.PayloadRefs, "tx", "tx_hash")); got != "" && got != txNorm {
				if firstMismatch == nil {
					firstMismatch = &EventMismatch{
						Kind:          "tx_mismatch",
						ChainEvent:    row.EventName,
						BlockNumber:   row.BlockNumber,
						LogIndex:      row.LogIndex,
						TxHash:        row.TxHash,
						AgreementID:   aidHex,
						ExpectedAudit: expected,
						LocalIdx:      &idx,
						Field:         "tx",
						ExpectedValue: row.TxHash,
						ActualValue:   hexWith0x(got),
						Detail:        fmt.Sprintf("local audit #%d tx disagrees with finalized %s", idx, row.EventName),
					}
				}
				continue
			}
		}
		return nil
	}
	return firstMismatch
}

func filterAgreementAccepted(entries []embassyports.AuditEntry, isProvider bool) []embassyports.AuditEntry {
	var out []embassyports.AuditEntry
	for _, e := range entries {
		switch e.EventType {
		case "AGREEMENT_ACCEPTED":
			if isProvider {
				out = append(out, e)
			}
		case "AGREEMENT_ACTIVATED":
			out = append(out, e)
		case "AGREEMENT_STATE_CHANGED":
			if strings.EqualFold(e.PayloadRefs["to"], "active") || strings.EqualFold(e.PayloadRefs["chain_status"], "active") {
				out = append(out, e)
			}
		}
	}
	return out
}

func verifyReportHashAndTx(entries []embassyports.AuditEntry, row chainEventRow, aidHex, ridHex, hashField, wantHash, wantTx string, expected []string) *EventMismatch {
	var firstMismatch *EventMismatch
	for _, e := range entries {
		idx := e.Idx
		if wantHash != "" {
			if got := normHex(firstRef(e.PayloadRefs, hashField)); got != "" && got != wantHash {
				if firstMismatch == nil {
					firstMismatch = &EventMismatch{
						Kind:          "hash_mismatch",
						ChainEvent:    row.EventName,
						BlockNumber:   row.BlockNumber,
						LogIndex:      row.LogIndex,
						TxHash:        row.TxHash,
						AgreementID:   aidHex,
						ReportID:      ridHex,
						ExpectedAudit: expected,
						LocalIdx:      &idx,
						Field:         hashField,
						ExpectedValue: hexWith0x(wantHash),
						ActualValue:   hexWith0x(got),
						Detail:        fmt.Sprintf("local audit #%d %s disagrees with finalized %s", idx, hashField, row.EventName),
					}
				}
				continue
			}
		}
		if wantTx != "" {
			if got := normHex(firstRef(e.PayloadRefs, "tx", "tx_hash", "anchor_tx")); got != "" && got != wantTx {
				if firstMismatch == nil {
					firstMismatch = &EventMismatch{
						Kind:          "tx_mismatch",
						ChainEvent:    row.EventName,
						BlockNumber:   row.BlockNumber,
						LogIndex:      row.LogIndex,
						TxHash:        row.TxHash,
						AgreementID:   aidHex,
						ReportID:      ridHex,
						ExpectedAudit: expected,
						LocalIdx:      &idx,
						Field:         "tx",
						ExpectedValue: row.TxHash,
						ActualValue:   hexWith0x(got),
						Detail:        fmt.Sprintf("local audit #%d tx disagrees with finalized %s", idx, row.EventName),
					}
				}
				continue
			}
		}
		return nil
	}
	return firstMismatch
}

func verifySingleHashField(entries []embassyports.AuditEntry, row chainEventRow, aidHex, ridHex, field, wantHash string, expected []string) *EventMismatch {
	if wantHash == "" {
		return nil
	}
	var firstMismatch *EventMismatch
	for _, e := range entries {
		idx := e.Idx
		if got := normHex(firstRef(e.PayloadRefs, field)); got != "" && got != wantHash {
			if firstMismatch == nil {
				firstMismatch = &EventMismatch{
					Kind:          "hash_mismatch",
					ChainEvent:    row.EventName,
					BlockNumber:   row.BlockNumber,
					LogIndex:      row.LogIndex,
					TxHash:        row.TxHash,
					AgreementID:   aidHex,
					ReportID:      ridHex,
					ExpectedAudit: expected,
					LocalIdx:      &idx,
					Field:         field,
					ExpectedValue: hexWith0x(wantHash),
					ActualValue:   hexWith0x(got),
					Detail:        fmt.Sprintf("local audit #%d %s disagrees with finalized %s", idx, field, row.EventName),
				}
			}
			continue
		}
		return nil
	}
	return firstMismatch
}

func checkTxAgainstEntries(entries []embassyports.AuditEntry, eventType string, row chainEventRow, aidHex, ridHex, wantTx string, expected []string) *EventMismatch {
	if wantTx == "" {
		return nil
	}
	var checked bool
	var firstMismatch *EventMismatch
	for _, e := range entries {
		if eventType != "" && e.EventType != eventType {
			continue
		}
		got := normHex(firstRef(e.PayloadRefs, "tx", "tx_hash"))
		if got == "" {
			continue
		}
		checked = true
		if got == wantTx {
			return nil
		}
		if firstMismatch == nil {
			idx := e.Idx
			firstMismatch = &EventMismatch{
				Kind:          "tx_mismatch",
				ChainEvent:    row.EventName,
				BlockNumber:   row.BlockNumber,
				LogIndex:      row.LogIndex,
				TxHash:        row.TxHash,
				AgreementID:   aidHex,
				ReportID:      ridHex,
				ExpectedAudit: expected,
				LocalIdx:      &idx,
				Field:         "tx",
				ExpectedValue: row.TxHash,
				ActualValue:   hexWith0x(got),
				Detail:        fmt.Sprintf("local audit #%d tx disagrees with finalized %s", idx, row.EventName),
			}
		}
	}
	if checked {
		return firstMismatch
	}
	return nil
}

func filterAuditTypes(entries []embassyports.AuditEntry, types ...string) []embassyports.AuditEntry {
	set := make(map[string]struct{}, len(types))
	for _, t := range types {
		set[t] = struct{}{}
	}
	var out []embassyports.AuditEntry
	for _, e := range entries {
		if _, ok := set[e.EventType]; ok {
			out = append(out, e)
		}
	}
	return out
}

func lookupReportEntries(byRep map[string][]embassyports.AuditEntry, aid, rid string) []embassyports.AuditEntry {
	if rid == "" {
		return nil
	}
	if es := byRep[aid+":"+rid]; len(es) > 0 {
		return es
	}
	return byRep[":"+rid]
}

func reportIDFromRefs(refs map[string]string) string {
	if rid := normHex(firstRef(refs, "report_id", "reportId")); len(rid) == 64 {
		return rid
	}
	if uid := strings.TrimSpace(firstRef(refs, "report_uid", "reportUid")); uid != "" {
		return hex.EncodeToString(crypto.Keccak256([]byte("agenttale-report:" + uid)))
	}
	return ""
}

func firstRef(refs map[string]string, keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(refs[k]); v != "" {
			return v
		}
	}
	return ""
}

func mapStr(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func normHex(s string) string {
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(s)), "0x")
}

func normAddr(s string) string {
	h := normHex(s)
	if h == "" {
		return ""
	}
	return "0x" + h
}

func hexWith0x(h string) string {
	h = normHex(h)
	if h == "" {
		return ""
	}
	return "0x" + h
}
