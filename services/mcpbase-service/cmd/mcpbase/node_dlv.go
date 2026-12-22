package main

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"log"
	"path/filepath"
	"strings"
	"time"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/embassyports"
)

// Report approval and delivery wiring (EPIC 7): the Officer decision flow,
// the approval loop (reminders, voiding, anchor reconciliation), the
// pre-delivery check and the tamper / health alarms.

var errFederationOff = errors.New("federation is off on this node")

// reportFed is the federation service as the runner sees it (nil = off).
func (n *nodeAPI) reportFed() embassy.ReportFederation {
	if n.fed == nil {
		return nil
	}
	return n.fed
}

func (n *nodeAPI) reportDeliverer() embassy.ReportDeliverer {
	if n.fed == nil {
		return nil
	}
	return n.fed
}

// fedReportConfig fills the report-delivery part of the federation config:
// envelope signing with the wallet, opening with the vault's X25519 key.
func (n *nodeAPI) fedReportConfig(cfg *embassyfed.Config, client *embassyfed.Client) {
	cfg.Peer = client
	cfg.InboundTTL = inboundTTLFromEnv()
	cfg.CheckOfficer = func(ctx context.Context, actor string) error {
		if !common.IsHexAddress(actor) {
			return embassyports.ErrNotOfficer
		}
		ok, err := n.chain.reader.IsOfficerFinalized(ctx, cfg.Self, common.HexToAddress(actor))
		if err != nil {
			return err
		}
		if !ok {
			return embassyports.ErrNotOfficer
		}
		return nil
	}
	cfg.Archive = func(body, binding []byte, open bool) ([]byte, error) {
		v := n.wizard.Vault()
		if v == nil {
			return nil, errVaultLocked
		}
		if err := v.EnsureArchive(); err != nil {
			return nil, err
		}
		return v.Archive(body, binding, open)
	}
	cfg.EnvelopeKey = func(version uint32, peer []byte) ([]byte, error) {
		v := n.wizard.Vault()
		if v == nil {
			return nil, errVaultLocked
		}
		return v.Envelope(version, peer)
	}
	cfg.ECDH = func(peer embassycrypto.PublicKey) ([]byte, error) {
		v := n.wizard.Vault()
		if v == nil || !v.Unlocked() {
			return nil, errVaultLocked
		}
		return v.SharedSecret(peer[:])
	}
	cfg.EnvelopePub = func() (embassycrypto.PublicKey, error) {
		var out embassycrypto.PublicKey
		v := n.wizard.Vault()
		if v == nil || !v.Unlocked() {
			return out, errVaultLocked
		}
		b, err := v.PublicKey(embassyports.PurposeEnvelope)
		if err != nil || len(b) != 32 {
			return out, errors.New("no envelope key in the vault")
		}
		copy(out[:], b)
		return out, nil
	}
	if n.stateDir != "" {
		cfg.InboxDir = filepath.Join(n.stateDir, "inbox")
	}
}

// agreementOpen: false once the agreement is finished for good (the draft
// is then voided); a not-yet-finalized agreement still counts as open.
func (n *nodeAPI) agreementOpen(ctx context.Context, id string, now time.Time) bool {
	if n.fed == nil {
		return true
	}
	v, err := n.fed.Agreement(ctx, id)
	if err != nil {
		return !errors.Is(err, embassyports.ErrNotFound)
	}
	switch v.Status {
	case "expired", "cancelled", "rejected", "fulfilled", "withdrawn":
		return false
	}
	return v.Suspended == false && (v.ValidUntil == 0 || now.UnixMilli() < v.ValidUntil)
}

// guardFed adapts the federation for DeliveryGuard (nil-safe).
type guardFed struct{ n *nodeAPI }

func (g guardFed) AnchorState(ctx context.Context, agreementID, uid string) (string, string, error) {
	if g.n.fed == nil {
		return "", "", errFederationOff
	}
	return g.n.fed.AnchorState(ctx, agreementID, uid)
}

func (g guardFed) CheckDeliveryAllowed(ctx context.Context, agreementID string, now time.Time) error {
	if g.n.fed == nil {
		return errFederationOff
	}
	return g.n.fed.CheckDeliveryAllowed(ctx, agreementID, now)
}

func (n *nodeAPI) agreementFacts(ctx context.Context, id string) (embassy.AgreementFacts, error) {
	if n.fed == nil {
		return embassy.AgreementFacts{}, errFederationOff
	}
	v, err := n.fed.Agreement(ctx, id)
	if err != nil {
		return embassy.AgreementFacts{}, err
	}
	return embassy.AgreementFacts{TemplateHash: v.TemplateHash, MaxBytes: v.Conditions.MaxBytes}, nil
}

// tamperAlarm records TAMPER_DETECTED and sends the content-free alarm push.
func (n *nodeAPI) tamperAlarm(ctx context.Context, uid string, cause error) {
	msg := ""
	if cause != nil {
		msg = cause.Error()
	}
	if n.audit != nil {
		n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: "TAMPER_DETECTED", Actor: "outbox",
			PayloadRefs: map[string]string{"report_uid": uid, "reason": msg}})
	}
	log.Printf("embassy: TAMPER_DETECTED report %s: %s", uid, msg)
	if n.push != nil {
		if _, err := n.push.NotifyHealthAlarm(context.Background(), 1); err != nil {
			log.Printf("embassy: tamper alarm push: %v", err)
		}
	}
}

// healthPush is the HealthMonitor push sink: a firing alarm sends
// {type:"health_alarm", count:<open alarms>} (F-GW-10).
func (n *nodeAPI) healthPush(open func() int) gateway.PushAlertSink {
	return gateway.PushAlertSinkFunc(func(ctx context.Context, _ string, _ gateway.HealthStatus, state string) {
		if state != "firing" || n.push == nil {
			return
		}
		c := open()
		if c < 1 {
			c = 1
		}
		if _, err := n.push.NotifyHealthAlarm(ctx, c); err != nil {
			log.Printf("embassy: health alarm push: %v", err)
		}
	})
}

// wireDelivery attaches the pre-delivery check, the tamper alarm and the
// approval loop to the runner's pump.
func (n *nodeAPI) wireDelivery(ctx context.Context, d *embassy.Deliverer, r *embassy.Runner) {
	guard := embassy.DeliveryGuard(guardFed{n}, n.agreementFacts)
	d.Guard = guard
	d.OnTamper = n.tamperAlarm
	d.OnState = func(ctx context.Context, uid string, state embassy.ReportState) {
		event := gateway.AuditEventDeliveryAttempt
		switch state {
		case embassy.StateReportDelivered:
			event = gateway.AuditEventReportDelivered
		case embassy.StateReportDead:
			event = gateway.AuditEventDeliveryDead
		case embassy.StateReportTampered:
			event = gateway.AuditEventDeliveryBlocked
		case embassy.StateReportApproved:
			event = "DELIVERY_RETRY_SCHEDULED"
		}
		n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: event, Actor: "outbox",
			PayloadRefs: map[string]string{"report_uid": uid, "status": string(state)}})
	}
	r.OnTamper = func(ctx context.Context, uid string) { n.tamperAlarm(ctx, uid, embassy.ErrTamper) }
	remind := func(ctx context.Context, pending int) {
		if n.push == nil {
			return
		}
		if _, err := n.push.NotifyApprovalPending(ctx, "", pending); err != nil {
			log.Printf("embassy: approval reminder push: %v", err)
		}
	}
	go r.ApprovalLoop(ctx, time.Minute, n.reportFed, n.agreementOpen, remind)
}

// runnerDecider binds the runner's Officer decision flow to the federation
// for the dashboard (F-DLV-02/03).
type runnerDecider struct {
	r *embassy.Runner
	n *nodeAPI
}

func (d runnerDecider) DecisionRequest(ctx context.Context, uid, decision, reason string) (embassy.SigningRequest, error) {
	fed := d.n.reportFed()
	if fed == nil {
		return embassy.SigningRequest{}, embassyfed.ErrNoChain
	}
	sr, err := d.r.DecisionRequest(ctx, fed, uid, decision, reason)
	if err == nil {
		sr.ReportID32 = "0x" + strings.TrimPrefix(hex32(embassyfed.ReportID32(uid)), "0x")
	}
	return sr, err
}

func (d runnerDecider) Decide(ctx context.Context, uid string, dec embassy.Decision) (embassy.Report, error) {
	fed := d.n.reportFed()
	if fed == nil {
		return embassy.Report{}, embassyfed.ErrNoChain
	}
	return d.r.Decide(ctx, fed, uid, dec)
}

func hex32(b [32]byte) string {
	const digits = "0123456789abcdef"
	out := make([]byte, 64)
	for i, x := range b {
		out[2*i], out[2*i+1] = digits[x>>4], digits[x&15]
	}
	return string(out)
}
