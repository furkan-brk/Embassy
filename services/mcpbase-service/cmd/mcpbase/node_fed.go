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
	fcfg := embassyfed.Config{
		DB: n.db, Self: self, PublicEndpoint: strings.TrimRight(strings.TrimSpace(os.Getenv("EMBASSY_PEER_PUBLIC_URL")), "/"),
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
		Notify:      func() { relay.Notify() },
		Feasibility: n.feasibility,
	}
	n.fedReportConfig(&fcfg, client)
	svc := embassyfed.New(fcfg)
	relay = outbox.NewRelay(n.db, map[string]outbox.Handler{embassyfed.TopicPeerSend: embassyfed.OutboxHandler(client, nil)}, embassyfed.OutboxOptions)
	go relay.Run(ctx)

	n.checkpoints = embassydb.NewChainCheckpoints(n.db)
	n.eventBus = chaintq.NewEventBus(0)
	proj := &chaintq.Projector{
		DB:         n.db,
		ChainID:    uint64(cs.chainID),
		Registry:   common.HexToAddress(cs.registry),
		Agreements: agreements,
		Self:       self,
		Bus:        n.eventBus,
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
		DB:      n.db,
		Reader:  agrReader,
		Checker: src,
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
	go func() {
		if err := anchorPort.RecoverPending(ctx); err != nil && ctx.Err() == nil {
			log.Printf("embassy: recover pending chain tasks: %v", err)
		}
	}()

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
	n.fed = svc
	n.peerClient = client
	n.peerServer = embassyfed.NewServer(embassyfed.ServerConfig{DB: n.db, Registry: cs.reader, API: svc, Self: self})
	log.Printf("embassy: federation on — node %s, agreements %s, peer endpoint %q", self.Hex(), agreements.Hex(), svc.PublicEndpoint())
	return nil
}

// feasibility adds node-specific provider warnings (F-FED-06).
func (n *nodeAPI) feasibility(_ context.Context, _ canon.Terms, _ embassyfed.TemplateDef) []string {
	if n.gate == nil {
		return []string{"no MCP upstream is configured on this node"}
	}
	if len(n.gate.AgentTools()) == 0 {
		return []string{"no MCP tool is enabled for agents on this node"}
	}
	return nil
}

// peerHandler is the :9443 edge handler: the signed peer API, or 404.
func (n *nodeAPI) peerHandler() http.Handler {
	if n.peerServer == nil {
		return http.NotFoundHandler()
	}
	return n.peerServer
}
