// Starts federation: the peer API, the chain listener and the agreement
// service.

package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/agenttale/mcpbase-service/gateway"
	"github.com/agenttale/mcpbase-service/toolgate"
	"github.com/agenttale/shared/pkg/canon"
	chainpkg "github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/chaintq"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyfed"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/agenttale/shared/pkg/models"
	"github.com/agenttale/shared/pkg/outbox"
	"github.com/ethereum/go-ethereum/common"
)

// Federation on the node (EPIC 5, F-FED-01..10):
//
//	EMBASSY_DB_DSN               required (agreements, peers, outbox live in Postgres)
//	MONAD_RPC_URL, EMBASSY_REGISTRY_ADDRESS, EMBASSY_AGREEMENTS_ADDRESS, MONAD_CHAIN_ID
//	EMBASSY_PEER_PUBLIC_URL      this node's peer base URL that peers call back on
//	                             (e.g. https://node-a.example:9443)
//	EMBASSY_PEER_CA_FILE         extra CA bundle for peer TLS (dev CA); optional
//	EMBASSY_LISTENER_START_BLOCK first block of the agreements contract (default 0)
//	EMBASSY_RECONCILE_EVERY      finalized → agreement status pass (default 15s)
//
// The peer API answers only after node setup (the node address comes from
// the keyring); outbound messages are signed by the vault and wait in the
// outbox while it is locked.

func (n *nodeAPI) federationConfigured() (*chainSetup, common.Address, error) {
	cs, err := chainSetupFromEnv()
	if err != nil || cs == nil {
		return nil, common.Address{}, err
	}
	a := strings.TrimSpace(os.Getenv("EMBASSY_AGREEMENTS_ADDRESS"))
	if !common.IsHexAddress(a) {
		return nil, common.Address{}, nil
	}
	return cs, common.HexToAddress(a), nil
}

func peerHTTPClient() (*http.Client, error) {
	cfg := &tls.Config{MinVersion: tls.VersionTLS12}
	if f := strings.TrimSpace(os.Getenv("EMBASSY_PEER_CA_FILE")); f != "" {
		pem, err := os.ReadFile(f)
		if err != nil {
			return nil, fmt.Errorf("EMBASSY_PEER_CA_FILE: %w", err)
		}
		pool, err := x509.SystemCertPool()
		if err != nil || pool == nil {
			pool = x509.NewCertPool()
		}
		if !pool.AppendCertsFromPEM(pem) {
			return nil, errors.New("EMBASSY_PEER_CA_FILE holds no certificate")
		}
		cfg.RootCAs = pool
	}
	return &http.Client{Timeout: 15 * time.Second, Transport: &http.Transport{TLSClientConfig: cfg}}, nil
}

// nodeListenerName is the checkpoint row of the node's finalized listener.
const nodeListenerName = "embassy-node-chain"

// vaultSign signs with the node wallet while the vault is open.
func (n *nodeAPI) vaultSign(d [32]byte) ([]byte, error) {
	v := n.wizard.Vault()
	if v == nil || !v.Unlocked() {
		return nil, errors.New("keyring vault is locked")
	}
	return v.SignTransaction(d)
}

// startFederation wires the peer server, outbox relay, finalized listener
// and reconcile loop. Without a database or chain it stays off (logged).
func (n *nodeAPI) startFederation(ctx context.Context) error {
	if n.db == nil {
		log.Printf("embassy: federation off — needs EMBASSY_DB_DSN")
		return nil
	}
	cs, agreements, err := n.federationConfigured()
	if err != nil {
		return err
	}
	if cs == nil || agreements == (common.Address{}) {
		log.Printf("embassy: federation off — needs MONAD_RPC_URL, EMBASSY_REGISTRY_ADDRESS and EMBASSY_AGREEMENTS_ADDRESS")
		return nil
	}
	op := n.wizard.Status().OperatorAddr
	if !common.IsHexAddress(op) {
		log.Printf("embassy: federation off until node setup has created the keys (POST /setup/keys), then restart")
		return nil
	}
	self := common.HexToAddress(op)
	if err := n.db.AutoMigrate(&models.OutboxEvent{}, &models.ChainCheckpoint{}, &models.ChainEventSeen{}); err != nil {
		return fmt.Errorf("federation tables: %w", err)
	}
	hc, err := peerHTTPClient()
	if err != nil {
		return err
	}
	client := &embassyfed.Client{Self: self, Sign: n.vaultSign, HTTP: hc}
	var relay *outbox.Relay
	policy, err := embassyfed.NewNetworkPolicy(strings.TrimSpace(os.Getenv("EMBASSY_NETWORK_PUBLIC_KEY")), strings.TrimSpace(os.Getenv("EMBASSY_NETWORK_CATALOG")),
		fmt.Sprintf("%d/%s", cs.chainID, strings.ToLower(cs.registry)), strings.TrimSpace(os.Getenv("EMBASSY_WORKSPACE_REF")))
	if err != nil {
		return err
	}
	fcfg := embassyfed.Config{
		Network: policy,
		DB:      n.db, Self: self, PublicEndpoint: strings.TrimRight(strings.TrimSpace(os.Getenv("EMBASSY_PEER_PUBLIC_URL")), "/"),
		Registry: cs.reader,
		Chain: func() (embassyfed.ChainAgreements, error) {
			c, _, err := n.agreementsClient()
			if c == nil && err == nil {
				err = embassyfed.ErrNoChain
			}
			return c, err
		},
		Audit: func(ctx context.Context, ev, actor string, refs map[string]string) {
			n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: ev, Actor: actor, PayloadRefs: refs})
		},
		Notify: func() {
			if relay != nil {
				relay.Notify()
			}
		},
		Feasibility: n.feasibility,
	}
	n.fedReportConfig(&fcfg, client)
	svc := embassyfed.New(fcfg)
	relayHandlers := map[string]outbox.Handler{embassyfed.TopicPeerSend: embassyfed.OutboxHandler(client, svc.OnAck)}

	n.checkpoints = embassydb.NewChainCheckpoints(n.db)
	n.eventBus = chaintq.NewEventBus(0)
	proj := &chaintq.Projector{
		DB:         n.db,
		ChainID:    uint64(cs.chainID),
		Registry:   common.HexToAddress(cs.registry),
		Agreements: agreements,
		Self:       self,
		Bus:        n.eventBus,
		OnGovernance: func(ctx context.Context, name, txHash string) {
			event := gateway.AuditEventOfficerSet
			if name == "NodeFrozen" {
				event = gateway.AuditEventNodeFrozen
			}
			n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: event, Actor: "registry", PayloadRefs: map[string]string{"tx_hash": txHash}})
		},
		OnRoles: func() {
			if n.roleCache != nil {
				n.roleCache.Invalidate()
			}
		},
	}
	src, err := chainpkg.NewRPCLogSource(cs.rpcURL)
	if err != nil {
		return fmt.Errorf("log source: %w", err)
	}
	agrReader, err := chainpkg.NewEmbassyAgreementsReader(cs.rpcURL, agreements.Hex())
	if err != nil {
		return fmt.Errorf("agreements reader: %w", err)
	}
	anchorPort, err := chaintq.NewAnchorPort(chaintq.AnchorPortConfig{
		DB:       n.db,
		Reader:   agrReader,
		Checker:  src,
		Rotation: func() (chaintq.RotationWriter, error) { return (&dashboardNodePort{node: n}).registryClient() },
		Direct: func() (*chainpkg.EmbassyAgreementsClient, error) {
			c, _, err := n.agreementsClient()
			return c, err
		},
	})
	if err != nil {
		return fmt.Errorf("anchor port: %w", err)
	}
	n.anchorSvc = anchorPort
	// F-CHN-05: report anchors, receipts, disputes and agreement decisions go
	// through the single-signer task queue instead of the chain client.
	svc.SetAnchor(anchorPort)

	n.fed, n.peerClient = svc, client
	if err := n.startJobs(ctx, cs, self, anchorPort, src, relayHandlers); err != nil {
		return err
	}
	// The relay starts once every topic handler is known.
	opts := embassyfed.OutboxOptions
	opts.OnOutcome = func(topic string, id uint, state string) {
		if topic != embassyfed.TopicPeerSend {
			return
		}
		event := gateway.AuditEventDeliveryAttempt
		switch state {
		case models.OutboxStateDelivered:
			event = "PEER_MESSAGE_DELIVERED"
		case models.OutboxStateDead:
			event = gateway.AuditEventDeliveryDead
		}
		n.audit.RecordAudit(context.WithoutCancel(ctx), gateway.AuditEvent{EventType: event, Actor: "peer-outbox",
			PayloadRefs: map[string]string{"envelope_id": "peer:" + fmt.Sprint(id), "status": state}})
	}
	relay = outbox.NewRelay(n.db, relayHandlers, opts)
	go relay.Run(ctx)

	start, _ := strconv.ParseUint(strings.TrimSpace(os.Getenv("EMBASSY_LISTENER_START_BLOCK")), 10, 64)
	lis, err := chaintq.NewListener(n.db, src, chaintq.ListenerConfig{
		Name:        nodeListenerName,
		Addresses:   proj.Addresses(),
		Topics:      proj.Topics(),
		StartBlock:  start,
		Handler:     proj.Handle,
		PollEvery:   2 * time.Second,
		ChainID:     uint64(cs.chainID),
		Checkpoints: n.checkpoints,
	})
	if err != nil {
		return fmt.Errorf("chain listener: %w", err)
	}
	go func() {
		if err := lis.Run(ctx); err != nil && ctx.Err() == nil {
			log.Printf("embassy: chain listener stopped: %v", err)
		}
	}()
	every := 15 * time.Second
	if d, err := time.ParseDuration(strings.TrimSpace(os.Getenv("EMBASSY_RECONCILE_EVERY"))); err == nil && d >= time.Second {
		every = d
	}
	evCh, cancelEv := n.eventBus.Subscribe(ctx, embassyports.EventFilter{
		Events: []string{
			"AgreementProposed", "AgreementAccepted", "AgreementRejected",
			"AgreementCancelled", "AgreementFulfilled",
			"ReportAnchored", "ReceiptConfirmed", "ReportDisputed",
		},
	})
	wake := make(chan struct{}, 1)
	go func() {
		for range evCh {
			select {
			case wake <- struct{}{}:
			default:
			}
		}
	}()
	go func() {
		defer cancelEv()
		defer anchorPort.Close()
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			if err := svc.SettlePending(ctx); err != nil {
				log.Printf("embassy: receipt/dispute settle: %v", err)
			}
			if err := svc.Reconcile(ctx); err != nil {
				log.Printf("embassy: agreement reconcile: %v", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-wake:
			case <-t.C:
			}
		}
	}()
	go runInboxSweeper(ctx, svc, inboundTTLFromEnv(), time.Hour)
	go n.recoverRotations(ctx, anchorPort, self)
	n.fed = svc
	n.peerClient = client
	n.peerServer = embassyfed.NewServer(embassyfed.ServerConfig{DB: n.db, Registry: cs.reader, API: svc, Self: self,
		LinkCatalog: n.linkCatalog, ScopeDocument: n.scopeDocument, ScopeList: scopeList(n.db),
		OnAuthFailure: func(ctx context.Context, actor, code, reason string, blockedUntil time.Time) {
			ev := gateway.AuditEventLoginFailed
			refs := map[string]string{"surface": "peer", "code": code, "reason": reason}
			if !blockedUntil.IsZero() {
				ev = gateway.AuditEventLoginDenied
				refs["blocked_until"] = blockedUntil.UTC().Format(time.RFC3339)
			}
			n.audit.RecordAudit(ctx, gateway.AuditEvent{EventType: ev, Actor: actor, PayloadRefs: refs})
		}})
	log.Printf("embassy: federation on — node %s, agreements %s, peer endpoint %q", self.Hex(), agreements.Hex(), svc.PublicEndpoint())
	return nil
}

// feasibility adds node-specific provider warnings (F-FED-06): every tool
// the terms require must exist in the catalogue, be enabled for agents and
// not be Confidential; without a list, at least one agent tool must exist.
func (n *nodeAPI) feasibility(_ context.Context, t canon.Terms, _ embassyfed.TemplateDef) []string {
	if n.gate == nil {
		return []string{"no MCP upstream is configured on this node"}
	}
	return toolFeasibility(n.gate.Catalog, requiredTools(t))
}

// requiredTools reads conditions.requiredTools from hashed terms.
func requiredTools(t canon.Terms) []string {
	raw, ok := t.Conditions["requiredTools"].([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		if s, ok := v.(string); ok && strings.TrimSpace(s) != "" {
			out = append(out, strings.TrimSpace(s))
		}
	}
	return out
}

// toolFeasibility checks required tools against the catalogue; each
// problem is one "tool <name>: <reason>" line for the Officer.
func toolFeasibility(cat *toolgate.Catalog, required []string) []string {
	if cat == nil {
		return []string{"no MCP tool catalogue on this node"}
	}
	if len(required) == 0 {
		enabled := true
		for _, e := range cat.Entries("", &enabled) {
			if e.DataClass != toolgate.ClassConfidential {
				return nil
			}
		}
		return []string{"no MCP tool is enabled for agents on this node"}
	}
	var out []string
	for _, name := range required {
		e, ok := cat.Get(name)
		switch {
		case !ok:
			out = append(out, "tool "+name+": not in this node's catalogue")
		case e.DataClass == toolgate.ClassConfidential:
			out = append(out, "tool "+name+": Confidential, never available to agents")
		case !e.AgentEnabled:
			out = append(out, "tool "+name+": not enabled for agents")
		}
	}
	return out
}

// peerHandler is the :9443 edge handler: the signed peer API, or 404.
func (n *nodeAPI) peerHandler() http.Handler {
	if n.peerServer == nil {
		return http.NotFoundHandler()
	}
	return n.peerServer
}
