// Package embassyblob is the sender-side payload store of the chain federation
// (docs/rfc/zincir-federasyonu.md K4/K5/§6.2, E9 #16): every node keeps the
// encrypted blobs IT sent (A: job inputs, B: job results) in its own object
// store, serves them read-only to the job counterparty over an EIP-712-signed
// GET, and deletes them EMBASSY_BLOB_TTL after the job reaches a terminal
// state.
//
// Invariant: nothing payload-related goes on-chain. The only values a caller
// passes to EmbassyJobs are an OnChainRef — keccak256(envelope), a random
// blob id and the padded envelope length.
//
// The package has no DB or Temporal dependency: the blob metadata index is the
// Catalog interface and the listener's job index is the JobLookup interface,
// both supplied by the wiring layer (#17).
package embassyblob

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/objstore"
	"github.com/ethereum/go-ethereum/common"
)

const (
	// DefaultTTL is EMBASSY_BLOB_TTL's default (ADR K5).
	DefaultTTL = 7 * 24 * time.Hour
	// DefaultMaxBlobBytes is EMBASSY_MAX_BLOB_BYTES' default (ADR §8).
	DefaultMaxBlobBytes = 8 << 20

	keyPrefix   = "embassy/blobs/"
	contentType = "application/octet-stream"
)

var (
	// ErrNotFound is objstore.ErrNotFound, so callers can match either.
	ErrNotFound = objstore.ErrNotFound
	// ErrDuplicate: a blob with this id already exists.
	ErrDuplicate = errors.New("embassyblob: blob id already exists")
	// ErrNotEnvelope: Put refuses bytes that are not an embassycrypto
	// envelope, so plaintext can never be stored or served by mistake.
	ErrNotEnvelope = errors.New("embassyblob: data is not an encrypted envelope")
	// ErrBlobTooLarge: the envelope exceeds EMBASSY_MAX_BLOB_BYTES.
	ErrBlobTooLarge = errors.New("embassyblob: blob exceeds the size limit")
)

// Kind is the EIP-712 BlobFetch.kind value. 0 is invalid on purpose.
type Kind uint8

const (
	KindPayload Kind = 1 // job input, served by job.from to job.to
	KindResult  Kind = 2 // job result, served by job.to to job.from
)

func (k Kind) valid() bool { return k == KindPayload || k == KindResult }

// ObjectStore is the subset of *objstore.Store this package needs (MinIO).
// MemObjectStore and DirStore are the test and disk-fallback implementations.
// The MinIO bucket must have versioning disabled, or deletes are not real
// (ADR §10).
type ObjectStore interface {
	Put(ctx context.Context, key string, data []byte, contentType string) error
	Get(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
}

// Record is the metadata index row of one stored blob.
type Record struct {
	BlobID    [32]byte
	Kind      Kind
	Hash      [32]byte // keccak256(envelope) — the on-chain payloadHash/resultHash
	Size      uint32   // len(envelope) — the on-chain payloadSize/resultSize
	CreatedAt time.Time
	// JobID is set once the job is known on-chain (nil = createJob never
	// landed; the blob is an orphan and expires TTL after CreatedAt).
	JobID *big.Int
	// TerminalAt is when the job reached Completed/Rejected/Cancelled
	// (zero = still open). The blob expires TTL after it (ADR K5).
	TerminalAt time.Time
}

// Catalog is the blob metadata index. A DB-backed implementation belongs to
// the wiring layer; MemCatalog is the in-memory one.
type Catalog interface {
	Insert(ctx context.Context, r Record) error // ErrDuplicate if the id exists
	Get(ctx context.Context, blobID [32]byte) (Record, error)
	BindJob(ctx context.Context, blobID [32]byte, jobID *big.Int) error
	MarkTerminal(ctx context.Context, blobID [32]byte, at time.Time) error
	// Expired lists up to limit records with TerminalAt ≤ cutoff, or with no
	// job bound and CreatedAt ≤ cutoff.
	Expired(ctx context.Context, cutoff time.Time, limit int) ([]Record, error)
	Delete(ctx context.Context, blobID [32]byte) error
}

// Options configures a Store. Zero values take the defaults.
type Options struct {
	TTL          time.Duration    // EMBASSY_BLOB_TTL (default 7 days)
	MaxBlobBytes int64            // EMBASSY_MAX_BLOB_BYTES (default 8 MiB)
	Rand         io.Reader        // blob ids and envelope randomness (default crypto/rand)
	Now          func() time.Time // default time.Now
	SweepBatch   int              // records per Expired call (default 256)
}

// Store is one node's encrypted blob store.
type Store struct {
	obj ObjectStore
	cat Catalog
	opt Options
}

// New builds a Store. obj must be non-nil: a federation node cannot run
// without somewhere to keep the blobs it sends.
func New(obj ObjectStore, cat Catalog, opt Options) (*Store, error) {
	if obj == nil || cat == nil {
		return nil, errors.New("embassyblob: object store and catalog are required")
	}
	if p, ok := obj.(*objstore.Store); ok && p == nil {
		return nil, errors.New("embassyblob: object store is disabled (empty endpoint)")
	}
	if opt.TTL <= 0 {
		opt.TTL = DefaultTTL
	}
	if opt.MaxBlobBytes <= 0 {
		opt.MaxBlobBytes = DefaultMaxBlobBytes
	}
	if opt.Now == nil {
		opt.Now = time.Now
	}
	if opt.SweepBatch <= 0 {
		opt.SweepBatch = 256
	}
	return &Store{obj: obj, cat: cat, opt: opt}, nil
}

// TTL is the configured blob retention after a terminal job state.
func (s *Store) TTL() time.Duration { return s.opt.TTL }

// ObjectKey is the object-store key of a blob.
func ObjectKey(blobID [32]byte) string { return keyPrefix + hex.EncodeToString(blobID[:]) }

// NewBlobID draws a random blob id (ADR §6.1: never derived from content).
func (s *Store) NewBlobID() ([32]byte, error) { return embassycrypto.NewBlobID(s.opt.Rand) }

// Put stores an envelope under blobID. The bytes must parse as an
// embassycrypto envelope and fit the size limit.
func (s *Store) Put(ctx context.Context, blobID [32]byte, kind Kind, env []byte) (Record, error) {
	if !kind.valid() {
		return Record{}, fmt.Errorf("embassyblob: invalid kind %d", kind)
	}
	if _, err := embassycrypto.ParseHeader(env); err != nil {
		return Record{}, ErrNotEnvelope
	}
	if int64(len(env)) > s.opt.MaxBlobBytes {
		return Record{}, ErrBlobTooLarge
	}
	rec := Record{BlobID: blobID, Kind: kind, Hash: embassycrypto.PayloadHash(env),
		Size: uint32(len(env)), CreatedAt: s.opt.Now()}
	// Catalog first: a duplicate id is rejected before any object is written,
	// and a crash after this line leaves an orphan row the sweeper reclaims.
	if err := s.cat.Insert(ctx, rec); err != nil {
		return Record{}, err
	}
	if err := s.obj.Put(ctx, ObjectKey(blobID), env, contentType); err != nil {
		_ = s.cat.Delete(ctx, blobID)
		return Record{}, err
	}
	return rec, nil
}

// Get returns a stored envelope with its record. Blobs absent from the
// catalog (never ours, or swept) are ErrNotFound.
func (s *Store) Get(ctx context.Context, blobID [32]byte) ([]byte, Record, error) {
	rec, err := s.cat.Get(ctx, blobID)
	if err != nil {
		return nil, Record{}, err
	}
	env, err := s.obj.Get(ctx, ObjectKey(blobID))
	if err != nil {
		return nil, Record{}, err
	}
	return env, rec, nil
}

// Delete removes a blob and its record. Absent blobs are not an error.
func (s *Store) Delete(ctx context.Context, blobID [32]byte) error {
	if err := s.obj.Delete(ctx, ObjectKey(blobID)); err != nil {
		return err
	}
	if err := s.cat.Delete(ctx, blobID); err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	return nil
}

// BindJob records the on-chain job id of a blob (from the JobCreated event
// for payloads; known up front for results).
func (s *Store) BindJob(ctx context.Context, blobID [32]byte, jobID *big.Int) error {
	return s.cat.BindJob(ctx, blobID, jobID)
}

// MarkTerminal starts the TTL clock: call it when the job's finalized
// JobCompleted / JobRejected / JobCancelled event is seen.
func (s *Store) MarkTerminal(ctx context.Context, blobID [32]byte, at time.Time) error {
	return s.cat.MarkTerminal(ctx, blobID, at)
}

// Sweep deletes every blob whose retention ended at or before now: TTL after
// the job's terminal state, or TTL after creation for a blob whose job never
// appeared on-chain. A blob whose job is still open is never swept. Object
// deletion failures leave the record in place for the next run and are
// returned joined; deleted counts the blobs actually removed.
func (s *Store) Sweep(ctx context.Context, now time.Time) (deleted int, err error) {
	cutoff := now.Add(-s.opt.TTL)
	var errs []error
	seen := map[[32]byte]bool{}
	for {
		recs, lerr := s.cat.Expired(ctx, cutoff, s.opt.SweepBatch)
		if lerr != nil {
			return deleted, errors.Join(append(errs, lerr)...)
		}
		progressed := false
		for _, r := range recs {
			if seen[r.BlobID] {
				continue // failed earlier in this run; do not spin on it
			}
			seen[r.BlobID] = true
			if derr := s.Delete(ctx, r.BlobID); derr != nil {
				errs = append(errs, fmt.Errorf("blob %x: %w", r.BlobID[:4], derr))
				continue
			}
			deleted++
			progressed = true
		}
		if len(recs) < s.opt.SweepBatch || !progressed {
			return deleted, errors.Join(errs...)
		}
		if ctx.Err() != nil {
			return deleted, errors.Join(append(errs, ctx.Err())...)
		}
	}
}

// OnChainRef is everything about a blob that may be written on-chain —
// exactly the createJob(…, payloadHash, payloadBlobId, payloadSize) /
// completeJob(…, resultHash, resultBlobId, resultSize, …) arguments. All
// fields are fixed-size; there is no way to put envelope bytes in it.
type OnChainRef struct {
	Hash   [32]byte
	BlobID [32]byte
	Size   uint32
}

// PayloadParams describes a job input A is about to send to B.
type PayloadParams struct {
	ChainID      *big.Int
	Jobs         common.Address // EmbassyJobs
	From         common.Address // this node (A)
	To           common.Address // recipient node (B)
	RecipientPub embassycrypto.PublicKey
	ToKeyVersion uint32 // B's current keyVersion (createJob rejects any other)
}

// SealPayload draws a random blob id, encrypts plaintext to B under the
// payload AAD (ADR §6.1), stores the envelope and returns the createJob
// arguments.
func (s *Store) SealPayload(ctx context.Context, p PayloadParams, plaintext []byte) (OnChainRef, error) {
	id, err := s.NewBlobID()
	if err != nil {
		return OnChainRef{}, err
	}
	aad := embassycrypto.PayloadAAD{ChainID: p.ChainID, Jobs: p.Jobs, From: p.From, To: p.To,
		BlobID: id, ToKeyVersion: p.ToKeyVersion}
	return s.sealAndPut(ctx, id, KindPayload, p.RecipientPub, aad, plaintext, nil)
}

// ResultParams describes a job result B is about to return to A.
type ResultParams struct {
	ChainID        *big.Int
	Jobs           common.Address
	From           common.Address // job.from (A, the result recipient)
	To             common.Address // job.to (this node, B)
	RecipientPub   embassycrypto.PublicKey
	FromKeyVersion uint32 // A's current keyVersion
	JobID          *big.Int
	PayloadHash    [32]byte // job.payloadHash
}

// SealResult encrypts a result to A under the result AAD (bound to jobId and
// payloadHash), stores it bound to the job and returns the completeJob
// arguments.
func (s *Store) SealResult(ctx context.Context, p ResultParams, plaintext []byte) (OnChainRef, error) {
	id, err := s.NewBlobID()
	if err != nil {
		return OnChainRef{}, err
	}
	aad := embassycrypto.ResultAAD{ChainID: p.ChainID, Jobs: p.Jobs, From: p.From, To: p.To,
		ResultBlobID: id, FromKeyVersion: p.FromKeyVersion, JobID: p.JobID, PayloadHash: p.PayloadHash}
	return s.sealAndPut(ctx, id, KindResult, p.RecipientPub, aad, plaintext, p.JobID)
}

func (s *Store) sealAndPut(ctx context.Context, id [32]byte, kind Kind, to embassycrypto.PublicKey,
	aad embassycrypto.AAD, plaintext []byte, jobID *big.Int) (OnChainRef, error) {
	if size, err := embassycrypto.BucketSize(len(plaintext)); err != nil || int64(size) > s.opt.MaxBlobBytes {
		return OnChainRef{}, ErrBlobTooLarge
	}
	env, err := embassycrypto.Seal(s.opt.Rand, to, aad, plaintext)
	if err != nil {
		return OnChainRef{}, err
	}
	rec, err := s.Put(ctx, id, kind, env)
	if err != nil {
		return OnChainRef{}, err
	}
	if jobID != nil {
		if err := s.cat.BindJob(ctx, id, jobID); err != nil {
			return OnChainRef{}, err
		}
	}
	return OnChainRef{Hash: rec.Hash, BlobID: id, Size: rec.Size}, nil
}

// ---------------------------------------------------------------------------
// In-memory and disk implementations.

// MemCatalog is an in-memory Catalog (tests, single-process dev).
type MemCatalog struct {
	mu   sync.Mutex
	recs map[[32]byte]Record
}

func NewMemCatalog() *MemCatalog { return &MemCatalog{recs: map[[32]byte]Record{}} }

func (c *MemCatalog) Insert(_ context.Context, r Record) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.recs[r.BlobID]; ok {
		return ErrDuplicate
	}
	c.recs[r.BlobID] = r
	return nil
}

func (c *MemCatalog) Get(_ context.Context, id [32]byte) (Record, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	r, ok := c.recs[id]
	if !ok {
		return Record{}, ErrNotFound
	}
	return r, nil
}

func (c *MemCatalog) BindJob(_ context.Context, id [32]byte, jobID *big.Int) error {
	return c.update(id, func(r *Record) { r.JobID = new(big.Int).Set(jobID) })
}

func (c *MemCatalog) MarkTerminal(_ context.Context, id [32]byte, at time.Time) error {
	return c.update(id, func(r *Record) { r.TerminalAt = at })
}

func (c *MemCatalog) update(id [32]byte, f func(*Record)) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	r, ok := c.recs[id]
	if !ok {
		return ErrNotFound
	}
	f(&r)
	c.recs[id] = r
	return nil
}

func (c *MemCatalog) Expired(_ context.Context, cutoff time.Time, limit int) ([]Record, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []Record
	for _, r := range c.recs {
		if len(out) >= limit {
			break
		}
		terminal := !r.TerminalAt.IsZero() && !r.TerminalAt.After(cutoff)
		orphan := r.JobID == nil && r.TerminalAt.IsZero() && !r.CreatedAt.After(cutoff)
		if terminal || orphan {
			out = append(out, r)
		}
	}
	return out, nil
}

func (c *MemCatalog) Delete(_ context.Context, id [32]byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.recs, id)
	return nil
}

// MemObjectStore is an in-memory ObjectStore (tests).
type MemObjectStore struct {
	mu   sync.Mutex
	objs map[string][]byte
}

func NewMemObjectStore() *MemObjectStore { return &MemObjectStore{objs: map[string][]byte{}} }

func (m *MemObjectStore) Put(_ context.Context, key string, data []byte, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.objs[key] = append([]byte(nil), data...)
	return nil
}

func (m *MemObjectStore) Get(_ context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.objs[key]
	if !ok {
		return nil, ErrNotFound
	}
	return append([]byte(nil), b...), nil
}

func (m *MemObjectStore) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.objs, key)
	return nil
}

// Len reports the number of stored objects.
func (m *MemObjectStore) Len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.objs)
}

// DirStore is the local-disk ObjectStore fallback for nodes without MinIO
// (same idea as ImageService's disk fallback). Files are written 0600 via a
// temp file + rename.
type DirStore struct{ root string }

// NewDirStore creates root (0700) if needed.
func NewDirStore(root string) (*DirStore, error) {
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, fmt.Errorf("embassyblob: dir store: %w", err)
	}
	return &DirStore{root: root}, nil
}

func (d *DirStore) path(key string) (string, error) {
	if key == "" || strings.Contains(key, "..") || strings.ContainsAny(key, `\:`) || strings.HasPrefix(key, "/") {
		return "", fmt.Errorf("embassyblob: invalid object key %q", key)
	}
	return filepath.Join(d.root, filepath.FromSlash(key)), nil
}

func (d *DirStore) Put(_ context.Context, key string, data []byte, _ string) error {
	p, err := d.path(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(p), ".tmp-*")
	if err != nil {
		return err
	}
	_, werr := tmp.Write(data)
	cerr := tmp.Close()
	if werr != nil || cerr != nil {
		_ = os.Remove(tmp.Name())
		return errors.Join(werr, cerr)
	}
	if err := os.Chmod(tmp.Name(), 0o600); err != nil {
		_ = os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), p)
}

func (d *DirStore) Get(_ context.Context, key string) ([]byte, error) {
	p, err := d.path(key)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotFound
	}
	return b, err
}

func (d *DirStore) Delete(_ context.Context, key string) error {
	p, err := d.path(key)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
