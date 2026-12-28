// Answers whether an agreement allows a run or a delivery now.

package embassyfed

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
)

// Agreement state for execution and delivery (F-FED-09, ADR-K05). Answers
// come only from the reconciled (finalized) row; the reason text says what
// is missing, e.g. "waiting for chain confirmation".

// GetAgreement returns the reconciled agreement (IAgreementState.GetAgreement).
func (s *Service) GetAgreement(ctx context.Context, id string) (embassyports.Agreement, error) {
	r, err := s.getRow(ctx, s.cfg.DB, id)
	if err != nil {
		return embassyports.Agreement{}, err
	}
	return r.view().Agreement, nil
}

func notActive(reason string) error {
	return fmt.Errorf("%w: %s", embassyports.ErrAgreementNotActive, reason)
}

// common rules for run and delivery.
func (s *Service) usable(ctx context.Context, id string, now time.Time) (*agreementRow, error) {
	r, err := s.getRow(ctx, s.cfg.DB, id)
	if err != nil {
		return nil, err
	}
	switch {
	case r.Suspended:
		return nil, notActive("suspended: the peer was revoked")
	case r.ChainStatus == "" || r.ChainStatus == "proposed":
		return nil, notActive("waiting for chain confirmation")
	case r.ChainStatus != "active":
		return nil, notActive("agreement is " + r.ChainStatus + " on chain")
	case now.UnixMilli() >= r.ValidUntil, s.chainNowMs(ctx) >= r.ValidUntil:
		// Node clock or finalized block time, whichever says expired first
		// (the contract judges on block time; a node clock running ahead
		// only makes the node stricter).
		return nil, notActive("agreement expired")
	case now.UnixMilli() < r.ValidFrom:
		return nil, notActive("agreement is not valid yet")
	}
	p, err := GetPeer(ctx, s.cfg.DB, r.CounterpartyWallet)
	if err != nil {
		return nil, err
	}
	if p == nil || p.TrustState != TrustTrusted {
		return nil, notActive("pairing with the counterparty is not trusted")
	}
	return r, nil
}

// CheckRunAllowed: active (finalized), inside validity, peer trusted,
// runs_approved < max_runs (K-05: approved runs count toward the limit).
func (s *Service) CheckRunAllowed(ctx context.Context, id string, now time.Time) error {
	r, err := s.usable(ctx, id, now)
	if err != nil {
		return err
	}
	if err := s.checkRowNetwork(ctx, r, now); err != nil {
		if errors.Is(err, ErrBadState) || errors.Is(err, ErrPeerUntrusted) {
			return notActive("network participation is unavailable")
		}
		return err
	}
	if r.RunsApproved >= r.MaxRuns {
		return fmt.Errorf("%w: %d of %d runs used", embassyports.ErrRunLimitReached, r.RunsApproved, r.MaxRuns)
	}
	return nil
}

// CheckDeliveryAllowed: same, and a confirmed slot must remain
// (runs_confirmed < max_runs); K-04: no grace period after validUntil.
func (s *Service) CheckDeliveryAllowed(ctx context.Context, id string, now time.Time) error {
	r, err := s.usable(ctx, id, now)
	if err != nil {
		return err
	}
	if r.RunsConfirmed >= r.MaxRuns {
		return fmt.Errorf("%w: all %d runs are confirmed", embassyports.ErrRunLimitReached, r.MaxRuns)
	}
	return nil
}

// StatePort exposes the agreement checks as embassyports.IAgreementState
// (SDD Table 20): a refusal is Decision{Allowed: false, Reason}, an error
// only means the question could not be answered.
type StatePort struct{ S *Service }

var _ embassyports.IAgreementState = StatePort{}

// StatePort returns the service's IAgreementState.
func (s *Service) StatePort() StatePort { return StatePort{S: s} }

// GetAgreement implements IAgreementState. Errors: ErrNotFound.
func (p StatePort) GetAgreement(ctx context.Context, agreementID string) (embassyports.AgreementState, error) {
	return p.S.GetAgreement(ctx, agreementID)
}

// CheckRunAllowed implements IAgreementState.
func (p StatePort) CheckRunAllowed(ctx context.Context, agreementID string, now time.Time) (embassyports.Decision, error) {
	return decide(p.S.CheckRunAllowed(ctx, agreementID, now))
}

// CheckDeliveryAllowed implements IAgreementState: the agreement allows
// delivery now, templateHash is the agreed template and size is within the
// agreement's maxBytes condition (0 = no limit).
func (p StatePort) CheckDeliveryAllowed(ctx context.Context, agreementID, templateHash string, size int) (embassyports.Decision, error) {
	d, err := decide(p.S.CheckDeliveryAllowed(ctx, agreementID, p.S.now()))
	if err != nil || !d.Allowed {
		return d, err
	}
	r, err := p.S.getRow(ctx, p.S.cfg.DB, agreementID)
	if err != nil {
		return embassyports.Decision{}, err
	}
	if !strings.EqualFold(strings.TrimPrefix(r.TemplateHash, "0x"), strings.TrimPrefix(templateHash, "0x")) {
		return embassyports.Decision{Reason: "template does not match the agreement"}, nil
	}
	maxBytes := r.CondMaxBytes
	if tpl, err := p.S.TemplateByHash(ctx, r.TemplateHash); err == nil {
		maxBytes = effectiveReportMaxBytes(r.CondMaxBytes, tpl.MaxBytes)
	}
	if maxBytes > 0 && size > maxBytes {
		return embassyports.Decision{Reason: fmt.Sprintf("report is %d bytes, the agreement allows %d", size, maxBytes)}, nil
	}
	return embassyports.Decision{Allowed: true}, nil
}

// decide turns a check's typed refusal into a Decision.
func decide(err error) (embassyports.Decision, error) {
	switch {
	case err == nil:
		return embassyports.Decision{Allowed: true}, nil
	case errors.Is(err, embassyports.ErrAgreementNotActive), errors.Is(err, embassyports.ErrRunLimitReached),
		errors.Is(err, embassyports.ErrNotFound):
		return embassyports.Decision{Reason: err.Error()}, nil
	}
	return embassyports.Decision{}, err
}
