// Fetches an encrypted blob from a partner and checks its hash.

package embassyblob

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/netguard"
	"github.com/ethereum/go-ethereum/common"
)

var (
	// ErrInsecureEndpoint: the registered blobEndpoint is not a plain https
	// URL (ADR §6.2: https only, no credentials, query or fragment).
	ErrInsecureEndpoint = errors.New("embassyblob: blob endpoint must be an https URL")
	// ErrBlobUnavailable: the remote node did not serve the blob (any non-200,
	// transport error, or wrong length). Maps to reject(7).
	ErrBlobUnavailable = errors.New("embassyblob: blob not available")
	// ErrHashMismatch: the served bytes do not hash to the on-chain value.
	// Maps to reject(7).
	ErrHashMismatch = errors.New("embassyblob: blob hash does not match the chain")
)

// Fetcher downloads blobs from a counterparty's blob endpoint (the
// "çeken taraf" of ADR §6.2): signed GET, SSRF-guarded, size-bounded, hash-
// checked against the on-chain value before any decryption happens.
type Fetcher struct {
	// Guard is the SSRF wall (required): resolve-then-dial, private ranges
	// blocked. The registry's blobEndpoint is attacker-controlled data.
	Guard *netguard.Guard
	// Client carries timeouts / TLS config. nil → 30 s timeout. Redirects are
	// never followed regardless of its CheckRedirect.
	Client *http.Client
	// Signer is this node's wallet (job.to for payloads, job.from for results).
	Signer Signer
	Domain Domain
	// MaxBytes is EMBASSY_MAX_BLOB_BYTES (default 8 MiB).
	MaxBytes int64
	Now      func() time.Time
}

// FetchRequest names one blob as the chain describes it.
type FetchRequest struct {
	Endpoint     string // counterparty EmbassyRegistry.Node.blobEndpoint
	JobID        *big.Int
	BlobID       [32]byte
	Kind         Kind
	ExpectedHash [32]byte // JobCreated.payloadHash / JobCompleted.resultHash
	ExpectedSize uint32   // JobCreated.payloadSize / JobCompleted.resultSize
}

// Fetch returns the envelope after checking len == ExpectedSize and
// keccak256 == ExpectedHash. A size over MaxBytes fails with ErrBlobTooLarge
// before any request is made (reject(3)).
func (f *Fetcher) Fetch(ctx context.Context, req FetchRequest) ([]byte, error) {
	if f.Guard == nil || f.Signer == nil {
		return nil, errors.New("embassyblob: fetcher needs a netguard and a signer")
	}
	maxBytes := f.MaxBytes
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBlobBytes
	}
	if req.ExpectedSize == 0 || int64(req.ExpectedSize) > maxBytes {
		return nil, ErrBlobTooLarge
	}
	if !req.Kind.valid() {
		return nil, fmt.Errorf("embassyblob: invalid kind %d", req.Kind)
	}
	target, err := BlobURL(req.Endpoint, req.BlobID, req.JobID)
	if err != nil {
		return nil, err
	}
	now := time.Now
	if f.Now != nil {
		now = f.Now
	}
	ts := uint64(now().Unix())
	sig, err := SignBlobFetch(ctx, f.Signer, f.Domain, req.JobID, req.BlobID, req.Kind, ts)
	if err != nil {
		return nil, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set(HeaderTs, strconv.FormatUint(ts, 10))
	httpReq.Header.Set(HeaderSig, sig)

	client := &http.Client{Timeout: 30 * time.Second}
	if f.Client != nil {
		c := *f.Client
		client = &c
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := f.Guard.DoResponse(client, httpReq)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBlobUnavailable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, ErrBlobUnavailable
	}
	env, err := io.ReadAll(io.LimitReader(resp.Body, int64(req.ExpectedSize)+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBlobUnavailable, err)
	}
	if len(env) != int(req.ExpectedSize) {
		return nil, ErrBlobUnavailable
	}
	if embassycrypto.PayloadHash(env) != req.ExpectedHash {
		return nil, ErrHashMismatch
	}
	return env, nil
}

// BlobURL builds {endpoint}/v1/blobs/{blobId}?job={jobId}, enforcing an https
// endpoint without credentials, query or fragment.
func BlobURL(endpoint string, blobID [32]byte, jobID *big.Int) (string, error) {
	u, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" {
		return "", ErrInsecureEndpoint
	}
	if jobID == nil || jobID.Sign() < 0 || jobID.BitLen() > 256 {
		return "", errBadUint256
	}
	u.Path = strings.TrimRight(u.Path, "/") + PathPrefix + FormatBlobID(blobID)
	u.RawPath = ""
	u.RawQuery = "job=" + jobID.String()
	return u.String(), nil
}

// PayloadAADFor builds the payload AAD from the finalized JobCreated event —
// the recipient must never take these fields from the envelope (ADR §6.1).
func PayloadAADFor(chainID *big.Int, jobs common.Address, ev *chain.JobCreatedEvent) embassycrypto.PayloadAAD {
	return embassycrypto.PayloadAAD{ChainID: chainID, Jobs: jobs, From: ev.From, To: ev.To,
		BlobID: ev.PayloadBlobID, ToKeyVersion: ev.ToKeyVersion}
}

// ResultAADFor builds the result AAD from the finalized JobCompleted event and
// the job's payloadHash (from A's own JobCreated record).
//
// fromKeyVersion is not in any event (ADR §6.1 gap): B seals to A's key
// version current at completion, which A may have rotated since. A therefore
// takes it from the envelope header (embassycrypto.ParseHeader) and accepts it
// only if its Keyring still holds that version and it is not compromised. This
// is safe: the version is authenticated through the AAD, and only a key A
// holds can open the envelope.
func ResultAADFor(chainID *big.Int, jobs common.Address, ev *chain.JobCompletedEvent, fromKeyVersion uint32, payloadHash [32]byte) embassycrypto.ResultAAD {
	return embassycrypto.ResultAAD{ChainID: chainID, Jobs: jobs, From: ev.From, To: ev.To,
		ResultBlobID: ev.ResultBlobID, FromKeyVersion: fromKeyVersion, JobID: ev.JobID, PayloadHash: payloadHash}
}
