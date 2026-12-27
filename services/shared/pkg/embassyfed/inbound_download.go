// Opens a verified received report for preview or download.

package embassyfed

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"github.com/agenttale/shared/pkg/atomicfs"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/common"
)

const EvReportPreviewed = "REPORT_PREVIEWED"
const EvReportDownloaded = "REPORT_DOWNLOADED"

// DownloadInbound opens an already verified envelope without persisting its
// plaintext. The authenticated gateway supplies the requesting Officer.
func (s *Service) DownloadInbound(ctx context.Context, actor, id string) ([]byte, string, error) {
	return s.readVerifiedReport(ctx, actor, id, EvReportDownloaded)
}

// PreviewInbound uses the same checks as an explicit download, with a distinct audit event.
func (s *Service) PreviewInbound(ctx context.Context, actor, id string) ([]byte, string, error) {
	return s.readVerifiedReport(ctx, actor, id, EvReportPreviewed)
}

func (s *Service) readVerifiedReport(ctx context.Context, actor, id, event string) ([]byte, string, error) {
	if s.cfg.CheckOfficer != nil {
		if err := s.cfg.CheckOfficer(ctx, actor); err != nil {
			return nil, "", err
		}
	}
	report, err := s.Inbound(ctx, id)
	if err != nil {
		return nil, "", err
	}
	if report.Status != InboundVerified {
		return nil, "", embassyports.ErrInvalidState
	}
	body, format, err := s.openInboundPayload(report)
	if err != nil {
		return nil, "", err
	}
	s.audit(ctx, event, actor, map[string]string{"report_id": report.ReportID, "agreement_id": report.AgreementID})
	return body, format, nil
}

func (s *Service) openInboundPayload(report InboundReport) ([]byte, string, error) {
	if s.expired(report) || report.BlobPath == "" || s.cfg.InboxDir == "" {
		return nil, "", embassyports.ErrNotFound
	}
	reportID, err := h32(report.ReportID)
	if err != nil {
		return nil, "", err
	}
	file, err := os.Open(filepath.Join(s.cfg.InboxDir, hexNo0x(reportID)+".env"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, "", embassyports.ErrNotFound
	}
	if err != nil {
		return nil, "", err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, DefaultMaxBody+1))
	if err != nil {
		return nil, "", err
	}
	var body []byte
	if bytes.HasPrefix(raw, archivePrefix) && s.cfg.Archive != nil {
		body, err = s.cfg.Archive(raw[len(archivePrefix):], binding(report), true)
		if err != nil {
			return nil, "", embassyports.ErrHashMismatch
		}
	} else {
		body, err = s.openOriginal(report, raw, reportID)
	}
	if err != nil {
		return nil, "", err
	}
	var ack InboundAck
	if err := json.Unmarshal([]byte(report.AckJSON), &ack); err != nil {
		return nil, "", err
	}
	digest, err := canon.ReportContentHash(ack.Format, body)
	if err != nil || !strings.EqualFold(digest, report.AnchoredHash) {
		return nil, "", embassyports.ErrHashMismatch
	}
	return body, ack.Format, nil
}

var archivePrefix = []byte("AT-archive-v1\x00")

func binding(r InboundReport) []byte {
	return []byte(r.ReportID + "|" + r.AgreementID + "|" + r.SenderNodeID + "|" + r.AnchoredHash + "|" + time.UnixMilli(r.ReceivedAt).UTC().Format(time.RFC3339Nano))
}
func (s *Service) expired(r InboundReport) bool {
	return s.cfg.InboundTTL > 0 && !s.now().Before(time.UnixMilli(r.ReceivedAt).Add(s.cfg.InboundTTL))
}
func (s *Service) openOriginal(report InboundReport, raw []byte, reportID [32]byte) ([]byte, error) {
	if len(raw) > DefaultMaxBody || len(raw) < embassycrypto.HeaderSizeV2 {
		return nil, embassyports.ErrHashMismatch
	}
	if s.cfg.ECDH == nil || s.cfg.EnvelopePub == nil {
		return nil, ErrNoChain
	}
	pub, ecdh, err := s.envelopeKey(binary.BigEndian.Uint32(raw[1:5]))
	if err != nil {
		return nil, ErrNoChain
	}
	aad, err := s.reportAADForID(report.AgreementID, reportID, report.ReceivedHash, binary.BigEndian.Uint32(raw[1:5]))
	if err != nil {
		return nil, err
	}
	body, err := embassycrypto.OpenSigned(raw, ecdh, pub, aad, common.HexToAddress(report.SenderNodeID))
	if err != nil {
		return nil, embassyports.ErrHashMismatch
	}
	return body, nil
}

func (s *Service) envelopeKey(version uint32) (embassycrypto.PublicKey, embassycrypto.ECDHFunc, error) {
	if s.cfg.EnvelopeKey == nil {
		pub, err := s.cfg.EnvelopePub()
		return pub, s.cfg.ECDH, err
	}
	var pub embassycrypto.PublicKey
	key, err := s.cfg.EnvelopeKey(version, nil)
	copy(pub[:], key)
	return pub, func(peer embassycrypto.PublicKey) ([]byte, error) { return s.cfg.EnvelopeKey(version, peer[:]) }, err
}

func (s *Service) sealReport(r InboundReport, body []byte) ([]byte, error) {
	data, err := s.cfg.Archive(body, binding(r), false)
	return append(archivePrefix, data...), err
}

// ArchiveInbox replaces legacy files in place. The original receipt and TTL
// remain authoritative. Serialize with expiry to avoid recreating swept files.
func (s *Service) ArchiveInbox(ctx context.Context) error {
	if s.cfg.Archive == nil || s.cfg.InboxDir == "" {
		return nil
	}
	s.inboxMu.Lock()
	defer s.inboxMu.Unlock()
	cursor := ""
	for {
		var rows []InboundReport
		if err := s.cfg.DB.WithContext(ctx).Where("status = ? AND blob_path <> '' AND report_id > ?", InboundVerified, cursor).Order("report_id").Limit(100).Find(&rows).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		for _, r := range rows {
			cursor = r.ReportID
			if s.expired(r) {
				continue
			}
			id, err := h32(r.ReportID)
			if err != nil {
				return err
			}
			path := filepath.Join(s.cfg.InboxDir, hexNo0x(id)+".env")
			file, err := os.Open(path)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return err
			}
			header := make([]byte, len(archivePrefix))
			_, err = io.ReadFull(file, header)
			file.Close()
			if err != nil || bytes.Equal(header, archivePrefix) {
				continue
			}
			body, _, err := s.openInboundPayload(r)
			if errors.Is(err, embassyports.ErrHashMismatch) {
				continue
			}
			if err != nil {
				return err
			}
			sealed, err := s.sealReport(r, body)
			clear(body)
			if err != nil {
				return err
			}
			if err = atomicfs.WriteFile(path, sealed, 0600); err != nil {
				return err
			}
		}
	}
}
