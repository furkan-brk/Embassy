package embassyfed

import (
	"context"
	"fmt"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
)

// Agreement state for execution and delivery (F-FED-09, ADR-K05). Answers
// come only from the reconciled (finalized) row; the reason text says what
// is missing, e.g. "waiting for chain confirmation".

// GetAgreement implements embassyports.IAgreementState.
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
	case now.UnixMilli() >= r.ValidUntil:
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
