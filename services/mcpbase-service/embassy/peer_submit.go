// Sends agreement reports to the partner node and all others to the
// platform.

package embassy

import (
	"context"
	"errors"
	"strings"

	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/embassyports"
)

// ReportDeliverer sends one agreement report to the requester node
// (*embassyfed.Service satisfies it).
type ReportDeliverer interface {
	DeliverReport(ctx context.Context, req embassyfed.DeliverRequest) (embassyports.PeerAck, error)
}

// RoutingSubmitter keeps the pump (F-DLV-06: backoff, 12 attempts, dead,
// restart) and changes only the target: agreement reports go to the
// counterparty node, platform reports to the platform.
type RoutingSubmitter struct {
	Peer     func() ReportDeliverer // nil or returning nil = federation off
	Platform ReportSubmitter        // nil = no platform configured
}

var errNoTarget = errors.New("embassy: no delivery target for this report")

// SubmitReport implements ReportSubmitter.
func (s RoutingSubmitter) SubmitReport(ctx context.Context, r Report) (bool, error) {
	if r.AgreementID == "" {
		if s.Platform == nil {
			return false, &SubmitError{StatusCode: 422, Body: errNoTarget.Error()}
		}
		return s.Platform.SubmitReport(ctx, r)
	}
	var peer ReportDeliverer
	if s.Peer != nil {
		peer = s.Peer()
	}
	if peer == nil {
		return false, errors.New("federation is off; the report waits")
	}
	ack, err := peer.DeliverReport(ctx, embassyfed.DeliverRequest{AgreementID: r.AgreementID, UID: r.UID,
		ContentHash: r.ContentHash, TemplateHash: r.TemplateHash, Format: r.Format, Body: []byte(r.Summary)})
	if err != nil {
		if errors.Is(err, embassyfed.ErrPeerRefused) {
			return false, &SubmitError{StatusCode: 422, Body: err.Error()}
		}
		return false, err // transport / 5xx: retried
	}
	if ack.Accepted {
		return false, nil
	}
	if strings.HasPrefix(ack.Reason, embassyfed.RetryPrefix) {
		return false, errors.New(ack.Reason)
	}
	return false, &SubmitError{StatusCode: 422, Body: "peer refused: " + ack.Reason}
}
