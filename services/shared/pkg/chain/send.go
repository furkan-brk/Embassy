// Signs and sends transactions, one nonce at a time per wallet.

package chain

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rpc"
)

// Timeouts for the signer and the RPC transport; vars so tests can shorten
// them.
var (
	// signerRPCTimeout bounds each RPC call made while holding the signer
	// lock (pending nonce, gas price, send), so one hung provider can't hold
	// every writer on the key hostage.
	signerRPCTimeout = 15 * time.Second
	// signerReconcileAfter is how long the local nonce may run ahead of the
	// RPC's pending nonce before it is treated as stale. If a sent tx was
	// dropped from the mempool, pending stays at its nonce forever and the
	// local counter would otherwise leave a permanent gap for every writer.
	signerReconcileAfter = 30 * time.Second
	// rpcHTTPTimeout is the whole-request timeout of the HTTP client every
	// constructor in this package dials with.
	rpcHTTPTimeout = 30 * time.Second
)

// txSigner is the single writer for one (chainID, from) account in this
// process. Every client in this package that signs with the same key gets the
// same *txSigner from signerFor, so RegistryClient, CreditsClient,
// CaseBridgeClient (and any future writer) built from one REGISTRY_PRIVATE_KEY
// serialize their nonces instead of racing each other for PendingNonceAt.
//
// Known limit: this only closes the in-process race. Separate processes using
// the same key (microservice mode) can still collide on a nonce.
type txSigner struct {
	sign    SignHashFunc
	from    common.Address
	chainID *big.Int

	// sem is a capacity-1 semaphore rather than a sync.Mutex so a waiter
	// whose ctx is cancelled gives up instead of queueing behind a slow send.
	sem chan struct{}
	// next is the nonce this process expects to use next; valid only when
	// hasNext is true. Cleared on a definitive send rejection so the
	// following call re-reads PendingNonceAt from the RPC.
	next    uint64
	hasNext bool
	// lastSendAt is when next was last advanced; see signerReconcileAfter.
	lastSendAt time.Time
}

// String, GoString and Format print only the address, so a signer that ends
// up in a log line or a %+v / %#v dump never exposes the private key.
func (s *txSigner) String() string   { return "txSigner{from: " + s.from.Hex() + "}" }
func (s *txSigner) GoString() string { return s.String() }
func (s *txSigner) Format(f fmt.State, _ rune) {
	_, _ = io.WriteString(f, s.String())
}

type signerKey struct {
	chainID string
	from    common.Address
}

var (
	signersMu sync.Mutex
	signers   = map[signerKey]*txSigner{}
)

// SignHashFunc signs a 32-byte transaction hash for one account and returns
// [R ‖ S ‖ V] with V ∈ {0,1}. The node keyring's Vault.SignTransaction has
// this shape (F-CHN-02): the private key never leaves the vault.
type SignHashFunc func(digest [32]byte) ([]byte, error)

// signerFor returns the process-wide signer for key on chainID, creating it on
// first use. The same key + chainID always yields the same instance.
func signerFor(key *ecdsa.PrivateKey, chainID *big.Int) *txSigner {
	return signerForFunc(crypto.PubkeyToAddress(key.PublicKey), func(d [32]byte) ([]byte, error) {
		return crypto.Sign(d[:], key)
	}, chainID)
}

// signerForFunc is signerFor for an external key holder: from is the account
// sign answers for (every signature is checked against it before sending).
func signerForFunc(from common.Address, sign SignHashFunc, chainID *big.Int) *txSigner {
	k := signerKey{chainID: chainID.String(), from: from}

	signersMu.Lock()
	defer signersMu.Unlock()
	if s, ok := signers[k]; ok {
		return s
	}
	s := &txSigner{
		sign:    sign,
		from:    from,
		chainID: new(big.Int).Set(chainID),
		sem:     make(chan struct{}, 1),
	}
	signers[k] = s
	return s
}

// ErrSendAmbiguous is returned when eth_sendRawTransaction failed without a
// definitive answer from the node (timeout, dropped connection, HTTP error):
// the signed tx may have reached the mempool and may still mine. TxHash is
// the hash it will have if it does. The signer keeps its nonce advanced; if
// the tx never lands, the signerReconcileAfter check reclaims the nonce.
type ErrSendAmbiguous struct {
	TxHash common.Hash
	Err    error
}

func (e *ErrSendAmbiguous) Error() string {
	return "chain: send tx outcome unknown (tx " + e.TxHash.Hex() + " may still mine): " + e.Err.Error()
}
func (e *ErrSendAmbiguous) Unwrap() error { return e.Err }

// send builds, signs and submits a legacy transaction under the signer's
// lock. The nonce is max(local next, PendingNonceAt) so transactions sent
// from outside this process are still accounted for, while back-to-back
// sends here don't depend on the RPC's pending view having caught up.
//
// On *ErrSendAmbiguous the signed tx is returned alongside the error.
func (s *txSigner) send(
	ctx context.Context,
	ec *ethclient.Client,
	to common.Address,
	gasLimit uint64,
	calldata []byte,
) (*types.Transaction, error) {
	select {
	case s.sem <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-s.sem }()

	signed, err := s.signAndSendLocked(ctx, ec, to, gasLimit, calldata)
	var amb *ErrSendAmbiguous
	if err == nil || errors.As(err, &amb) {
		// Sent, or possibly sent: never hand this nonce out again on a guess.
		s.next = signed.Nonce() + 1
		s.hasNext = true
		s.lastSendAt = time.Now()
		return signed, err
	}
	// Definitive: nothing left this process, or the node rejected the tx.
	// Let the RPC decide the nonce on the next call.
	s.hasNext = false
	return nil, err
}

func (s *txSigner) signAndSendLocked(
	ctx context.Context,
	ec *ethclient.Client,
	to common.Address,
	gasLimit uint64,
	calldata []byte,
) (*types.Transaction, error) {
	rpcCtx, cancel := context.WithTimeout(ctx, signerRPCTimeout)
	nonce, err := ec.PendingNonceAt(rpcCtx, s.from)
	cancel()
	if err != nil {
		return nil, fmt.Errorf("chain: pending nonce: %w", redactRPCError(err))
	}
	if s.hasNext && s.next > nonce {
		if time.Since(s.lastSendAt) >= signerReconcileAfter {
			// Pending never caught up: the tx(s) above it were dropped.
			// Re-use the RPC's nonce so later sends can be mined at all.
			s.hasNext = false
		} else {
			nonce = s.next
		}
	}
	rpcCtx, cancel = context.WithTimeout(ctx, signerRPCTimeout)
	gasPrice, err := ec.SuggestGasPrice(rpcCtx)
	cancel()
	if err != nil {
		return nil, fmt.Errorf("chain: gas price: %w", redactRPCError(err))
	}
	tx := types.NewTx(&types.LegacyTx{
		Nonce:    nonce,
		To:       &to,
		Value:    big.NewInt(0),
		Gas:      gasLimit,
		GasPrice: gasPrice,
		Data:     calldata,
	})
	txs := types.LatestSignerForChainID(s.chainID)
	h := txs.Hash(tx)
	sig, err := s.sign(h)
	if err != nil {
		return nil, fmt.Errorf("chain: sign tx: %w", err)
	}
	signed, err := tx.WithSignature(txs, sig)
	if err != nil {
		return nil, fmt.Errorf("chain: sign tx: %w", err)
	}
	if got, err := types.Sender(txs, signed); err != nil || got != s.from {
		return nil, errors.New("chain: sign tx: signature does not belong to the signer account")
	}
	rpcCtx, cancel = context.WithTimeout(ctx, signerRPCTimeout)
	if journal, ok := ctx.Value(rotationJournal{}).(func(*types.Transaction) error); ok {
		if err := journal(signed); err != nil {
			cancel()
			return nil, err
		}
	}
	err = ec.SendTransaction(rpcCtx, signed)
	cancel()
	if err == nil {
		return signed, nil
	}
	var rpcErr rpc.Error
	if errors.As(err, &rpcErr) {
		// The node answered with a JSON-RPC error (nonce too low,
		// underpriced, insufficient funds, invalid sender, pool full, …):
		// a definitive verdict on this tx.
		if strings.Contains(strings.ToLower(rpcErr.Error()), "already known") {
			return signed, nil // this exact tx is already in the pool
		}
		return nil, fmt.Errorf("chain: send tx: %w", redactRPCError(err))
	}
	// Transport failure, timeout or HTTP status error: it may have gone out.
	return signed, &ErrSendAmbiguous{TxHash: signed.Hash(), Err: redactRPCError(err)}
}

// waitForReceipt polls for txHash's receipt every pollInterval until timeout
// elapses or ctx is cancelled, returning ErrReceiptTimeout in the former case.
// Shared by every writer in this package; it reuses a single timer via Reset
// rather than allocating a time.After per poll. The whole loop, including a
// receipt call that hangs, is bounded by timeout.
func waitForReceipt(ctx context.Context, ec *ethclient.Client, txHash common.Hash, timeout, pollInterval time.Duration) (*types.Receipt, error) {
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	timer := time.NewTimer(pollInterval)
	defer timer.Stop()
	for {
		receipt, err := ec.TransactionReceipt(waitCtx, txHash)
		if err == nil && receipt != nil {
			return receipt, nil
		}
		select {
		case <-waitCtx.Done():
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, ErrReceiptTimeout
		case <-timer.C:
			timer.Reset(pollInterval)
		}
	}
}

// dialRPC dials rpcURL with a bounded HTTP client (rpcHTTPTimeout per
// request). Errors are redacted: provider URLs often carry API keys.
//
// rpcURL may be a comma-separated list "primary,fallback1,…" (F-CHN-02): each
// request goes to the first endpoint and moves to the next one on a transport
// error or an HTTP 429/5xx answer. JSON-RPC errors (a revert, "nonce too
// low") are answers, not outages, and are never retried on another endpoint.
func dialRPC(rpcURL string) (*ethclient.Client, error) {
	urls := SplitRPCURLs(rpcURL)
	if len(urls) == 0 {
		return nil, errors.New("chain: rpc url is required")
	}
	hc := &http.Client{Timeout: rpcHTTPTimeout}
	if len(urls) > 1 {
		fb := make([]*url.URL, 0, len(urls))
		for _, raw := range urls {
			u, err := url.Parse(raw)
			if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
				return nil, fmt.Errorf("chain: rpc url %d is not an http(s) url", len(fb)+1)
			}
			fb = append(fb, u)
		}
		hc.Transport = &failoverTransport{urls: fb, next: http.DefaultTransport}
	}
	rc, err := rpc.DialOptions(context.Background(), urls[0], rpc.WithHTTPClient(hc))
	if err != nil {
		return nil, fmt.Errorf("chain: dial rpc: %w", redactRPCError(err))
	}
	return ethclient.NewClient(rc), nil
}

// SplitRPCURLs splits a comma-separated RPC list, dropping blanks.
func SplitRPCURLs(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// failoverTransport replays each request against the configured endpoints
// in order until one answers with a status below 500 (429 also fails over).
type failoverTransport struct {
	urls []*url.URL
	next http.RoundTripper
}

func (t *failoverTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var body []byte
	if req.Body != nil {
		b, err := io.ReadAll(req.Body)
		_ = req.Body.Close()
		if err != nil {
			return nil, err
		}
		body = b
	}
	var lastErr error
	for i, u := range t.urls {
		if err := req.Context().Err(); err != nil {
			return nil, err
		}
		r := req.Clone(req.Context())
		r.URL = u
		r.Host = u.Host
		r.Body = io.NopCloser(bytes.NewReader(body))
		r.ContentLength = int64(len(body))
		resp, err := t.next.RoundTrip(r)
		if err == nil && resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {
			return resp, nil
		}
		if err == nil {
			lastErr = fmt.Errorf("rpc endpoint %d answered HTTP %d", i+1, resp.StatusCode)
			if i == len(t.urls)-1 {
				return resp, nil // let the rpc client surface the last status as usual
			}
			_ = resp.Body.Close()
			continue
		}
		lastErr = fmt.Errorf("rpc endpoint %d: %w", i+1, err)
	}
	return nil, fmt.Errorf("chain: all %d rpc endpoints failed: %w", len(t.urls), lastErr)
}

// redactedRPCError stands in for an error whose text embedded the RPC URL. It
// unwraps to the *url.Error's inner cause, so errors.Is(err,
// context.DeadlineExceeded) keeps working while the URL is unreachable.
type redactedRPCError struct {
	msg   string
	cause error
}

func (e *redactedRPCError) Error() string { return e.msg }
func (e *redactedRPCError) Unwrap() error { return e.cause }

// redactRPCError strips the RPC URL's path, query and userinfo (where
// providers put API keys) from a transport error before it is wrapped or
// logged. Errors without a *url.Error are returned unchanged.
func redactRPCError(err error) error {
	if err == nil {
		return nil
	}
	var ue *url.Error
	if !errors.As(err, &ue) || ue.URL == "" {
		return err
	}
	msg := strings.ReplaceAll(err.Error(), ue.URL, redactURL(ue.URL))
	return &redactedRPCError{msg: msg, cause: ue.Err}
}

func redactURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "<redacted rpc url>"
	}
	return u.Scheme + "://" + u.Host + "/<redacted>"
}
