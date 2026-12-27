// Search index of received reports, kept only on this node.

package embassyfed

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/agenttale/shared/pkg/embassyports"
	"gorm.io/gorm"
)

// LoreChunk is searchable report content stored on the requester node.
type LoreChunk struct {
	ReportID        string `json:"report_id"`
	ChunkNo         int    `json:"chunk_no"`
	AgreementID     string `json:"agreement_id"`
	ContentHash     string `json:"content_hash"`
	TemplateVersion int    `json:"template_version"`
	ReceivedAt      int64  `json:"received_at"`
	Content         string `json:"content"`
}

func (LoreChunk) TableName() string { return "embassy_lore_chunks" }

var _ embassyports.ILoreIngestion = (*Service)(nil)

// ChunkVerifiedReport adds a verified report to this node's search index.
func (s *Service) ChunkVerifiedReport(ctx context.Context, id, agreementID string) (embassyports.ChunkingResult, error) {
	report, err := s.Inbound(ctx, id)
	if err != nil {
		return embassyports.ChunkingResult{}, err
	}
	if agreementID != "" && !strings.EqualFold(report.AgreementID, strings.TrimPrefix(agreementID, "0x")) {
		return embassyports.ChunkingResult{}, embassyports.ErrNotFound
	}
	if report.Status != InboundVerified {
		return embassyports.ChunkingResult{}, embassyports.ErrNotVerified
	}
	body, format, err := s.openInboundPayload(report)
	if err != nil {
		return embassyports.ChunkingResult{}, err
	}
	return s.indexLore(ctx, report, body, format)
}

func (s *Service) indexLore(ctx context.Context, report InboundReport, body []byte, format string) (embassyports.ChunkingResult, error) {
	agreement, err := s.getRow(ctx, s.cfg.DB, report.AgreementID)
	if err != nil {
		return embassyports.ChunkingResult{}, err
	}
	if agreement.LocalRole != roleRequester || !agreement.LoreEnabled {
		return embassyports.ChunkingResult{}, embassyports.ErrLoreDisabled
	}
	tpl, err := s.TemplateByHash(ctx, agreement.TemplateHash)
	if err != nil {
		return embassyports.ChunkingResult{}, err
	}
	delimiter := ','
	if tpl.CSV != nil && tpl.CSV.Delimiter != "" {
		delimiter, _ = utf8.DecodeRuneInString(tpl.CSV.Delimiter)
	}
	parts, err := splitLore(body, format, delimiter)
	if err != nil {
		return embassyports.ChunkingResult{}, err
	}
	chunks := make([]LoreChunk, 0, len(parts))
	for i, part := range parts {
		chunks = append(chunks, LoreChunk{ReportID: report.ReportID, ChunkNo: i, AgreementID: report.AgreementID,
			ContentHash: report.AnchoredHash, TemplateVersion: tpl.Version, ReceivedAt: report.ReceivedAt, Content: part})
	}
	err = s.cfg.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		updated := tx.Model(&InboundReport{}).Where("report_id = ? AND status = ?", report.ReportID, InboundVerified).Update("lore_status", "indexed")
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return embassyports.ErrNotVerified
		}
		if err := tx.Where("report_id = ?", report.ReportID).Delete(&LoreChunk{}).Error; err != nil {
			return err
		}
		if len(chunks) == 0 {
			return nil
		}
		return tx.CreateInBatches(&chunks, 25).Error
	})
	if err != nil {
		return embassyports.ChunkingResult{}, err
	}
	s.audit(ctx, "REPORT_LORE_INDEXED", s.self(), map[string]string{"report_id": report.ReportID, "agreement_id": report.AgreementID, "chunks": fmt.Sprint(len(chunks))})
	return embassyports.ChunkingResult{ReportID: report.ReportID, Chunks: len(chunks)}, nil
}

// RemoveReportFromLore removes a report from the search index.
func (s *Service) RemoveReportFromLore(ctx context.Context, id string) error {
	report, err := s.Inbound(ctx, id)
	if err != nil {
		return err
	}
	err = s.cfg.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&InboundReport{}).Where("report_id = ?", report.ReportID).Update("lore_status", "removed").Error; err != nil {
			return err
		}
		return tx.Where("report_id = ?", report.ReportID).Delete(&LoreChunk{}).Error
	})
	if err == nil {
		s.audit(ctx, "REPORT_LORE_REMOVED", s.self(), map[string]string{"report_id": report.ReportID, "agreement_id": report.AgreementID})
	}
	return err
}

// SearchLore searches the node's index only. The requester can disable an
// agreement's Lore visibility without losing the original received envelopes.
func (s *Service) SearchLore(ctx context.Context, query string, limit int) ([]LoreChunk, error) {
	query = strings.TrimSpace(query)
	if query == "" || len(query) > 512 {
		return nil, ErrBadInput
	}
	if limit < 1 || limit > 100 {
		limit = 25
	}
	var matches []LoreChunk
	db := s.cfg.DB.WithContext(ctx).Model(&LoreChunk{}).
		Joins("JOIN embassy_report_agreements AS agreement ON agreement.agreement_id = embassy_lore_chunks.agreement_id AND agreement.lore_enabled = TRUE").
		Joins("JOIN embassy_inbound_reports AS report ON report.report_id = embassy_lore_chunks.report_id AND report.status = ?", InboundVerified)
	if db.Dialector.Name() == "postgres" {
		db = db.Where("to_tsvector('simple', embassy_lore_chunks.content) @@ plainto_tsquery('simple', ?)", query)
	} else {
		db = db.Where("instr(lower(embassy_lore_chunks.content), lower(?)) > 0", query)
	}
	err := db.Order("embassy_lore_chunks.received_at DESC, embassy_lore_chunks.report_id, embassy_lore_chunks.chunk_no").Limit(limit).Find(&matches).Error
	return matches, err
}

func splitLore(body []byte, format string, delimiter rune) ([]string, error) {
	if format == "csv" {
		return splitLoreCSV(body, delimiter)
	}
	if format != "json" {
		return []string{string(body)}, nil
	}
	var sections map[string]json.RawMessage
	if err := json.Unmarshal(body, &sections); err != nil || len(sections) == 0 {
		return appendLoreJSON(nil, nil, body)
	}
	keys := make([]string, 0, len(sections))
	for key := range sections {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		var err error
		parts, err = appendLoreJSON(parts, &key, sections[key])
		if err != nil {
			return nil, err
		}
	}
	return parts, nil
}

const loreRowsPerChunk = 25

func appendLoreJSON(parts []string, key *string, value json.RawMessage) ([]string, error) {
	var rows []json.RawMessage
	if err := json.Unmarshal(value, &rows); err == nil && len(rows) > loreRowsPerChunk {
		for start := 0; start < len(rows); start += loreRowsPerChunk {
			group, err := json.Marshal(rows[start:min(start+loreRowsPerChunk, len(rows))])
			if err != nil {
				return nil, err
			}
			part, err := loreJSONPart(key, group)
			if err != nil {
				return nil, err
			}
			parts = append(parts, part)
		}
		return parts, nil
	}
	part, err := loreJSONPart(key, value)
	if err != nil {
		return nil, err
	}
	return append(parts, part), nil
}

func loreJSONPart(key *string, value json.RawMessage) (string, error) {
	if key == nil {
		return string(value), nil
	}
	part, err := json.Marshal(map[string]json.RawMessage{*key: value})
	return string(part), err
}

func splitLoreCSV(body []byte, delimiter rune) ([]string, error) {
	reader := csv.NewReader(bytes.NewReader(body))
	reader.Comma = delimiter
	header, err := reader.Read()
	if errors.Is(err, io.EOF) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var parts []string
	for {
		rows := [][]string{header}
		for len(rows) <= loreRowsPerChunk {
			row, err := reader.Read()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				return nil, err
			}
			rows = append(rows, row)
		}
		if len(rows) == 1 && len(parts) > 0 {
			return parts, nil
		}
		var buf bytes.Buffer
		writer := csv.NewWriter(&buf)
		writer.Comma = delimiter
		if err := writer.WriteAll(rows); err != nil {
			return nil, err
		}
		parts = append(parts, buf.String())
		if len(rows) <= loreRowsPerChunk {
			return parts, nil
		}
	}
}
