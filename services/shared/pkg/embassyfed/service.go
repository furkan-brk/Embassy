// The federation service: its dependencies, and the entry point for peer
// messages.

package embassyfed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/canon"
	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/eip712"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/common"
	"gorm.io/gorm"
)

// ChainAgreements is the vault-signed EmbassyAgreements writer
// (*chain.EmbassyAgreementsClient satisfies it).
type ChainAgreements interface {
	Domain() eip712.Domain
	Propose(ctx context.Context, p eip712.Proposal, auth chain.OfficerAuth) (string, error)
	Accept(ctx context.Context, id [32]byte, auth chain.OfficerAuth) (string, error)
	Reject(ctx context.Context, id, reasonHash [32]byte, auth chain.OfficerAuth) (string, error)
	Cancel(ctx context.Context, id [32]byte, auth chain.OfficerAuth) (string, error)
	RequestCancellation(ctx context.Context, id [32]byte, auth chain.OfficerAuth) (string, error)
}

// Config wires the federation service of one node.
type Config struct {
	// Network is optional for legacy deployments. Once configured, every new
	// run names either a signed market listing or a private invitation.
	Network *NetworkPolicy
	DB      *gorm.DB
	Self    common.Address
	// PublicEndpoint is this node's /peer base URL that peers call back on
	// (EMBASSY_PEER_PUBLIC_URL), sent in pairing requests.
	PublicEndpoint string
	Registry       Registry
	// Chain returns the agreements writer; it needs the unlocked vault, so
	// it is resolved per call.
	Chain func() (ChainAgreements, error)
	// Anchor, when set, routes every EmbassyAgreements write through the
	// node's single-signer chain task queue (chaintasks.go); AnchorWait bounds
	// how long proposals and decisions wait for their task (default 2 min).
	Anchor     embassyports.IChainAnchorService
	AnchorWait time.Duration
	// Audit records a federation event (gateway recorder → hash chain).
	Audit func(ctx context.Context, eventType, actor string, refs map[string]string)
	// Notify wakes the peer outbox relay after a commit (optional).
	Notify func()
	// Feasibility adds provider-side warnings for incoming terms (F-FED-06),
	// e.g. "no agent tool enabled"; the built-in checks always run.
	Feasibility func(ctx context.Context, t canon.Terms, tpl TemplateDef) []string
	// OnStatus is told every reconciled status change (SSE
	// agreement.status, F-FED-10); optional.
	OnStatus func(ctx context.Context, v AgreementView)
	// DirectoryStale is how old the chain listener's checkpoint may be
	// before the node directory counts as stale (default 5 min, F-FED-11).
	DirectoryStale time.Duration
	Now            func() time.Time

	// Report delivery (EPIC 7). Peer sends report envelopes directly (the
	// report pump owns retries) and signs them with the node wallet; ECDH
	// and EnvelopePub open received envelopes with the vault's X25519 key;
	// InboxDir keeps received envelopes (empty = not kept).
	Peer         *Client
	ECDH         embassycrypto.ECDHFunc
	EnvelopePub  func() (embassycrypto.PublicKey, error)
	InboxDir     string
	Archive      func(body, binding []byte, open bool) ([]byte, error)
	CheckOfficer func(context.Context, string) error
	InboundTTL   time.Duration
	EnvelopeKey  func(version uint32, peer []byte) ([]byte, error)
}

// Service implements pairing, templates, agreements and the peer API
// (embassyports.IPeerAPI); StatePort exposes its agreement checks as
// embassyports.IAgreementState.
type Service struct {
	cfg     Config
	inboxMu sync.Mutex
}

var _ embassyports.IPeerAPI = (*Service)(nil)

// New returns the service.
func New(cfg Config) *Service {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Service{cfg: cfg}
}

func (s *Service) now() time.Time { return s.cfg.Now().UTC() }

// PublicEndpoint is the peer base URL this node announces.
func (s *Service) PublicEndpoint() string { return s.cfg.PublicEndpoint }

func (s *Service) self() string { return strings.ToLower(s.cfg.Self.Hex()) }

func (s *Service) audit(ctx context.Context, ev, actor string, refs map[string]string) {
	if s.cfg.Audit != nil {
		s.cfg.Audit(ctx, ev, actor, refs)
	}
}

func (s *Service) notify() {
	if s.cfg.Notify != nil {
		s.cfg.Notify()
	}
}

func (s *Service) chain() (ChainAgreements, error) {
	if s.cfg.Chain == nil {
		return nil, ErrNoChain
	}
	c, err := s.cfg.Chain()
	if err == nil && c == nil {
		err = ErrNoChain
	}
	return c, err
}

// Audit event types (plan §16.2; the gateway names the same strings).
const (
	EvPeerPairRequested    = "PEER_PAIR_REQUESTED"
	EvPeerPaired           = "PEER_PAIRED"
	EvPeerRejected         = "PEER_REJECTED"
	EvPeerRevoked          = "PEER_REVOKED"
	EvTemplateCreated      = "TEMPLATE_CREATED"
	EvAgreementProposed    = "AGREEMENT_PROPOSED"
	EvAgreementReceived    = "AGREEMENT_RECEIVED"
	EvAgreementMismatch    = "AGREEMENT_TERMS_MISMATCH"
	EvAgreementAccepted    = "AGREEMENT_ACCEPTED"
	EvAgreementRejected    = "AGREEMENT_REJECTED"
	EvAgreementChangeReq   = "AGREEMENT_CHANGE_REQUESTED"
	EvAgreementWithdrawn   = "AGREEMENT_WITHDRAWN"
	EvAgreementCancelReq   = "AGREEMENT_CANCEL_REQUESTED"
	EvAgreementCancelled   = "AGREEMENT_CANCELLED"
	EvAgreementExpired     = "AGREEMENT_EXPIRED"
	EvAgreementActivated   = "AGREEMENT_ACTIVATED"
	EvAgreementSuspended   = "AGREEMENT_SUSPENDED"
	EvAgreementResumed     = "AGREEMENT_RESUMED"
	EvAgreementStateChange = "AGREEMENT_STATE_CHANGED"
	EvPeerPairExpired      = "PEER_PAIR_EXPIRED"
	EvPeerMessageRefused   = "PEER_MESSAGE_REFUSED"
)

// Errors (catalogue codes in the gateway).
var (
	ErrNoChain          = errors.New("embassyfed: chain is not configured or the vault is locked")
	ErrPeerUntrusted    = errors.New("embassyfed: peer is not trusted")
	ErrPeerNotFound     = errors.New("embassyfed: unknown peer")
	ErrNotRegistered    = errors.New("embassyfed: node is not an active registered node")
	ErrTemplateInvalid  = errors.New("embassyfed: template invalid")
	ErrTemplateNotFound = errors.New("embassyfed: template not found")
	ErrBadState         = errors.New("embassyfed: not allowed in the current state")
	ErrBadInput         = errors.New("embassyfed: invalid input")
	ErrTermsMismatch    = embassyports.ErrTermsMismatch
)

// HandlePeerMessage dispatches a verified /peer/v1 message. Only pairing
// messages are accepted from a peer that is not trusted yet.
func (s *Service) HandlePeerMessage(ctx context.Context, m embassyports.PeerMessage) (embassyports.PeerAck, error) {
	refuse := func(reason string) (embassyports.PeerAck, error) {
		ack := embassyports.PeerAck{MessageID: m.MessageID, Accepted: false, Reason: reason}
		if r, ok := strings.CutPrefix(reason, CodeTermsMismatch+": "); ok {
			ack.Code, ack.Reason = CodeTermsMismatch, r
		}
		return ack, nil
	}
	if !strings.HasPrefix(m.Kind, "pair.") {
		p, err := GetPeer(ctx, s.cfg.DB, m.FromNode)
		if err != nil {
			return embassyports.PeerAck{}, err
		}
		if p == nil || p.TrustState != TrustTrusted {
			return refuse("peer not trusted")
		}
	}
	var err error
	var reason string
	switch m.Kind {
	case kindPairRequest:
		reason, err = s.onPairRequest(ctx, m)
	case kindPairAccept, kindPairReject:
		reason, err = s.onPairAnswer(ctx, m, m.Kind == kindPairAccept)
	case kindPairRevoke:
		reason, err = s.onPairRevoke(ctx, m)
	case kindAgreementTerms:
		reason, err = s.onAgreementTerms(ctx, m)
	case kindChangeRequest:
		reason, err = s.onChangeRequest(ctx, m)
	case kindTermsMismatch:
		reason, err = s.onTermsMismatch(ctx, m)
	case kindReportDeliver:
		reason, err = s.onReportDeliver(ctx, m)
	default:
		return refuse("unknown message kind")
	}
	if err != nil {
		return embassyports.PeerAck{}, err
	}
	if reason != "" {
		return refuse(reason)
	}
	return embassyports.PeerAck{MessageID: m.MessageID, Accepted: true}, nil
}

func decodeBody(m embassyports.PeerMessage, v any) error {
	if err := json.Unmarshal(m.Body, v); err != nil {
		return fmt.Errorf("%w: %s body: %v", ErrBadInput, m.Kind, err)
	}
	return nil
}

func h32(s string) ([32]byte, error) {
	var out [32]byte
	b := common.FromHex(strings.TrimSpace(s))
	if len(b) != 32 {
		return out, fmt.Errorf("%w: want a 32-byte hex value", ErrBadInput)
	}
	copy(out[:], b)
	return out, nil
}

func hexNo0x(b [32]byte) string { return strings.TrimPrefix(common.Bytes2Hex(b[:]), "0x") }
