// Starts cross-organisation jobs on the node: keys from the vault, tools
// through toolgate.

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/embassy-service/embassyjobs"
	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/mcpbase-service/toolgate"
	chainpkg "github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/eip712"
	"github.com/agenttale/shared/pkg/embassyblob"
	"github.com/agenttale/shared/pkg/embassycrypto"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/netguard"
	"github.com/agenttale/shared/pkg/outbox"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"gorm.io/gorm"
)

// Tool links and remote jobs on the node (F-FED-12..16, ADR-K19). The rules
// are the platform's (embassyjobs: LinksService, Activities, scope and
// policy); the node runs them without Temporal:
//
//   - link and job writes are tasks on the node's single-signer queue
//     (chaintq.AnchorPort.SubmitLinkOrJob), signed by the vault;
//   - a second chain listener records this node's EmbassyJobs events (job
//     index + link mirror), as the platform's chain worker does;
//   - embassyjobs.NodeEngine advances open jobs from those rows;
//   - received payloads and results are served from :8098 (embassyblob).
//
// Off unless EMBASSY_JOBS_ADDRESS and EMBASSY_KEY_ENCRYPTION_KEY are set
// (the KEK seals call/result content at rest in the job rows).

const nodeJobsListenerName = "embassy-node-jobs"

type nodeJobs struct {
	preflight func(context.Context, uint64) error
	decisions *embassyjobs.OfficerDecisions
	links     *embassyjobs.LinksService
	jobs      *embassyjobs.JobsService
	engine    *embassyjobs.NodeEngine
	blobs     http.Handler
	wake      chan struct{}
	peer      func(ctx context.Context, wallet string) (endpoint string, err error)
	node      *nodeAPI
	fetch     func(ctx context.Context, endpoint string, from, to common.Address, hash string) ([]string, error)
}

func (j *nodeJobs) kick() {
	select {
	case j.wake <- struct{}{}:
	default:
	}
}

// vaultJobKeys opens job envelopes with the vault's X25519 key (ECDH only,
// ADR-K18), including unexpired retained versions.
type vaultJobKeys struct {
	n    *nodeAPI
	self common.Address
	reg  interface {
		Node(ctx context.Context, node common.Address) (chainpkg.EmbassyNode, error)
	}
}

func (k vaultJobKeys) Usable(v uint32) error {
	rec, err := k.reg.Node(context.Background(), k.self)
	if err != nil {
		return err
	}
	vault := k.n.wizard.Vault()
	if vault == nil {
		return errVaultLocked
	}
	pub, err := vault.Envelope(v, nil)
	if err != nil || v > rec.KeyVersion || v == rec.KeyVersion && !bytes.Equal(rec.EncPubKey[:], pub) {
		return fmt.Errorf("key version %d is not this node's usable key (current %d)", v, rec.KeyVersion)
	}
	return nil
}

func (k vaultJobKeys) Open(env []byte, aad embassycrypto.AAD) ([]byte, error) {
	v := k.n.wizard.Vault()
	if v == nil || !v.Unlocked() {
		return nil, errVaultLocked
	}
	b, err := v.Envelope(aad.KeyVersion(), nil)
	if err != nil || len(b) != 32 {
		return nil, errors.New("no envelope key in the vault")
	}
	var pub embassycrypto.PublicKey
	copy(pub[:], b)
	return embassycrypto.OpenECDH(env, func(peer embassycrypto.PublicKey) ([]byte, error) { return v.Envelope(aad.KeyVersion(), peer[:]) }, pub, aad)
}

// vaultBlobSigner signs BlobFetch digests with the node wallet.
type vaultBlobSigner struct {
	n    *nodeAPI
	self common.Address
}

func (s vaultBlobSigner) Address() common.Address { return s.self }
func (s vaultBlobSigner) SignDigest(_ context.Context, d [32]byte) ([]byte, error) {
	return s.n.vaultSign(d)
}

// gateRunner runs an inbound job's tool on this node's MCP catalogue. The
// job names it "<service>/<tool>"; only agent-enabled, non-Confidential
// tools run (the catalogue's own rule).
type gateRunner struct{ gate *toolgate.Gate }

// RunTool runs a job's tool through the tool gate.
func (r gateRunner) RunTool(ctx context.Context, slug, tool string, args map[string]any) ([]byte, bool, error) {
	if r.gate == nil {
		return nil, false, errors.New("no MCP upstream on this node")
	}
	e, ok := r.gate.Catalog.Get(tool)
	if !ok || (slug != "" && e.Service != slug) {
		return nil, false, fmt.Errorf("tool %s/%s is not in this node's catalogue", slug, tool)
	}
	res, err := r.gate.Execute(ctx, tool, args)
	if err != nil {
		return nil, false, err
	}
	return res.Body, !res.IsError(), nil
}

type nodeReads struct {
	reg interface {
		Node(ctx context.Context, node common.Address) (chainpkg.EmbassyNode, error)
	}
	jobs *chainpkg.EmbassyJobsClient
}

func (r nodeReads) Node(ctx context.Context, n common.Address) (chainpkg.EmbassyNode, error) {
	return r.reg.Node(ctx, n)
}
func (r nodeReads) Link(ctx context.Context, from, to common.Address) (chainpkg.EmbassyLink, error) {
	return r.jobs.Link(ctx, from, to)
}
func (r nodeReads) RevokedAtVersion(ctx context.Context, from, to common.Address) (uint32, error) {
	return r.jobs.RevokedAtVersion(ctx, from, to)
}

func envDuration(name string, def time.Duration) time.Duration {
	if d, err := time.ParseDuration(strings.TrimSpace(os.Getenv(name))); err == nil && d > 0 {
		return d
	}
	return def
}

// startJobs wires links and jobs; called from startFederation once the
// chain, the queue and the federation service exist.
func (n *nodeAPI) startJobs(ctx context.Context, cs *chainSetup, self common.Address, anchor *chaintq.AnchorPort,
	src chainpkg.LogSource, relayHandlers map[string]outbox.Handler) error {
	jobsAddr := strings.TrimSpace(os.Getenv("EMBASSY_JOBS_ADDRESS"))
	kek := strings.TrimSpace(os.Getenv("EMBASSY_KEY_ENCRYPTION_KEY"))
	if jobsAddr == "" || kek == "" {
		log.Printf("embassy: tool links and remote jobs off — need EMBASSY_JOBS_ADDRESS and EMBASSY_KEY_ENCRYPTION_KEY")
		return nil
	}
	if !common.IsHexAddress(jobsAddr) {
		return fmt.Errorf("EMBASSY_JOBS_ADDRESS %q is not an address", jobsAddr)
	}
	jobsClient, err := chainpkg.NewEmbassyJobsClientWithSigner(cs.rpcURL, jobsAddr, self, n.vaultSign, cs.chainID)
	if err != nil {
		return fmt.Errorf("jobs client: %w", err)
	}
	anchor.SetJobs(func() (*chainpkg.EmbassyJobsClient, error) { return jobsClient, nil })

	dir := strings.TrimSpace(os.Getenv("EMBASSY_BLOB_DIR"))
	if dir == "" {
		dir = filepath.Join(n.stateDir, "blobs")
	}
	obj, err := embassyblob.NewDirStore(dir)
	if err != nil {
		return fmt.Errorf("blob dir: %w", err)
	}
	ttl := envDuration("EMBASSY_JOB_RETENTION", 7*24*time.Hour) // FR-F6
	store, err := embassyblob.New(obj, &embassyjobs.DBCatalog{DB: n.db}, embassyblob.Options{TTL: ttl})
	if err != nil {
		return fmt.Errorf("blob store: %w", err)
	}
	// The platform also uses this schema. Convert legacy rules only on node startup.
	if err := n.db.WithContext(ctx).Exec("UPDATE embassy_tool_policies SET mode = 'approve' WHERE mode = 'auto'").Error; err != nil {
		return err
	}
	contract := common.HexToAddress(jobsAddr)
	chainID := big.NewInt(cs.chainID)
	var cidrs []string
	if v := strings.TrimSpace(os.Getenv("EMBASSY_BLOB_ALLOW_CIDRS")); v != "" {
		cidrs = strings.Split(v, ",")
	}
	hc, err := peerHTTPClient()
	if err != nil {
		return err
	}
	var runner embassyjobs.LocalToolRunner = gateRunner{gate: n.gate}
	acts := &embassyjobs.Activities{DB: n.db, Blobs: store, KEK: kek, Self: self, ChainID: chainID, JobsContract: contract,
		Guard: netguard.New(cidrs), HTTPClient: hc, InboundTTL: ttl,
		Scopes: &embassyjobs.DBScopeProvider{DB: n.db}, Policy: &embassyjobs.DBPolicy{DB: n.db}, Limiter: &embassyjobs.DBLimiter{DB: n.db, RPM: jobLimit("EMBASSY_LINK_RPM", 30), MaxOpenPerPeer: jobLimit("EMBASSY_MAX_OPEN_PER_PEER", 8), MaxOpenTotal: jobLimit("EMBASSY_MAX_OPEN_INBOUND", 64), BytesPerHour: int64(jobLimit("EMBASSY_PEER_BYTES_PER_HOUR", 256<<20))},
		Runner: runner, Keys: vaultJobKeys{n: n, self: self, reg: cs.reader},
		Settings: embassyjobs.Settings{Self: self.Hex(), OpenTimeout: envDuration("EMBASSY_JOB_OPEN_TIMEOUT", 30*time.Minute),
			JobTimeout: envDuration("EMBASSY_JOB_TIMEOUT", 2*time.Hour), ApprovalTimeout: envDuration("EMBASSY_JOB_APPROVAL_TIMEOUT", 24*time.Hour)}}
	j := &nodeJobs{preflight: func(ctx context.Context, limit uint64) error {
		return (&dashboardNodePort{node: n}).checkGas(ctx, self, limit)
	}, wake: make(chan struct{}, 1), decisions: &embassyjobs.OfficerDecisions{
		Registry: cs.reader, Recipient: self, Domain: eip712.BlobDomain(chainID, contract)}}
	j.engine = &embassyjobs.NodeEngine{A: acts, Preflight: j.preflight, Chain: anchor, JobState: jobsClient.Job, OnChange: func(ctx context.Context, id uint) {
		n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: "JOB_STATUS_CHANGED", PayloadRefs: jobRefs(ctx, n.db, id)})
	}, Reads: nodeReads{reg: cs.reader, jobs: jobsClient},
		Signer: vaultBlobSigner{n: n, self: self}}
	j.links = &embassyjobs.LinksService{DB: n.db, Self: self, Chain: &embassyjobs.NodeLinkChain{Queue: anchor}}
	j.jobs = &embassyjobs.JobsService{DB: n.db, KEK: kek, Self: self, Notify: j.kick}
	j.blobs, err = embassyblob.NewHandler(embassyblob.HandlerConfig{Store: store, Jobs: &embassyjobs.DBJobLookup{DB: n.db, Self: self},
		Domain: embassyblob.Domain{ChainID: chainID, Jobs: contract}, Self: self})
	if err != nil {
		return fmt.Errorf("blob handler: %w", err)
	}
	j.peer = func(ctx context.Context, wallet string) (string, error) {
		p, err := n.fed.Peer(ctx, wallet)
		if err != nil {
			return "", err
		}
		return p.Endpoint, nil
	}
	j.node = n
	j.fetch = n.peerClient.FetchScope
	// The outbox event Submit writes is the platform's Temporal start; on the
	// node it only wakes the engine.
	relayHandlers[embassyjobs.TopicJobSubmit] = func(context.Context, outbox.Event) error { j.kick(); return nil }

	onLink := chaintq.RecordLinkEventsWithNotify(n.db, self, func(ctx context.Context, kind, hash string) {
		event := "LINK_" + strings.ToUpper(kind)
		if kind == "grant" {
			event = gateway.AuditEventLinkGrantSet
		}
		n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: event, Actor: "chain", PayloadRefs: map[string]string{"tx_hash": hash}})
	})
	d := &chaintq.Dispatcher{Self: self, Record: chaintq.RecordJobEvents(n.db), OnLink: onLink}
	start, _ := strconv.ParseUint(strings.TrimSpace(os.Getenv("EMBASSY_LISTENER_START_BLOCK")), 10, 64)
	lis, err := chaintq.NewListener(n.db, src, chaintq.ListenerConfig{Name: nodeJobsListenerName, Addresses: []common.Address{contract},
		Topics: jobTopics(), StartBlock: start, PollEvery: 2 * time.Second,
		Handler: func(ctx context.Context, l types.Log) error {
			err := d.Handle(ctx, l)
			j.kick()
			return err
		}})
	if err != nil {
		return fmt.Errorf("jobs listener: %w", err)
	}
	go func() {
		if err := lis.Run(ctx); err != nil && ctx.Err() == nil {
			log.Printf("embassy: jobs listener stopped: %v", err)
		}
	}()
	go func() {
		t := time.NewTicker(envDuration("EMBASSY_JOB_STEP_EVERY", 5*time.Second))
		defer t.Stop()
		sweep := time.NewTicker(time.Hour)
		defer sweep.Stop()
		for {
			if err := j.engine.Step(ctx); err != nil && ctx.Err() == nil {
				log.Printf("embassy: job engine: %v", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-j.wake:
			case <-t.C:
			case <-sweep.C:
				n.sweepJobs(ctx, store)
			}
		}
	}()
	n.jobs = j
	log.Printf("embassy: tool links and remote jobs on — contract %s, blobs %s, retention %s", contract.Hex(), dir, ttl)
	return nil
}

// sweepJobs is FR-F6 / UC-23: blobs of terminal jobs and decrypted content
// past retention are deleted; only hashes stay (BLOB_EXPIRED).
func (n *nodeAPI) sweepJobs(ctx context.Context, store *embassyblob.Store) {
	sw := &embassyjobs.Sweeper{DB: n.db, Blobs: store}
	res, err := sw.Sweep(ctx, time.Now())
	if err != nil {
		log.Printf("embassy: job retention sweep: %v", err)
		return
	}
	if res.Blobs > 0 || res.Shredded > 0 {
		n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: "BLOB_EXPIRED", Actor: "system",
			PayloadRefs: map[string]string{"blobs": strconv.Itoa(res.Blobs), "contents": strconv.FormatInt(res.Shredded, 10)}})
	}
}

func jobTopics() []common.Hash {
	return append([]common.Hash{chainpkg.TopicJobCreated, chainpkg.TopicJobAccepted, chainpkg.TopicJobRejected,
		chainpkg.TopicJobCancelled, chainpkg.TopicJobCompleted}, chaintq.LinkTopics()...)
}

// jobScope is the job-context IToolScopeVerifier once jobs are on (nil
// before): the link's effective scope at the job's link version.
func (n *nodeAPI) jobScope() embassyports.IToolScopeVerifier {
	if n.jobs == nil {
		return nil
	}
	return &embassyjobs.ScopeVerifier{DB: n.db, Scopes: n.jobs.engine.A.Scopes, Self: n.jobs.links.Self}
}

// blobHandler is the :8098 edge handler: this node's blobs, or 404.
func (n *nodeAPI) blobHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if n.jobs == nil || n.jobs.blobs == nil {
			http.NotFound(w, r)
			return
		}
		n.jobs.blobs.ServeHTTP(w, r)
	})
}

// scopeList serves GET /peer/v1/links/…/scope from embassy_scope_lists.
func scopeList(db *gorm.DB) func(ctx context.Context, from, to, hash string) ([]string, bool, error) {
	return func(ctx context.Context, from, to, hash string) ([]string, bool, error) {
		var row models.EmbassyScopeList
		res := db.WithContext(ctx).Where("from_node = ? AND to_node = ? AND scope_hash IN ?", from, to,
			[]string{hash, "0x" + hash}).Limit(1).Find(&row)
		if res.Error != nil || res.RowsAffected == 0 {
			return nil, false, res.Error
		}
		var tools []string
		if err := json.Unmarshal([]byte(row.ToolsJSON), &tools); err != nil {
			return nil, false, err
		}
		return tools, true, nil
	}
}

func (n *nodeAPI) linkCatalog(ctx context.Context, caller common.Address) ([]string, bool) {
	if n.jobs == nil {
		return nil, false
	}
	peer, err := n.fed.Peer(ctx, caller.Hex())
	if err != nil || peer.TrustState != "trusted" {
		return nil, false
	}
	return n.shareable(), true
}
func (n *nodeAPI) shareable() []string {
	tools := []string{}
	if n.gate != nil && n.gate.Catalog != nil {
		for _, e := range n.gate.Catalog.Entries("", nil) {
			if n.gate.Catalog.AgentAllowed(e.Name) {
				tools = append(tools, e.Service+"/"+e.Name)
			}
		}
	}
	return tools
}
func (n *nodeAPI) scopeDocument(ctx context.Context, from, to, hash string) json.RawMessage {
	var r models.EmbassyScopeList
	if n.db.WithContext(ctx).Where("from_node = ? AND to_node = ? AND scope_hash = ?", from, to, hash).Take(&r).Error != nil {
		return nil
	}
	if _, terms, err := embassyjobs.DecodeScope(r.ToolsJSON, hash); err != nil || terms == nil {
		return nil
	}
	return json.RawMessage(r.ToolsJSON)
}

func jobLimit(name string, fallback int) int {
	n, err := strconv.Atoi(os.Getenv(name))
	if err != nil || n < 0 {
		return fallback
	}
	return n
}

// jobRefs identifies a changed job by row, direction and state. A failed read
// still reports the change.
func jobRefs(ctx context.Context, db *gorm.DB, id uint) map[string]string {
	refs := map[string]string{"row_id": fmt.Sprint(id)}
	var row models.EmbassyJob
	if err := db.WithContext(ctx).Select("direction", "state").First(&row, id).Error; err == nil {
		refs["direction"], refs["status"] = row.Direction, row.State
	}
	return refs
}
