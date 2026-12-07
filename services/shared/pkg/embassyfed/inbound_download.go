package embassyfed

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/common"
)

const EvReportDownloaded = "REPORT_DOWNLOADED"

// DownloadInbound opens an already verified envelope without persisting its
// plaintext. The authenticated gateway supplies the requesting Officer.
func (s *Service) DownloadInbound(ctx context.Context, actor, id string) ([]byte, string, error) {
	report, err := s.Inbound(ctx, id)
	if err != nil {
		return nil, "", err
	}
	if report.Status != InboundVerified && report.Status != InboundVerifiedViolations {
		return nil, "", embassyports.ErrInvalidState
	}
	body, format, err := s.openInboundPayload(report)
	if err != nil {
		return nil, "", err
	}
	s.audit(ctx, EvReportDownloaded, actor, map[string]string{"report_id": report.ReportID, "agreement_id": report.AgreementID})
	return body, format, nil
}

func (s *Service) openInboundPayload(report InboundReport) ([]byte, string, error) {
	if report.BlobPath == "" || s.cfg.InboxDir == "" {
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
	if len(raw) > DefaultMaxBody || len(raw) < embassycrypto.HeaderSizeV2 {
		return nil, "", embassyports.ErrHashMismatch
	}
	if s.cfg.ECDH == nil || s.cfg.EnvelopePub == nil {
		return nil, "", ErrNoChain
	}
	pub, err := s.cfg.EnvelopePub()
	if err != nil {
		return nil, "", ErrNoChain
	}
	aad, err := s.reportAADForID(report.AgreementID, reportID, report.ReceivedHash, binary.BigEndian.Uint32(raw[1:5]))
	if err != nil {
		return nil, "", err
	}
	body, err := embassycrypto.OpenSigned(raw, s.cfg.ECDH, pub, aad, common.HexToAddress(report.SenderNodeID))
	if err != nil {
		return nil, "", embassyports.ErrHashMismatch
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
