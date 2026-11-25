package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/agenttale/mcpbase-service/embassy"
	"github.com/agenttale/mcpbase-service/gateway"
	chainpkg "github.com/agenttale/shared/pkg/chain"
	"github.com/agenttale/shared/pkg/embassydb"
	"github.com/agenttale/shared/pkg/embassyports"
	"github.com/ethereum/go-ethereum/common"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Node audit log (F-STO-06..09, F-GW-05, F-GW-09):
//
//	EMBASSY_DB_DSN               Postgres DSN (ADR-K13). Set: every audit event
//	                             goes to the hash-chained log in embassydb
//	                             (dashboard, SSE replay, embassyctl verify/export).
//	                             Empty: in-memory recorder, refused in production.
//	EMBASSY_AGREEMENTS_ADDRESS   with MONAD_RPC_URL: the audit head is anchored
//	                             on EmbassyAgreements (every 100 entries / 24 h,
//	                             signed by the vault wallet) and verify compares
//	                             the newest anchor with lastAuditHead (finalized).
//	EMBASSY_AUDIT_ANCHOR_EVERY   entries between anchors (default 100)

// anchorTick is how often the anchorer checks whether an anchor is due.
var anchorTick = time.Minute

// openAuditLog connects the persistent audit log; nil when not configured.
func (n *nodeAPI) openAuditLog(ctx context.Context) error {
	dsn := strings.TrimSpace(os.Getenv("EMBASSY_DB_DSN"))
	if dsn == "" {
		if productionEnv() {
			return errors.New("EMBASSY_DB_DSN is required in production: the audit trail must be persistent and hash-chained (F-STO-06)")
		}
		log.Printf("embassy: EMBASSY_DB_DSN is empty — audit events stay in memory (dev only; no verify/export)")
		return nil
	}
	// An empty chain is normal: not-found is not a warning.
	quiet := logger.New(log.Default(), logger.Config{SlowThreshold: time.Second, LogLevel: logger.Warn, IgnoreRecordNotFoundError: true})
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: quiet})
	if err != nil {
		return fmt.Errorf("audit database: %w", err)
	}
	return n.useAuditDB(ctx, db)
}

// useAuditDB migrates db and switches the node's recorder to the chained log.
func (n *nodeAPI) useAuditDB(ctx context.Context, db *gorm.DB) error {
	if _, err := embassydb.Migrate(ctx, db); err != nil {
		return fmt.Errorf("audit database: %w", err)
	}
	n.auditLog = embassydb.NewAuditLog(db)
	n.audit.UseBackend(n.auditLog)
	head, hash, err := n.auditLog.Head(ctx)
	if err != nil {
		return err
	}
	log.Printf("embassy: audit log is hash-chained in the database (head %d, %.12s…)", head, hash)
	return nil
}

// agreementsClient builds the vault-signed EmbassyAgreements client; nil
// when the chain is not configured. The vault must be unlocked when used.
func (n *nodeAPI) agreementsClient() (*chainpkg.EmbassyAgreementsClient, common.Address, error) {
	addr := strings.TrimSpace(os.Getenv("EMBASSY_AGREEMENTS_ADDRESS"))
	cs, err := chainSetupFromEnv()
	if err != nil || cs == nil || addr == "" || n.wizard == nil {
		return nil, common.Address{}, err
	}
	v := n.wizard.Vault()
	if v == nil || !v.Unlocked() {
		return nil, common.Address{}, errors.New("keyring vault is locked")
	}
	a, err := v.Address()
	if err != nil {
		return nil, common.Address{}, err
	}
	node := common.HexToAddress(a)
	c, err := chainpkg.NewEmbassyAgreementsClientWithSigner(cs.rpcURL, addr, node, v.SignTransaction, cs.chainID)
	return c, node, err
}

func chainAuditConfigured() bool {
	cs, err := chainSetupFromEnv()
	return err == nil && cs != nil && strings.TrimSpace(os.Getenv("EMBASSY_AGREEMENTS_ADDRESS")) != ""
}

// startAnchoring runs the audit head anchorer (F-STO-08) when the log and
// the chain are configured. While the vault is locked the tick fails and is
// retried; nothing is anchored without the node's own signature.
func (n *nodeAPI) startAnchoring(ctx context.Context) {
	if n.auditLog == nil || !chainAuditConfigured() {
		return
	}
	every := int64(embassydb.DefaultAnchorEvery)
	if v := strings.TrimSpace(os.Getenv("EMBASSY_AUDIT_ANCHOR_EVERY")); v != "" {
		var e int64
		if _, err := fmt.Sscan(v, &e); err == nil && e > 0 {
			every = e
		}
	}
	an := &embassydb.AuditAnchorer{Log: n.auditLog, Every: every,
		Anchor: func(ctx context.Context, idx uint64, head [32]byte) (string, error) {
			c, _, err := n.agreementsClient()
			if err != nil {
				return "", err
			}
			if c == nil {
				return "", errors.New("chain not configured")
			}
			return c.AnchorAuditHead(ctx, idx, head)
		}}
	go an.Run(ctx, anchorTick)
	log.Printf("embassy: audit head anchoring every %d entries / %s", every, embassydb.DefaultAnchorMaxAge)
}

// nodeIntegrity binds verify / chain check / signed export to the node.
type nodeIntegrity struct{ n *nodeAPI }

var _ gateway.AuditIntegrity = nodeIntegrity{}

func (i nodeIntegrity) Verify(ctx context.Context, from, to int64) (embassyports.AuditVerifyResult, error) {
	return i.n.auditLog.Verify(ctx, from, to)
}

func (i nodeIntegrity) ChainCheck(ctx context.Context) (any, bool, bool, error) {
	if !chainAuditConfigured() {
		return nil, false, false, nil
	}
	chk, err := i.n.auditLog.VerifyAgainstChain(ctx, func(ctx context.Context) ([32]byte, error) {
		c, node, err := i.n.agreementsClient()
		if err != nil {
			return [32]byte{}, err
		}
		h, _, err := c.LastAuditHeadFinalized(ctx, node)
		return h, err
	})
	if err != nil {
		return nil, false, true, err
	}
	return chk, chk.Match, true, nil
}

func (i nodeIntegrity) ExportSigned(ctx context.Context, q embassyports.AuditQuery, format string) (any, error) {
	if i.n.wizard == nil || i.n.wizard.Vault() == nil || !i.n.wizard.Vault().Unlocked() {
		return nil, gateway.NewCatalogError(gateway.ErrCodeVaultLocked, "signed export needs the unlocked vault")
	}
	return i.n.auditLog.ExportSigned(ctx, q, format, i.n.wizard.Vault())
}

// integrity returns the node's AuditIntegrity (nil without a persistent log).
func (n *nodeAPI) integrity() gateway.AuditIntegrity {
	if n.auditLog == nil {
		return nil
	}
	return nodeIntegrity{n: n}
}

// wireAdminAudit points the admin MCP audit tools (embassyctl audit
// verify/export, F-GW-09) at the real log on every listener, also when the
// dashboard edge is off.
func (n *nodeAPI) wireAdminAudit(admin *embassy.AdminHandler) {
	if admin == nil {
		return
	}
	ports := gateway.NewEmbassyPorts(gateway.EmbassyPortsConfig{Audit: n.audit, Integrity: n.integrity()})
	admin.SetAuditHandlers(
		func(ctx context.Context, args map[string]any) (any, error) {
			return ports.Audit.VerifyIntegrity(ctx, "admin-mcp", args)
		},
		func(ctx context.Context, args map[string]any) (any, error) {
			return ports.Audit.ExportSigned(ctx, "admin-mcp", args)
		},
	)
}

// withDBProbe reports the audit database in /health (F-GW-06): down when the
// chain head cannot be read, disabled without a database.
func (n *nodeAPI) withDBProbe(p gateway.HealthProbes) gateway.HealthProbes {
	if n.auditLog == nil {
		return p
	}
	p.DB = func(ctx context.Context) gateway.HealthStatus {
		ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		if _, _, err := n.auditLog.Head(ctx); err != nil {
			return gateway.HealthStatusDown
		}
		return gateway.HealthStatusOK
	}
	return p
}
