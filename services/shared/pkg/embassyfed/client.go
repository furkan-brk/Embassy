// Sends signed messages to a partner node.

package embassyfed

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/outbox"
	"github.com/ethereum/go-ethereum/common"
	"gorm.io/gorm"
)

// Client sends signed /peer/v1 requests (F-FED-02).
type Client struct {
	Self common.Address
	Sign SignFunc
	HTTP *http.Client // TLS to peers; nil = 10 s default client
	Now  func() time.Time
}

// ErrPeerRefused: the peer answered with a 4xx that retrying cannot fix
// (bad signature, not registered, payload too large, bad request).
var ErrPeerRefused = errors.New("embassyfed: peer refused the request")

func newNonce() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (c *Client) do(ctx context.Context, method, endpoint, path string, body []byte) (*http.Response, []byte, error) {
	now := time.Now
	if c.Now != nil {
		now = c.Now
	}
	ts, nonce := now().UnixMilli(), newNonce()
	sig, err := Sign(c.Sign, method, path, ts, nonce, body)
	if err != nil {
		return nil, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(endpoint, "/")+path, bytes.NewReader(body))
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set(HeaderNode, c.Self.Hex())
	req.Header.Set(HeaderTs, strconv.FormatInt(ts, 10))
	req.Header.Set(HeaderNonce, nonce)
	req.Header.Set(HeaderSig, sig)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, DefaultMaxBody))
	return resp, raw, err
}

// doQuery is a signed GET with a query string; the signature covers the
// path only (the query is a lookup key, not a command).
func (c *Client) doQuery(ctx context.Context, endpoint, path, query string) (*http.Response, []byte, error) {
	now := time.Now
	if c.Now != nil {
		now = c.Now
	}
	ts, nonce := now().UnixMilli(), newNonce()
	sig, err := Sign(c.Sign, http.MethodGet, path, ts, nonce, nil)
	if err != nil {
		return nil, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(endpoint, "/")+path+"?"+query, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set(HeaderNode, c.Self.Hex())
	req.Header.Set(HeaderTs, strconv.FormatInt(ts, 10))
	req.Header.Set(HeaderNonce, nonce)
	req.Header.Set(HeaderSig, sig)
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, DefaultMaxBody))
	return resp, raw, err
}

func statusErr(resp *http.Response, raw []byte) error {
	msg := strings.TrimSpace(string(raw))
	if len(msg) > 300 {
		msg = msg[:300]
	}
	err := fmt.Errorf("peer answered %d: %s", resp.StatusCode, msg)
	switch {
	case resp.StatusCode == http.StatusTooManyRequests, resp.StatusCode >= 500, resp.StatusCode == http.StatusConflict:
		return err // retry (429, 5xx, nonce clash)
	default:
		return fmt.Errorf("%w: %v", ErrPeerRefused, err)
	}
}

// Health calls the unsigned GET /peer/v1/health and returns the node id and
// API version the peer reports.
func (c *Client) Health(ctx context.Context, endpoint string) (nodeID, apiVersion string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(endpoint, "/")+"/peer/v1/health", nil)
	if err != nil {
		return "", "", err
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err != nil {
		return "", "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", "", statusErr(resp, raw)
	}
	var out struct {
		NodeID     string `json:"nodeId"`
		APIVersion string `json:"apiVersion"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", "", errors.New("embassyfed: malformed health answer")
	}
	return out.NodeID, out.APIVersion, nil
}

// FetchScope asks the peer for the tool list behind scope hash on link
// from → to (UC-19). The caller must check the list hashes to hash; the
// peer is not trusted for that.
func (c *Client) FetchScope(ctx context.Context, endpoint string, from, to common.Address, hash string) ([]string, error) {
	path := "/peer/v1/links/" + from.Hex() + "/" + to.Hex() + "/scope"
	resp, raw, err := c.doQuery(ctx, endpoint, path, "hash="+strings.TrimPrefix(strings.ToLower(hash), "0x"))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, statusErr(resp, raw)
	}
	var out struct {
		Tools []string `json:"tools"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, errors.New("embassyfed: malformed scope answer")
	}
	return out.Tools, nil
}

// Ping calls GET /peer/v1/ping and returns the peer's node address.
func (c *Client) Ping(ctx context.Context, endpoint string) (common.Address, error) {
	resp, raw, err := c.do(ctx, http.MethodGet, endpoint, "/peer/v1/ping", nil)
	if err != nil {
		return common.Address{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return common.Address{}, statusErr(resp, raw)
	}
	var out struct {
		Node string `json:"node"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || !common.IsHexAddress(out.Node) {
		return common.Address{}, errors.New("embassyfed: malformed ping answer")
	}
	return common.HexToAddress(out.Node), nil
}

// Send posts one message and returns the peer's ACK.
func (c *Client) Send(ctx context.Context, endpoint string, env Envelope) (embassyports.PeerAck, error) {
	body, err := json.Marshal(env)
	if err != nil {
		return embassyports.PeerAck{}, err
	}
	resp, raw, err := c.do(ctx, http.MethodPost, endpoint, "/peer/v1/messages", body)
	if err != nil {
		return embassyports.PeerAck{}, err
	}
	if resp.StatusCode == http.StatusConflict {
		// 409 is a nonce clash (retry) unless the body is a TERMS_MISMATCH
		// ACK: then the peer has decided and the ACK is the answer.
		var ack embassyports.PeerAck
		if json.Unmarshal(raw, &ack) == nil && ack.Code == CodeTermsMismatch {
			return ack, nil
		}
	}
	if resp.StatusCode != http.StatusOK {
		return embassyports.PeerAck{}, statusErr(resp, raw)
	}
	var ack embassyports.PeerAck
	if err := json.Unmarshal(raw, &ack); err != nil {
		return embassyports.PeerAck{}, errors.New("embassyfed: malformed ACK")
	}
	return ack, nil
}

// ── outbox (reliable send) ────────────────────────────────────────────────

// TopicPeerSend is the outbox topic for outbound peer messages.
const TopicPeerSend = "embassy.peer.send"

// OutboxOptions is the peer schedule (F-FED-02): 30 s doubling to 30 min,
// ±20 %, 12 attempts, then dead (retry from the dashboard via Requeue).
var OutboxOptions = outbox.Options{MaxAttempts: 12, BaseBackoff: 30 * time.Second, MaxBackoff: 30 * time.Minute,
	HandlerTimeout: 20 * time.Second}

type sendPayload struct {
	Peer     string   `json:"peer"`
	Endpoint string   `json:"endpoint"`
	Envelope Envelope `json:"envelope"`
}

// Enqueue records a message in the outbox inside tx (same transaction as
// the business change that caused it). The message id is the idempotency
// key at the receiver.
func Enqueue(tx *gorm.DB, peer, endpoint, kind string, body any) (string, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return "", err
	}
	id := newNonce()
	return id, outbox.Emit(tx, TopicPeerSend, addr(peer), sendPayload{Peer: addr(peer), Endpoint: endpoint,
		Envelope: Envelope{MessageID: id, Kind: kind, Body: raw}})
}

// OutboxHandler delivers TopicPeerSend events. A peer ACK with
// accepted=false is delivered (the peer decided); onAck sees every ACK.
func OutboxHandler(c *Client, onAck func(ctx context.Context, peer string, env Envelope, ack embassyports.PeerAck)) outbox.Handler {
	return func(ctx context.Context, ev outbox.Event) error {
		var p sendPayload
		if err := ev.Decode(&p); err != nil {
			return outbox.Permanent(err)
		}
		ack, err := c.Send(ctx, p.Endpoint, p.Envelope)
		if err != nil {
			if errors.Is(err, ErrPeerRefused) {
				return outbox.Permanent(err)
			}
			return err
		}
		if onAck != nil {
			onAck(ctx, p.Peer, p.Envelope, ack)
		}
		return nil
	}
}

// LinkCapabilities uses the same signed peer transport and trusted endpoint as scope fetches.
func (c *Client) LinkCapabilities(ctx context.Context, endpoint string, peer common.Address) ([]string, error) {
	resp, raw, err := c.do(ctx, http.MethodGet, endpoint, "/peer/v1/link-capabilities", nil)
	if err != nil {
		return nil, err
	}
	var out struct {
		Node  string
		V2    bool `json:"link_scope_v2"`
		Tools []string
	}
	if resp.StatusCode != http.StatusOK || json.Unmarshal(raw, &out) != nil || !out.V2 || !common.IsHexAddress(out.Node) || common.HexToAddress(out.Node) != peer {
		return nil, errors.New("link_scope_v2 unavailable")
	}
	return out.Tools, nil
}

// FetchTerms asks a partner for the link terms behind hash.
func (c *Client) FetchTerms(ctx context.Context, endpoint string, from, to common.Address, hash string) (json.RawMessage, error) {
	path := "/peer/v1/links/" + from.Hex() + "/" + to.Hex() + "/scope"
	resp, raw, err := c.doQuery(ctx, endpoint, path, "hash="+strings.TrimPrefix(hash, "0x"))
	if err != nil {
		return nil, err
	}
	var out struct {
		From, To  string
		ScopeHash string `json:"scope_hash"`
		Terms     json.RawMessage
	}
	if resp.StatusCode != http.StatusOK || json.Unmarshal(raw, &out) != nil ||
		!strings.EqualFold(out.From, from.Hex()) || !strings.EqualFold(out.To, to.Hex()) ||
		!strings.EqualFold(out.ScopeHash, "0x"+strings.TrimPrefix(hash, "0x")) || len(out.Terms) == 0 {
		return nil, errors.New("invalid scope response")
	}
	return out.Terms, nil
}
