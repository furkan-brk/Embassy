// Steps of a cross-organisation job: seal, fetch, decrypt, run the tool,
// and store the result.

package embassyjobs

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"time"

	"github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/embassyblob"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/netguard"
	"github.com/agenttale/shared/pkg/nodelicense"
	"github.com/ethereum/go-ethereum/common"
	"go.temporal.io/sdk/temporal"
	"gorm.io/gorm"
)

// Activities run on embassy-jobs-tq. Every one of them takes and returns only
// ids, on-chain references and verdicts: the decrypted call/result is read
// from and written back to the job row (sealed, see content.go) inside the
// activity, so it never reaches Temporal history.
type Activities struct {
	DB      *gorm.DB
	Blobs   *embassyblob.Store
	Keyring *embassycrypto.Keyring
	KEK     string // EMBASSY_KEY_ENCRYPTION_KEY (row content at rest)

	Self         common.Address // this node's wallet address
	ChainID      *big.Int
	JobsContract common.Address

	// Guard + HTTPClient fetch counterparty blobs (netguard, https only).
	Guard      *netguard.Guard
	HTTPClient *http.Client

	MaxBlobBytes int64         // EMBASSY_MAX_BLOB_BYTES
	InboundTTL   time.Duration // EMBASSY_INBOUND_TTL: decrypted content kept this long

	Scopes  ScopeProvider
	Policy  InboundPolicy
	Limiter InboundLimiter
	Runner  LocalToolRunner

	// Settings is what the workflows read through JobSettings.
	Settings Settings

	// Keys, when set, opens envelopes addressed to this node instead of
	// Keyring (an on-prem node whose key stays in its vault, ADR-K18).
	Keys JobKeys

	Now func() time.Time
}

// JobKeys is this node's side of job envelope decryption.
type JobKeys interface {
	// Usable is nil when a key of that version is held and not compromised.
	Usable(version uint32) error
	// Open decrypts an envelope sealed to this node (version from its header).
	Open(env []byte, aad embassycrypto.AAD) ([]byte, error)
}

// keyringKeys is JobKeys over the platform's in-memory keyring.
type keyringKeys struct {
	k   *embassycrypto.Keyring
	now func() time.Time
}

func (k keyringKeys) Usable(v uint32) error {
	if k.k.IsCompromised(v) {
		return errors.New("key version is compromised")
	}
	_, err := k.k.Key(v, k.now())
	return err
}

func (k keyringKeys) Open(env []byte, aad embassycrypto.AAD) ([]byte, error) {
	priv, err := k.k.Key(aad.KeyVersion(), k.now())
	if err != nil {
		return nil, err
	}
	return embassycrypto.Open(env, priv, aad)
}

func (a *Activities) keys() JobKeys {
	if a.Keys != nil {
		return a.Keys
	}
	return keyringKeys{k: a.Keyring, now: a.now}
}

// Typed activity failures (temporal.ApplicationError.Type).
const (
	ErrTypeBadRow   = "EmbassyJobBadRow"
	ErrTypeNotFinal = "EmbassyJobAcceptNotFinal"
)

func (a *Activities) now() time.Time {
	if a.Now != nil {
		return a.Now()
	}
	return time.Now()
}

func (a *Activities) domain() embassyblob.Domain {
	return embassyblob.Domain{ChainID: a.ChainID, Jobs: a.JobsContract}
}

func (a *Activities) maxBlob() int64 {
	if a.MaxBlobBytes > 0 {
		return a.MaxBlobBytes
	}
	return embassyblob.DefaultMaxBlobBytes
}

func (a *Activities) inboundTTL() time.Duration {
	if a.InboundTTL > 0 {
		return a.InboundTTL
	}
	return 7 * 24 * time.Hour
}

func badRow(msg string) error {
	return temporal.NewNonRetryableApplicationError(msg, ErrTypeBadRow, nil)
}

func (a *Activities) jobs() embassydb.Jobs { return embassydb.NewJobs(a.DB) }

func (a *Activities) loadRow(ctx context.Context, id uint, direction string) (*models.EmbassyJob, error) {
	row, err := a.jobs().Get(ctx, id, direction)
	if errors.Is(err, embassydb.ErrNotFound) {
		return nil, badRow(fmt.Sprintf("embassy job row %d (%s) not found", id, direction))
	}
	return row, err
}

// update writes fields at row's version (F-STO-03). Each job row is driven by
// one workflow, so a conflict means an out-of-band write (operator decision,
// a replayed activity): the row is re-read and the write applied once more on
// the fresh version. A second conflict is returned.
func (a *Activities) update(ctx context.Context, row *models.EmbassyJob, fields map[string]any) error {
	err := a.jobs().Update(ctx, row, fields)
	if !errors.Is(err, embassydb.ErrConflict) {
		return err
	}
	fresh, gerr := a.jobs().Get(ctx, row.ID, "")
	if gerr != nil {
		return gerr
	}
	*row = *fresh
	return a.jobs().Update(ctx, row, fields)
}

// ── Outbound (A) ───────────────────────────────────────────────────────────

// SealPayloadInput names the row and the recipient key it must be sealed to.
type SealPayloadInput struct {
	RowID          uint
	PeerPub        string // 0x hex X25519
	PeerKeyVersion uint32
}

// PayloadRef is the createJob argument set (public on-chain data).
type PayloadRef struct {
	Hash   string
	BlobID string
	Size   uint32
}

// SealOutboundPayload encrypts the row's call to the peer's current key,
// stores the envelope in this node's blob store and records the reference. A
// previous envelope (stale-key retry) is deleted first.
func (a *Activities) SealOutboundPayload(ctx context.Context, in SealPayloadInput) (PayloadRef, error) {
	if err := nodelicense.FromEnv(os.Getenv).Check(nodelicense.EmbassyDelivery, nodelicense.Change); err != nil {
		return PayloadRef{}, err
	}
	row, err := a.loadRow(ctx, in.RowID, models.EmbassyJobOut)
	if err != nil {
		return PayloadRef{}, err
	}
	if !common.IsHexAddress(row.Peer) {
		return PayloadRef{}, badRow("outbound row has no valid peer")
	}
	pub, err := embassycrypto.ParsePublicKey(in.PeerPub)
	if err != nil {
		return PayloadRef{}, badRow("peer registry key is malformed")
	}
	plain, err := openContent(a.KEK, row.ContentEnc, row.ContentKeyEnc)
	if err != nil {
		return PayloadRef{}, badRow("outbound call content unavailable: " + err.Error())
	}
	defer clear(plain)
	if old, err := hex32(row.PayloadBlobID); err == nil && row.PayloadBlobID != "" {
		_ = a.Blobs.Delete(ctx, old)
	}
	ref, err := a.Blobs.SealPayload(ctx, embassyblob.PayloadParams{
		ChainID: a.ChainID, Jobs: a.JobsContract, From: a.Self, To: common.HexToAddress(row.Peer),
		RecipientPub: pub, ToKeyVersion: in.PeerKeyVersion,
	}, plain)
	if err != nil {
		if errors.Is(err, embassyblob.ErrBlobTooLarge) {
			return PayloadRef{}, badRow("payload exceeds EMBASSY_MAX_BLOB_BYTES")
		}
		return PayloadRef{}, fmt.Errorf("seal payload: %w", err)
	}
	out := PayloadRef{Hash: blobHex(ref.Hash), BlobID: blobHex(ref.BlobID), Size: ref.Size}
	err = a.update(ctx, row, map[string]any{
		"payload_blob_id": out.BlobID, "payload_hash": out.Hash, "payload_size": out.Size,
		"to_key_version": in.PeerKeyVersion, "state": models.EmbassyJobCreating,
	})
	return out, err
}

// BindInput records the on-chain id once createJob landed.
type BindInput struct {
	RowID      uint
	JobID      string
	TxHash     string
	WorkflowID string
}

// BindOutboundJob stores the job id, binds the payload blob to it (TTL now
// follows the job) and points the row at the watch workflow.
func (a *Activities) BindOutboundJob(ctx context.Context, in BindInput) error {
	row, err := a.loadRow(ctx, in.RowID, models.EmbassyJobOut)
	if err != nil {
		return err
	}
	id, ok := new(big.Int).SetString(in.JobID, 10)
	if !ok {
		return badRow("job id is not decimal")
	}
	if bid, err := hex32(row.PayloadBlobID); err == nil {
		if err := a.Blobs.BindJob(ctx, bid, id); err != nil && !errors.Is(err, embassyblob.ErrNotFound) {
			return err
		}
	}
	jobID := in.JobID
	return a.update(ctx, row, map[string]any{
		"job_id": &jobID, "create_tx_hash": in.TxHash, "workflow_id": in.WorkflowID,
		"state": models.EmbassyJobOpen, "chain_state": chain.JobStateOpen.String(),
	})
}

// LookupCreatedJob finds the job id of our createJob tx in the event index
// (the receipt-timeout path). "" = not indexed yet.
func (a *Activities) LookupCreatedJob(ctx context.Context, txHash string) (string, error) {
	var ev models.EmbassyJobEvent
	err := a.DB.WithContext(ctx).Where("kind = ? AND tx_hash = ? AND from_node = ?", chaintq.JobEventCreated, txHash, a.Self.Hex()).
		Take(&ev).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	return ev.JobID, err
}

// JobEvents returns the indexed (finalized) events of a job, oldest first —
// the catch-up a workflow runs before it starts listening for signals.
func (a *Activities) JobEvents(ctx context.Context, jobID string) ([]chaintq.JobEvent, error) {
	var rows []models.EmbassyJobEvent
	if err := a.DB.WithContext(ctx).Where("job_id = ?", jobID).Order("block, log_index").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]chaintq.JobEvent, 0, len(rows))
	for _, r := range rows {
		out = append(out, chaintq.JobEventFromRow(r))
	}
	return out, nil
}

// StateInput moves a row. Terminal also stamps terminal_at and starts the TTL
// clock of the blob this node served for the job.
type StateInput struct {
	RowID      uint
	State      string
	ChainState string // "" = unchanged
	Reason     uint8
	Error      string // content-free
	DecidedBy  string
}

// SetJobState updates a row's local (and optionally chain) state.
func (a *Activities) SetJobState(ctx context.Context, in StateInput) error {
	for attempt := 0; ; attempt++ {
		err := a.setJobState(ctx, in)
		if !errors.Is(err, embassydb.ErrConflict) || attempt == 1 {
			return err
		}
	}
}

// setJobState is one versioned attempt: a concurrent write makes it fail with
// ErrConflict and SetJobState re-reads, so the terminal check sees the
// newest state (first terminal verdict still wins).
func (a *Activities) setJobState(ctx context.Context, in StateInput) error {
	row, err := a.jobs().Get(ctx, in.RowID, "")
	if err != nil {
		return err
	}
	if models.EmbassyJobTerminal(row.State) {
		return nil // first terminal verdict wins (replays, late signals)
	}
	fields := map[string]any{"state": in.State}
	if in.State == models.EmbassyJobRejected || in.State == models.EmbassyJobCancelled || in.Error == "acceptJob failed" {
		fields["quota_at"] = nil
	}
	if in.ChainState != "" {
		fields["chain_state"] = in.ChainState
	}
	if in.Reason != 0 {
		fields["reason_code"] = in.Reason
	}
	if in.Error != "" {
		fields["error"] = truncate(in.Error, 255)
	}
	if in.DecidedBy != "" {
		fields["decided_by"] = in.DecidedBy
	}
	if models.EmbassyJobTerminal(in.State) {
		now := a.now().UTC()
		fields["terminal_at"] = &now
		served := row.PayloadBlobID
		if row.Direction == models.EmbassyJobIn {
			served = row.ResultBlobID
		}
		if bid, err := hex32(served); err == nil {
			if err := a.Blobs.MarkTerminal(ctx, bid, now); err != nil && !errors.Is(err, embassyblob.ErrNotFound) {
				return err
			}
		}
	}
	return a.jobs().Update(ctx, row, fields)
}

// FetchInput names one counterparty blob and carries the BlobFetch signature
// the chain worker produced for exactly (job, blob, kind, Ts).
type FetchInput struct {
	RowID     uint
	Event     chaintq.JobEvent // created (payload) or completed (result)
	Endpoint  string           // counterparty EmbassyRegistry blobEndpoint
	Signature string
	Ts        uint64
}

// FetchOutcome is a verdict without content.
type FetchOutcome struct {
	Retry  bool   // transient: sign again and retry later
	Reject uint8  // inbound: ADR reason to reject with (0 = none)
	Failed string // outbound: content-free reason the result is unusable
	// NeedsApproval: inbound, in scope, policy wants an operator.
	NeedsApproval bool
}

// FetchOutboundResult downloads B's result, verifies it against the chain and
// decrypts it, then stores the result sealed in the row (TTL
// EMBASSY_INBOUND_TTL). The row becomes completed.
func (a *Activities) FetchOutboundResult(ctx context.Context, in FetchInput) (FetchOutcome, error) {
	if err := nodelicense.FromEnv(os.Getenv).Check(nodelicense.EmbassyDelivery, nodelicense.Change); err != nil {
		return FetchOutcome{}, err
	}
	row, err := a.loadRow(ctx, in.RowID, models.EmbassyJobOut)
	if err != nil {
		return FetchOutcome{}, err
	}
	if row.State == models.EmbassyJobCompleted {
		return FetchOutcome{}, nil // replayed: already stored
	}
	ev := in.Event
	jobID, ok := new(big.Int).SetString(ev.JobID, 10)
	rblob, err1 := hex32(ev.ResultBlobID)
	rhash, err2 := hex32(ev.ResultHash)
	phash, err3 := hex32(row.PayloadHash)
	if !ok || err1 != nil || err2 != nil || err3 != nil {
		return FetchOutcome{Failed: "malformed completion event"}, nil
	}
	env, out := a.fetch(ctx, in, jobID, rblob, embassyblob.KindResult, rhash, ev.ResultSize)
	if env == nil {
		if out.Reject != 0 {
			out.Failed, out.Reject = "result blob unusable (hash/size)", 0
		}
		return out, nil
	}
	hdr, err := embassycrypto.ParseHeader(env)
	if err != nil {
		return FetchOutcome{Failed: "result is not an envelope"}, nil
	}
	if err := a.keys().Usable(hdr.KeyVersion); err != nil {
		return FetchOutcome{Failed: "result sealed to a key version this node cannot use"}, nil
	}
	cev := &chain.JobCompletedEvent{JobID: jobID, From: a.Self, To: common.HexToAddress(row.Peer), ResultBlobID: rblob}
	plain, err := a.keys().Open(env, embassyblob.ResultAADFor(a.ChainID, a.JobsContract, cev, hdr.KeyVersion, phash))
	if err != nil {
		return FetchOutcome{Failed: "result failed to decrypt"}, nil
	}
	defer clear(plain)
	var res Result
	if err := json.Unmarshal(plain, &res); err != nil {
		return FetchOutcome{Failed: "result is not a valid result document"}, nil
	}
	content, key, err := sealContent(a.KEK, plain)
	if err != nil {
		return FetchOutcome{}, err
	}
	now := a.now().UTC()
	exp := now.Add(a.inboundTTL())
	if bid, err := hex32(row.PayloadBlobID); err == nil {
		_ = a.Blobs.MarkTerminal(ctx, bid, now)
	}
	return FetchOutcome{}, a.update(ctx, row, map[string]any{
		"content_enc": content, "content_key_enc": key, "content_expires_at": &exp,
		"result_blob_id": ev.ResultBlobID, "result_hash": ev.ResultHash, "result_size": ev.ResultSize,
		"result_ok": ev.OK && res.OK, "state": models.EmbassyJobCompleted,
		"chain_state": chain.JobStateCompleted.String(), "terminal_at": &now,
	})
}

// fetch runs the signed GET. On failure it returns nil plus the verdict:
// Retry for "not served (yet)", Reject 3/7 for size/hash problems.
func (a *Activities) fetch(ctx context.Context, in FetchInput, jobID *big.Int, blob [32]byte, kind embassyblob.Kind,
	hash [32]byte, size uint32) ([]byte, FetchOutcome) {
	signer, err := a.presigned(jobID, blob, kind, in.Ts, in.Signature)
	if err != nil {
		return nil, FetchOutcome{Retry: true}
	}
	f := &embassyblob.Fetcher{Guard: a.Guard, Client: a.HTTPClient, Signer: signer, Domain: a.domain(),
		MaxBytes: a.maxBlob(), Now: func() time.Time { return time.Unix(int64(in.Ts), 0) }}
	env, err := f.Fetch(ctx, embassyblob.FetchRequest{Endpoint: in.Endpoint, JobID: jobID, BlobID: blob, Kind: kind,
		ExpectedHash: hash, ExpectedSize: size})
	switch {
	case err == nil:
		return env, FetchOutcome{}
	case errors.Is(err, embassyblob.ErrBlobTooLarge):
		return nil, FetchOutcome{Reject: uint8(chain.ReasonSize)}
	case errors.Is(err, embassyblob.ErrBlobUnavailable):
		return nil, FetchOutcome{Retry: true}
	default: // hash mismatch, insecure endpoint, bad request
		return nil, FetchOutcome{Reject: uint8(chain.ReasonBlobFetch)}
	}
}

// presigned turns the chain worker's signature into an embassyblob.Signer
// that only answers for the one digest it was made for.
func (a *Activities) presigned(jobID *big.Int, blob [32]byte, kind embassyblob.Kind, ts uint64, sigHex string) (embassyblob.Signer, error) {
	digest, err := embassyblob.BlobFetchDigest(a.domain(), jobID, blob, kind, ts)
	if err != nil {
		return nil, err
	}
	signer, err := embassyblob.RecoverBlobFetchSigner(a.domain(), jobID, blob, kind, ts, sigHex)
	if err != nil || signer != a.Self {
		return nil, errors.New("blob fetch signature is not this node's")
	}
	raw, err := hex.DecodeString(sigHex[2:])
	if err != nil {
		return nil, err
	}
	return &fixedSigner{addr: a.Self, digest: digest, sig: raw}, nil
}

type fixedSigner struct {
	addr   common.Address
	digest [32]byte
	sig    []byte
}

func (s *fixedSigner) Address() common.Address { return s.addr }

func (s *fixedSigner) SignDigest(_ context.Context, d [32]byte) ([]byte, error) {
	if d != s.digest {
		return nil, errors.New("embassyjobs: presigned digest mismatch")
	}
	return append([]byte(nil), s.sig...), nil
}

// ── Inbound (B) ────────────────────────────────────────────────────────────

// RegisterInput is the finalized JobCreated plus the link verdict the
// workflow read from chain (link check is first in ADR §5.2 step 5).
type RegisterInput struct {
	Event  chaintq.JobEvent
	LinkOK bool
}

// RegisterOutcome is the row id and the first cheap check that failed (0 = none).
type RegisterOutcome struct {
	RowID  uint
	Reject uint8
}

// RegisterInboundJob records the inbound job (idempotent on job id) and runs
// the cheap checks of ADR §5.2 step 5 that need no blob: link, size, rate
// limit, duplicate blob, revoked key.
func (a *Activities) RegisterInboundJob(ctx context.Context, in RegisterInput) (RegisterOutcome, error) {
	ev := in.Event
	if !common.IsHexAddress(ev.From) || ev.To != a.Self.Hex() {
		return RegisterOutcome{}, badRow("inbound event is not addressed to this node")
	}
	var row models.EmbassyJob
	found, err := a.jobs().ByChainID(ctx, models.EmbassyJobIn, ev.JobID)
	if err == nil {
		row = *found
	}
	if errors.Is(err, embassydb.ErrNotFound) {
		jobID := ev.JobID
		key := ev.From + ":" + ev.PayloadBlobID
		dup, err := a.jobs().CountInboundBlobKey(ctx, key)
		if err != nil {
			return RegisterOutcome{}, err
		}
		row = models.EmbassyJob{Direction: models.EmbassyJobIn, JobID: &jobID, Peer: ev.From, State: models.EmbassyJobReceived,
			ChainState: chain.JobStateOpen.String(), LinkVersion: ev.LinkVersion, ToKeyVersion: ev.ToKeyVersion,
			PayloadBlobID: ev.PayloadBlobID, PayloadHash: ev.PayloadHash, PayloadSize: ev.PayloadSize,
			WorkflowID: chaintq.InboundJobWorkflowID(ev.JobID)}
		if dup == 0 {
			row.InboundBlobKey = &key
		}
		if err := a.jobs().Create(ctx, &row); err != nil {
			return RegisterOutcome{}, err
		}
	} else if err != nil {
		return RegisterOutcome{}, err
	}

	out := RegisterOutcome{RowID: row.ID}
	from := common.HexToAddress(ev.From)
	if models.EmbassyJobTerminal(row.State) || row.AdmittedAt != nil {
		return out, nil // replayed activity: verdict already acted on
	}
	// ADR §5.2 step 5 order: link (chain AND this node's mirror) → size →
	// rate/open/bytes limits → duplicate blob → key. All before any fetch.
	switch {
	case !in.LinkOK:
		out.Reject = uint8(chain.ReasonLink)
	case !a.mirrorActive(ctx, from, ev.LinkVersion):
		out.Reject = uint8(chain.ReasonLink)
	case int64(ev.PayloadSize) > a.maxBlob():
		out.Reject = uint8(chain.ReasonSize)
	}
	if out.Reject == 0 && a.Limiter != nil {
		ok, err := a.Limiter.Allow(ctx, LimitInput{From: from, RowID: row.ID, PayloadSize: ev.PayloadSize})
		if err != nil {
			return RegisterOutcome{}, err
		}
		if !ok {
			out.Reject = uint8(chain.ReasonQuota)
		}
	}
	switch {
	case out.Reject != 0:
	case row.InboundBlobKey == nil:
		out.Reject = uint8(chain.ReasonDuplicateBlob)
	case a.keys().Usable(ev.ToKeyVersion) != nil:
		out.Reject = uint8(chain.ReasonKeyRevoked) // compromised, or no key held for that version
	}
	if out.Reject != 0 {
		writeAudit(ctx, a.DB, models.EmbassyAudit{Actor: ActorSystem, Action: AuditJobEarly, JobRow: row.ID, JobID: ev.JobID,
			Peer: from.Hex(), Result: fmt.Sprintf("reject(%d)", out.Reject)})
		return out, nil
	}
	now := a.now().UTC()
	return out, a.update(ctx, &row, map[string]any{"admitted_at": &now})
}

// mirrorActive: the sender's link must also be Active in this node's own
// mirror of finalized link events (ADR §8 authorization) and the job must
// not predate the last revoke.
func (a *Activities) mirrorActive(ctx context.Context, from common.Address, linkVersion uint32) bool {
	l, err := embassydb.NewLinks(a.DB).Get(ctx, from.Hex(), a.Self.Hex())
	return err == nil && l.State == chain.LinkStateActive.String() && linkVersion >= l.RevokedAtVersion && linkVersion <= l.Version
}

// FetchInboundPayload is ADR §5.2 steps 6–7 in one activity: signed fetch →
// hash → decrypt → scope → policy. The decrypted call is sealed into the row
// (EMBASSY_INBOUND_TTL) for the tool run and the #18 operator screen.
func (a *Activities) FetchInboundPayload(ctx context.Context, in FetchInput) (FetchOutcome, error) {
	if err := nodelicense.FromEnv(os.Getenv).Check(nodelicense.EmbassyDelivery, nodelicense.Change); err != nil {
		return FetchOutcome{}, err
	}
	row, err := a.loadRow(ctx, in.RowID, models.EmbassyJobIn)
	if err != nil {
		return FetchOutcome{}, err
	}
	ev := in.Event
	jobID, ok := new(big.Int).SetString(ev.JobID, 10)
	pblob, err1 := hex32(ev.PayloadBlobID)
	phash, err2 := hex32(ev.PayloadHash)
	if !ok || err1 != nil || err2 != nil {
		return FetchOutcome{Reject: uint8(chain.ReasonBlobFetch)}, nil
	}
	if err := a.keys().Usable(ev.ToKeyVersion); err != nil {
		return FetchOutcome{Reject: uint8(chain.ReasonKeyRevoked)}, nil
	}
	env, out := a.fetch(ctx, in, jobID, pblob, embassyblob.KindPayload, phash, ev.PayloadSize)
	if env == nil {
		return out, nil
	}
	created := &chain.JobCreatedEvent{JobID: jobID, From: common.HexToAddress(ev.From), To: a.Self,
		ToKeyVersion: ev.ToKeyVersion, PayloadBlobID: pblob}
	plain, err := a.keys().Open(env, embassyblob.PayloadAADFor(a.ChainID, a.JobsContract, created))
	if err != nil {
		return FetchOutcome{Reject: uint8(chain.ReasonBlobFetch)}, nil
	}
	defer clear(plain)
	var call Call
	if err := json.Unmarshal(plain, &call); err != nil || call.V != callVersion || call.RequestNonce == "" {
		return FetchOutcome{Reject: uint8(chain.ReasonBlobFetch)}, nil
	}
	if _, _, ok := SplitTool(call.Tool); !ok {
		return FetchOutcome{Reject: uint8(chain.ReasonPolicyScope)}, nil
	}
	content, key, err := sealContent(a.KEK, plain)
	if err != nil {
		return FetchOutcome{}, err
	}
	exp := a.now().UTC().Add(a.inboundTTL())
	if err := a.update(ctx, row, map[string]any{"content_enc": content, "content_key_enc": key,
		"content_expires_at": &exp, "tool": call.Tool, "request_nonce": truncate(call.RequestNonce, 64)}); err != nil {
		return FetchOutcome{}, err
	}

	// Scope of the job's OWN link version (ADR §4) through the one
	// IToolScopeVerifier (F-FED-17), then local policy.
	inside := false
	if a.Scopes != nil {
		v := &ScopeVerifier{DB: a.DB, Scopes: a.Scopes, Self: a.Self}
		d, err := v.IsToolInScope(ctx, embassyports.CallerContext{JobID: ev.JobID, PeerWallet: created.From.Hex()}, call.Tool)
		if err != nil {
			return FetchOutcome{}, err
		}
		inside = d.InScope
	}
	audit := func(result string) {
		writeAudit(ctx, a.DB, models.EmbassyAudit{Actor: ActorPolicy, Action: AuditJobPolicy, JobRow: row.ID, JobID: ev.JobID,
			Peer: created.From.Hex(), Result: result, Detail: "tool=" + call.Tool})
	}
	if !inside {
		audit("out_of_scope")
		return FetchOutcome{Reject: uint8(chain.ReasonPolicyScope)}, nil
	}
	policy := a.Policy
	if policy == nil {
		policy = RequireApprovalPolicy{}
	}
	d, err := policy.Decide(ctx, PolicyInput{From: created.From, Tool: call.Tool, LinkVersion: ev.LinkVersion})
	if err != nil {
		return FetchOutcome{}, err
	}
	switch d.Action {
	case DecisionApprove:
		audit("auto")
		return FetchOutcome{}, nil
	case DecisionReject:
		r := d.Reason
		if r == 0 {
			r = chain.ReasonPolicyScope
		}
		audit(fmt.Sprintf("deny reject(%d)", r))
		return FetchOutcome{Reject: uint8(r)}, nil
	default:
		audit("needs_approval")
		return FetchOutcome{NeedsApproval: true}, nil
	}
}

// RunToolInput names the job and A's CURRENT key to seal the result to.
type RunToolInput struct {
	RowID          uint
	PeerPub        string
	PeerKeyVersion uint32
}

// ResultRef is the completeJob argument set.
type ResultRef struct {
	Hash   string
	BlobID string
	Size   uint32
	OK     bool
}

// RunInboundTool executes the tool and seals the result to A. It refuses to
// run unless the FINALIZED JobAccepted of this job is in the event index — the
// workflow only calls it after that signal, this is the belt to its braces.
// Never retried by the workflow (a tool call may not be idempotent); a second
// call for a row that already has a result returns that result unchanged.
func (a *Activities) RunInboundTool(ctx context.Context, in RunToolInput) (ResultRef, error) {
	if err := nodelicense.FromEnv(os.Getenv).Check(nodelicense.EmbassyDelivery, nodelicense.Change); err != nil {
		return ResultRef{}, err
	}
	row, err := a.loadRow(ctx, in.RowID, models.EmbassyJobIn)
	if err != nil {
		return ResultRef{}, err
	}
	if row.ResultBlobID != "" {
		return ResultRef{Hash: row.ResultHash, BlobID: row.ResultBlobID, Size: row.ResultSize, OK: row.ResultOK}, nil
	}
	if row.JobID == nil {
		return ResultRef{}, badRow("inbound row has no job id")
	}
	var finalized int64
	if err := a.DB.WithContext(ctx).Model(&models.EmbassyJobEvent{}).
		Where("job_id = ? AND kind = ? AND to_node = ?", *row.JobID, chaintq.JobEventAccepted, a.Self.Hex()).
		Count(&finalized).Error; err != nil {
		return ResultRef{}, err
	}
	if finalized == 0 {
		return ResultRef{}, temporal.NewNonRetryableApplicationError("job acceptance is not finalized", ErrTypeNotFinal, nil)
	}
	pub, err := embassycrypto.ParsePublicKey(in.PeerPub)
	if err != nil {
		return ResultRef{}, badRow("peer registry key is malformed")
	}
	phash, err := hex32(row.PayloadHash)
	if err != nil {
		return ResultRef{}, badRow("inbound row has no payload hash")
	}
	if err := a.update(ctx, row, map[string]any{"state": models.EmbassyJobRunning}); err != nil {
		return ResultRef{}, err
	}

	res := a.execute(ctx, row)
	plain, err := json.Marshal(res)
	if err != nil {
		return ResultRef{}, err
	}
	defer clear(plain)
	jobID, _ := new(big.Int).SetString(*row.JobID, 10)
	ref, err := a.Blobs.SealResult(ctx, embassyblob.ResultParams{ChainID: a.ChainID, Jobs: a.JobsContract,
		From: common.HexToAddress(row.Peer), To: a.Self, RecipientPub: pub, FromKeyVersion: in.PeerKeyVersion,
		JobID: jobID, PayloadHash: phash}, plain)
	if errors.Is(err, embassyblob.ErrBlobTooLarge) {
		// The output does not fit: tell A so instead of failing silently.
		plain2, _ := json.Marshal(Result{V: callVersion, Error: "result exceeds the size limit"})
		res.OK = false
		ref, err = a.Blobs.SealResult(ctx, embassyblob.ResultParams{ChainID: a.ChainID, Jobs: a.JobsContract,
			From: common.HexToAddress(row.Peer), To: a.Self, RecipientPub: pub, FromKeyVersion: in.PeerKeyVersion,
			JobID: jobID, PayloadHash: phash}, plain2)
	}
	if err != nil {
		return ResultRef{}, fmt.Errorf("seal result: %w", err)
	}
	out := ResultRef{Hash: blobHex(ref.Hash), BlobID: blobHex(ref.BlobID), Size: ref.Size, OK: res.OK}
	return out, a.update(ctx, row, map[string]any{"result_blob_id": out.BlobID, "result_hash": out.Hash,
		"result_size": out.Size, "result_ok": out.OK})
}

// execute runs the decrypted call. Failures become a content-free error result.
func (a *Activities) execute(ctx context.Context, row *models.EmbassyJob) Result {
	fail := func(msg string) Result { return Result{V: callVersion, Error: msg} }
	plain, err := openContent(a.KEK, row.ContentEnc, row.ContentKeyEnc)
	if err != nil {
		return fail("job input no longer available")
	}
	defer clear(plain)
	var call Call
	if err := json.Unmarshal(plain, &call); err != nil {
		return fail("job input unreadable")
	}
	slug, name, ok := SplitTool(call.Tool)
	if !ok || a.Runner == nil {
		return fail("tool not available on this node")
	}
	output, okTool, err := a.Runner.RunTool(ctx, slug, name, call.Args)
	if err != nil {
		return fail("tool execution failed")
	}
	if !json.Valid(output) {
		output, _ = json.Marshal(string(output))
	}
	return Result{V: callVersion, OK: okTool, Output: output}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
